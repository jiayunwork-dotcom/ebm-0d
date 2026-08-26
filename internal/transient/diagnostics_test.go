package transient

import (
	"strings"
	"testing"

	"ebm-0d/internal/ebm"
)

func TestDiagnosticsSettled(t *testing.T) {
	p := ebm.PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1.05e8}
	it, err := Integrate(p, StefanRate{}, 20*ebm.SecondsPerYear, 250, DefaultControl())
	if err != nil {
		t.Fatalf("integration failed: %v", err)
	}
	d := Diagnose(it)
	if !d.Settled {
		t.Errorf("20-year run should settle, diagnostics: %s", d.String())
	}
	if d.Steps == 0 {
		t.Error("step count must be positive")
	}
}

func TestDiagnosticsTruncated(t *testing.T) {
	ctrl := DefaultControl()
	ctrl.MaxSteps = 3
	it, err := Integrate(
		ebm.PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1.05e8},
		StefanRate{}, 20*ebm.SecondsPerYear, 250, ctrl,
	)
	if err == nil {
		t.Fatal("expected step-cap error")
	}
	_ = it
}

func TestYearSpacingPositive(t *testing.T) {
	p := ebm.PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1.05e8}
	it, err := Integrate(p, StefanRate{}, 5*ebm.SecondsPerYear, 250, DefaultControl())
	if err != nil {
		t.Fatalf("integration failed: %v", err)
	}
	spacing := YearSpacing(it)
	if spacing <= 0 {
		t.Errorf("year spacing = %v, want positive", spacing)
	}
}

func TestDiagnosticsStringChecks(t *testing.T) {
	p := ebm.PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1.05e8}
	it, err := Integrate(p, StefanRate{}, 20*ebm.SecondsPerYear, 250, DefaultControl())
	if err != nil {
		t.Fatalf("integration failed: %v", err)
	}
	text := Diagnose(it).String()
	if !strings.Contains(text, "settled") {
		t.Errorf("diagnostics text should mention settled: %q", text)
	}
}
