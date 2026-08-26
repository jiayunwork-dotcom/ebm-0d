package transient

import (
	"math"
	"testing"

	"ebm-0d/internal/ebm"
)

func TestDoubleCapacityDoublesRelaxTime(t *testing.T) {
	p1 := ebm.PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1.05e8}
	p2 := p1
	p2.HeatCapacity = 2 * p1.HeatCapacity
	law := StefanRate{}
	start := 250.0
	years := 20.0
	r1, err := Relax(p1, law, years, start, DefaultControl())
	if err != nil {
		t.Fatalf("relax (base capacity) failed: %v", err)
	}
	r2, err := Relax(p2, law, years, start, DefaultControl())
	if err != nil {
		t.Fatalf("relax (double capacity) failed: %v", err)
	}
	if r1.SixtyThree == 0 || r2.SixtyThree == 0 {
		t.Fatalf("63%% response time not reached: base=%v doubled=%v", r1.SixtyThree, r2.SixtyThree)
	}
	ratio := r2.SixtyThree / r1.SixtyThree
	if math.Abs(ratio-2) > 0.1 {
		t.Errorf("doubling capacity should double 63%% time: ratio = %v", ratio)
	}
}

func TestSixtyThreePercentInterpolation(t *testing.T) {
	var steps []Step
	for i := 0; i <= 100; i++ {
		steps = append(steps, Step{Time: float64(i) * 10, Temp: 250 + float64(i)})
	}
	it := Integration{Steps: steps, Initial: 250, Horizon: 1000}
	t63, ok := SixtyThreePercentTime(it, 250, 350)
	if !ok {
		t.Fatal("63% crossing not found on linear ramp")
	}
	if math.Abs(t63-630) > 1e-6 {
		t.Errorf("63%% time = %v s, want 630 s", t63)
	}
}

func TestSixtyThreeNotFound(t *testing.T) {
	steps := []Step{{Time: 0, Temp: 250}, {Time: 100, Temp: 255}}
	it := Integration{Steps: steps, Initial: 250, Horizon: 100}
	if t63, ok := SixtyThreePercentTime(it, 250, 350); ok {
		t.Errorf("expected no crossing, got %v", t63)
	}
}

func TestRelaxSettlesNearEquilibrium(t *testing.T) {
	p := ebm.PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1.05e8}
	law := StefanRate{}
	r, err := Relax(p, law, 50, 250, DefaultControl())
	if err != nil {
		t.Fatalf("relax failed: %v", err)
	}
	if math.Abs(r.Integration.FinalTemp()-r.Equilibrium) > 0.1 {
		t.Errorf("relax final %v K vs equilibrium %v K", r.Integration.FinalTemp(), r.Equilibrium)
	}
}

func TestCoolingRelaxDirection(t *testing.T) {
	start := ebm.PlanetParams{SolarConstant: 1400, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	dim := start.WithSolar(900.0)
	law := StefanRate{}
	initial, err := law.Equilibrium(start)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	r, err := Relax(dim, law, 30, initial, DefaultControl())
	if err != nil {
		t.Fatalf("relax failed: %v", err)
	}
	lo, hi := r.Integration.TemperatureRange()
	if hi > initial+1e-9 {
		t.Errorf("cooling relaxation must never exceed its start: range [%v, %v]", lo, hi)
	}
}
