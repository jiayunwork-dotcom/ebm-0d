package transient

import (
	"math"
	"testing"
)

// TestRK4MatchesExactExponential checks the RK4 coefficient table on a
// problem with a known answer: y' = y from y(0)=1 for one step h=0.1.
func TestRK4MatchesExactExponential(t *testing.T) {
	f := func(_, y float64) float64 { return y }
	got := RK4Step(f, 0, 1, 0.1)
	want := math.Exp(0.1)
	if math.Abs(got-want) > 1e-6 {
		t.Errorf("RK4 step = %v, want %v", got, want)
	}
}

// TestRK4CoefficientsWeighting checks the four slopes of a step sum to
// the expected weighted combination used by RK4Step.
func TestRK4CoefficientsWeighting(t *testing.T) {
	f := func(_, y float64) float64 { return y * y }
	k := RK4Coefficients(f, 0, 1, 0.1)
	got := 1 + 0.1*(k[0]+2*k[1]+2*k[2]+k[3])/6
	if got != RK4Step(f, 0, 1, 0.1) {
		t.Error("coefficient weighting disagrees with RK4Step")
	}
}

// TestAdaptiveStepRejectsOversized verifies the step controller rejects
// a huge step on an exponential right-hand side and accepts a tiny one.
func TestAdaptiveStepRejectsOversized(t *testing.T) {
	f := func(_, y float64) float64 { return y }
	if res := AdaptiveStep(f, 0, 1, 1e6, 1e-6); res.Accepted {
		t.Errorf("oversized step on exponential must be rejected, err=%v", res.Err)
	}
	if res := AdaptiveStep(f, 0, 1, 1e-9, 1e-6); !res.Accepted {
		t.Errorf("tiny step on exponential must be accepted, err=%v", res.Err)
	}
}

// TestBoundedStepRespectsCap checks that the cap clamp really bounds
// the step size even when the controller wants to grow.
func TestBoundedStepRespectsCap(t *testing.T) {
	f := func(_, y float64) float64 { return 0 }
	res := BoundedStep(f, 0, 100, 100, 10, 1e-6)
	if res.H > 10+1e-12 {
		t.Errorf("step %v exceeded cap 10", res.H)
	}
	if res.Accepted && res.Y != 100 {
		t.Errorf("zero rate step must leave y unchanged, got %v", res.Y)
	}
}

// TestControlValidation checks the control rejects internally
// inconsistent values.
func TestControlValidation(t *testing.T) {
	if err := DefaultControl().Validate(); err != nil {
		t.Fatalf("default control rejected: %v", err)
	}
	bad := DefaultControl()
	bad.MinStep = bad.MaxStep + 1
	if err := bad.Validate(); err == nil {
		t.Error("min step above max step must be rejected")
	}
}
