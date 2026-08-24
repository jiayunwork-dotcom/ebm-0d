package transient

import (
	"math"
	"testing"

	"ebm-0d/internal/ebm"
)

// TestEulerMatchesForwardDifference checks one Euler step equals the
// forward difference definition.
func TestEulerMatchesForwardDifference(t *testing.T) {
	f := func(_, y float64) float64 { return 2 * y }
	got := EulerStep(f, 0, 3, 0.5)
	want := 3 + 0.5*6
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("Euler step = %v, want %v", got, want)
	}
}

// TestEulerLessAccurateThanRK4 runs both methods over one year with
// the same budget and compares them against a fine-step reference: the
// higher-order adaptive driver must land closer to the reference.
func TestEulerLessAccurateThanRK4(t *testing.T) {
	p := ebm.PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1.05e8}
	law := StefanRate{}
	horizon := 1 * ebm.SecondsPerYear

	// Reference: RK4 with a ten-minute step cap.
	fine := DefaultControl()
	fine.MaxStep = 600
	ref, err := Integrate(p, law, horizon, 250, fine)
	if err != nil {
		t.Fatalf("reference integration failed: %v", err)
	}

	// Coarse fixed-step Euler and default adaptive RK4.
	ctrl := DefaultControl()
	euler, err := EulerIntegrate(p, law, horizon, 250, 4*86400, ctrl)
	if err != nil {
		t.Fatalf("Euler integration failed: %v", err)
	}
	rk4, err := Integrate(p, law, horizon, 250, ctrl)
	if err != nil {
		t.Fatalf("RK4 integration failed: %v", err)
	}

	absErr := func(got float64) float64 {
		d := got - ref.FinalTemp()
		if d < 0 {
			return -d
		}
		return d
	}
	errEuler := absErr(euler.FinalTemp())
	errRK4 := absErr(rk4.FinalTemp())
	if errEuler <= errRK4 {
		t.Errorf("Euler error %v must exceed RK4 error %v", errEuler, errRK4)
	}
}

// TestEulerIntegrateRejectsBadArgs checks the fixed-step driver shares
// the argument validation of the adaptive one.
func TestEulerIntegrateRejectsBadArgs(t *testing.T) {
	p := ebm.PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	law := StefanRate{}
	if _, err := EulerIntegrate(p, law, 10*ebm.SecondsPerYear, 280, 0, DefaultControl()); err == nil {
		t.Error("zero step size must be rejected")
	}
}
