package report

import (
	"math"
	"strings"
	"testing"

	"ebm-0d/internal/ebm"
	"ebm-0d/internal/transient"
)

// TestRenderContainsKeyNumbers runs a full analysis and checks the
// rendered text carries the scenario name, the equilibrium temperature
// and the relaxation table.
func TestRenderContainsKeyNumbers(t *testing.T) {
	sc := &Scenario{
		Name:          "tiny",
		SolarBase:     100,
		Albedo:        0.2,
		Emissivity:    0.8,
		HeatCapacity:  1e8,
		InitialTemperature: ptr(150.0),
		Years:         5,
	}
	sc.SolarStep = ptr(200.0)
	sum, err := Analyze(sc, transient.StefanRate{})
	if err != nil {
		t.Fatalf("analysis failed: %v", err)
	}
	out := sum.Render()
	if !strings.Contains(out, "tiny") {
		t.Error("scenario name missing from render")
	}
	if !strings.Contains(out, FormatTemperature(sum.EquilibriumTemp)) {
		t.Error("equilibrium temperature missing from render")
	}
	if !strings.Contains(out, "relaxation") {
		t.Error("relaxation block missing from render")
	}
	if !strings.Contains(out, "stefan-boltzmann") {
		t.Error("model name missing from render")
	}
}

// TestRenderNewtonModelLabels checks the linear model is labelled
// correctly in the header.
func TestRenderNewtonModelLabels(t *testing.T) {
	sc := &Scenario{
		Name:          "linear",
		SolarBase:     100,
		Albedo:        0.2,
		Emissivity:    0.8,
		HeatCapacity:  1e8,
		InitialTemperature: ptr(250.0),
		Years:         3,
	}
	sc.SolarStep = ptr(150.0)
	sum, err := Analyze(sc, transient.NewtonRate{Conductance: 3.3, Reference: 250})
	if err != nil {
		t.Fatalf("analysis failed: %v", err)
	}
	out := sum.Render()
	if !strings.Contains(out, "linear-newton-cooling") {
		t.Error("newton model label missing from render")
	}
}

// TestAnalyzeRejectsBadParams checks a scenario with zero emissivity
// fails at analysis time with a visible error.
func TestAnalyzeRejectsBadParams(t *testing.T) {
	sc := &Scenario{
		Name:         "bad",
		SolarBase:    100,
		Albedo:       0.2,
		Emissivity:   0,
		HeatCapacity: 1e8,
	}
	if _, err := Analyze(sc, transient.StefanRate{}); err == nil {
		t.Error("zero emissivity scenario must fail analysis")
	}
}

// TestWarmingSign checks the reported warming follows the step
// direction.
func TestWarmingSign(t *testing.T) {
	cool := &Scenario{
		Name: "cool", SolarBase: 1400,
		Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8,
		InitialTemperature: ptr(280.0), Years: 10,
	}
	cool.SolarStep = ptr(900.0)
	sum, err := Analyze(cool, transient.StefanRate{})
	if err != nil {
		t.Fatalf("analysis failed: %v", err)
	}
	if sum.Warming() >= 0 {
		t.Errorf("dimming step must report cooling, warming = %v", sum.Warming())
	}
	if sum.TauYears() <= 0 || !ebm.IsFinite(sum.TauYears()) {
		t.Errorf("tau must be a positive finite number, got %v", sum.TauYears())
	}
}

// TestEarthNowScenarioLandsInBand runs the shipped example end to end
// and checks the equilibrium stays in the 250-290 K band.
func TestEarthNowScenarioLandsInBand(t *testing.T) {
	sum, err := ComputeEq("../../example/earth-now.json")
	if err != nil {
		t.Fatalf("compute failed: %v", err)
	}
	if sum.EquilibriumTemp < 250 || sum.EquilibriumTemp > 290 {
		t.Errorf("earth-now equilibrium %v K outside 250-290 K", sum.EquilibriumTemp)
	}
	if math.IsNaN(sum.TauYears()) || sum.TauYears() <= 0 {
		t.Errorf("tau = %v, want positive", sum.TauYears())
	}
}

func ptr(v float64) *float64 {
	return &v
}
