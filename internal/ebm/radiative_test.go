package ebm

import (
	"math"
	"testing"
)

func TestFeedbackParameterFormula(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	got, err := FeedbackParameter(p, 288)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := 4 * p.Emissivity * StefanBoltzmann * 288 * 288 * 288
	if math.Abs(got-want) > 1e-9*want {
		t.Errorf("feedback = %v, want %v", got, want)
	}
}

func TestEffectiveTemperatureKnownValue(t *testing.T) {
	eff, err := EffectiveTemperature(1361, 0.3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if eff < 250 || eff > 260 {
		t.Errorf("earth effective temperature = %v K, expected about 255 K", eff)
	}
}

func TestGreenhouseWarmingPositive(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	warming, err := GreenhouseWarming(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if warming <= 0 {
		t.Errorf("greenhouse warming must be positive, got %v", warming)
	}
	if warming < 20 {
		t.Errorf("earth greenhouse warming %v K, expected tens of kelvin", warming)
	}
}

func TestSensitivityPerWatt(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	eq, err := EquilibriumTemperature(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, err := SensitivityPerWatt(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := eq / (4 * p.SolarConstant)
	if math.Abs(got-want) > 1e-12*want {
		t.Errorf("sensitivity = %v, want %v", got, want)
	}
}

func TestStepDeltaSigns(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	if d, err := SolarStepDeltaT(p, 100); err != nil || d <= 0 {
		t.Errorf("solar step must warm: d=%v err=%v", d, err)
	}
	if d, err := AlbedoStepDeltaT(p, 0.05); err != nil || d >= 0 {
		t.Errorf("albedo step must cool: d=%v err=%v", d, err)
	}
	if d, err := EmissivityStepDeltaT(p, 0.1); err != nil || d >= 0 {
		t.Errorf("emissivity step must cool: d=%v err=%v", d, err)
	}
}
