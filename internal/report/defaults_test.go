package report

import (
	"math"
	"strings"
	"testing"

	"ebm-0d/internal/ebm"
)

// TestApplyDefaultsInfersStep checks that an omitted step solar
// constant falls back to the base value.
func TestApplyDefaultsInfersStep(t *testing.T) {
	sc := &Scenario{
		Name: "no-step", SolarBase: 1200,
		Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8,
	}
	base, step, err := sc.ApplyDefaults()
	if err != nil {
		t.Fatalf("apply defaults failed: %v", err)
	}
	if step.SolarConstant != base.SolarConstant {
		t.Errorf("step solar = %v, want base %v", step.SolarConstant, base.SolarConstant)
	}
}

// TestApplyDefaultsInfersInitial checks the initial temperature
// defaults to the equilibrium of the base state.
func TestApplyDefaultsInfersInitial(t *testing.T) {
	sc := &Scenario{
		Name: "settled", SolarBase: 1361,
		Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8,
	}
	base, _, err := sc.ApplyDefaults()
	if err != nil {
		t.Fatalf("apply defaults failed: %v", err)
	}
	init, err := InitialTemperature(sc, base)
	if err != nil {
		t.Fatalf("initial temperature failed: %v", err)
	}
	eq, err := ebm.EquilibriumTemperature(base)
	if err != nil {
		t.Fatalf("equilibrium failed: %v", err)
	}
	if math.Abs(init-eq) > 1e-9 {
		t.Errorf("initial = %v, want base equilibrium %v", init, eq)
	}
}

// TestApplyDefaultsValidatesBothStates checks that a bad step value is
// caught even when the base state is fine.
func TestApplyDefaultsValidatesBothStates(t *testing.T) {
	sc := &Scenario{
		Name: "bad-step", SolarBase: 1361,
		Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8,
	}
	bad := -5.0
	sc.SolarStep = &bad
	if _, _, err := sc.ApplyDefaults(); err == nil {
		t.Error("negative step solar must be rejected")
	}
}

// TestDefaultYears checks the horizon fallback is applied.
func TestDefaultYears(t *testing.T) {
	sc := &Scenario{Name: "x", SolarBase: 100, Albedo: 0.2, Emissivity: 0.8, HeatCapacity: 1e8}
	if got := sc.HorizonYears(); got != defaultYears {
		t.Errorf("horizon = %v, want default %v", got, defaultYears)
	}
	sc.Years = 7
	if got := sc.HorizonYears(); got != 7 {
		t.Errorf("horizon = %v, want 7", got)
	}
}

// TestUnitsFormatting checks the number formatters keep their units.
func TestUnitsFormatting(t *testing.T) {
	if got := FormatTemperature(288.1234); !strings.Contains(got, "K") {
		t.Errorf("temperature format %q lacks unit", got)
	}
	if got := FormatFlux(1361.0); !strings.Contains(got, "W/m^2") {
		t.Errorf("flux format %q lacks unit", got)
	}
	if got := FormatYears(1.0); !strings.Contains(got, "yr") {
		t.Errorf("years format %q lacks unit", got)
	}
	if got := FormatNumber(3.0); got != "3" {
		t.Errorf("number format %q, want 3", got)
	}
}
