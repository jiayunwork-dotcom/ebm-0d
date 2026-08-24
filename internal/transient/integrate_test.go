package transient

import (
	"math"
	"testing"

	"ebm-0d/internal/ebm"
)

// TestIntegrateReachesNewBalance is the convergence contract: starting
// cold under the earth parameters, the integrator must settle near the
// equilibrium temperature and finish with a near-zero tendency.
func TestIntegrateReachesNewBalance(t *testing.T) {
	p := ebm.PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1.05e8}
	law := StefanRate{}
	eq, err := law.Equilibrium(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	it, err := Integrate(p, law, 20*ebm.SecondsPerYear, 250.0, DefaultControl())
	if err != nil {
		t.Fatalf("integration failed: %v", err)
	}
	final := it.FinalTemp()
	if math.Abs(final-eq) > 0.5 {
		t.Errorf("final temperature %v K too far from equilibrium %v K", final, eq)
	}
	last := it.Steps[len(it.Steps)-1]
	if math.Abs(last.Rate) > 1e-6 {
		t.Errorf("final tendency %v K/s not small after convergence", last.Rate)
	}
}

// TestStepResponseMonotonicCooling is the stepping contract for a
// dimming experiment: when the solar constant steps down, the
// temperature must fall monotonically towards the new equilibrium and
// never overshoot or warm back up.
func TestStepResponseMonotonicCooling(t *testing.T) {
	start := ebm.PlanetParams{SolarConstant: 1400, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	dim := start.WithSolar(1000.0)
	law := StefanRate{}
	eq, err := law.Equilibrium(dim)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	initial, err := law.Equilibrium(start)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !(eq < initial) {
		t.Fatalf("test setup: dimming must cool (%v -> %v)", initial, eq)
	}
	it, err := Integrate(dim, law, 30*ebm.SecondsPerYear, initial, DefaultControl())
	if err != nil {
		t.Fatalf("integration failed: %v", err)
	}
	prev := it.Steps[0].Temp
	for i, s := range it.Steps[1:] {
		if s.Temp > prev+1e-9 {
			t.Errorf("cooling step must not warm at step %d: %v -> %v", i, prev, s.Temp)
		}
		prev = s.Temp
	}
	if math.Abs(it.FinalTemp()-eq) > 0.5 {
		t.Errorf("final temperature %v K too far from new equilibrium %v K", it.FinalTemp(), eq)
	}
}

// TestIntegrateRejectsZeroCapacity checks the integrator surfaces the
// parameter error instead of dividing by zero.
func TestIntegrateRejectsZeroCapacity(t *testing.T) {
	p := ebm.PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 0}
	law := StefanRate{}
	if _, err := Integrate(p, law, 10*ebm.SecondsPerYear, 280, DefaultControl()); err == nil {
		t.Error("zero capacity must fail the integration")
	}
}

// TestIntegrateRefusesNonPositiveStart checks the clamp guard rejects a
// meaningless starting temperature.
func TestIntegrateRefusesNonPositiveStart(t *testing.T) {
	p := ebm.PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	law := StefanRate{}
	if _, err := Integrate(p, law, 10*ebm.SecondsPerYear, 0, DefaultControl()); err == nil {
		t.Error("zero starting temperature must be rejected")
	}
}
