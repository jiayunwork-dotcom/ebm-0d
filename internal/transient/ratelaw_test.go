package transient

import (
	"math"
	"testing"

	"ebm-0d/internal/ebm"
)

// TestStefanRateMatchesFlux checks the rate law against the flux
// imbalance divided by capacity.
func TestStefanRateMatchesFlux(t *testing.T) {
	p := ebm.PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	law := StefanRate{}
	temp := 280.0
	got := law.Rate(p, temp)
	want := ebm.NetFlux(p, temp) / p.HeatCapacity
	if math.Abs(got-want) > 1e-12*math.Abs(want) {
		t.Errorf("rate = %v, want %v", got, want)
	}
}

// TestStefanEquilibriumMatchesEBM checks that the law's equilibrium is
// the same number the balance package produces.
func TestStefanEquilibriumMatchesEBM(t *testing.T) {
	p := ebm.PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	law := StefanRate{}
	got, err := law.Equilibrium(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want, err := ebm.EquilibriumTemperature(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(got-want) > 1e-9*want {
		t.Errorf("law equilibrium = %v, want %v", got, want)
	}
}

// TestNewtonCoolingBreaksSixteenRule is the hard-difficulty contract:
// under the physical fourth-power law, scaling the solar constant by 16
// doubles the equilibrium temperature; under linear newtonian cooling
// the equilibrium grows roughly linearly with the solar constant, so
// the sixteenfold rule does not hold.
func TestNewtonCoolingBreaksSixteenRule(t *testing.T) {
	p := ebm.PlanetParams{SolarConstant: 100, Albedo: 0.2, Emissivity: 0.8, HeatCapacity: 1e8}
	stefan := StefanRate{}
	eq1, err := stefan.Equilibrium(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	eq16, err := stefan.Equilibrium(p.WithSolar(16 * p.SolarConstant))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(eq16/eq1-2) > 1e-9 {
		t.Errorf("stefan law must double on solar x16: ratio = %v", eq16/eq1)
	}

	newton := NewtonRate{Conductance: 3.3, Reference: 250}
	neq1, err := newton.Equilibrium(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	neq16, err := newton.Equilibrium(p.WithSolar(16 * p.SolarConstant))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ratio := neq16 / neq1
	if math.Abs(ratio-2) < 0.3 {
		t.Errorf("linear cooling must not double on solar x16: ratio = %v", ratio)
	}
	if ratio >= 1.5 {
		t.Errorf("linear cooling equilibrium grows too fast: ratio = %v", ratio)
	}
}

// TestNewtonEquilibriumIsLinearInSolar checks that the newtonian
// equilibrium rises by S*(1-A)/(4k) when the solar constant increases,
// in contrast with the quartic law.
func TestNewtonEquilibriumIsLinearInSolar(t *testing.T) {
	n := NewtonRate{Conductance: 2.0, Reference: 240}
	p := ebm.PlanetParams{SolarConstant: 200, Albedo: 0.25, Emissivity: 0.8, HeatCapacity: 1e8}
	e1, err := n.Equilibrium(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	e2, err := n.Equilibrium(p.WithSolar(2 * p.SolarConstant))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	delta := e2 - e1
	want := 200 * (1 - 0.25) / (4 * 2.0)
	if math.Abs(delta-want) > 1e-9 {
		t.Errorf("linear equilibrium delta = %v, want %v", delta, want)
	}
}

// TestLawNameIdentifiesModel checks the report-friendly model labels.
func TestLawNameIdentifiesModel(t *testing.T) {
	if LawName(StefanRate{}) != "stefan-boltzmann" {
		t.Error("stefan law mislabelled")
	}
	if LawName(NewtonRate{}) != "linear-newton-cooling" {
		t.Error("newton law mislabelled")
	}
}
