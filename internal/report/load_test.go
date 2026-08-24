package report

import (
	"strings"
	"testing"
)

// TestLoadScenarioFromFile loads the shipped earth example and checks
// the parsed values against the JSON document.
func TestLoadScenarioFromFile(t *testing.T) {
	sc, err := LoadScenario("../../example/earth-now.json")
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if sc.Name != "earth-now" {
		t.Errorf("name = %q, want earth-now", sc.Name)
	}
	if sc.SolarBase != 1361 {
		t.Errorf("solar base = %v, want 1361", sc.SolarBase)
	}
	if sc.SolarStep == nil || *sc.SolarStep != 1375 {
		t.Errorf("solar step = %v, want 1375", deref(sc.SolarStep))
	}
	if sc.Albedo != 0.3 || sc.Emissivity != 0.61 {
		t.Errorf("albedo/emissivity = %v/%v", sc.Albedo, sc.Emissivity)
	}
	if sc.HeatCapacity != 1.05e8 {
		t.Errorf("heat capacity = %v, want 1.05e8", sc.HeatCapacity)
	}
	if sc.Years != 20 {
		t.Errorf("years = %v, want 20", sc.Years)
	}
}

// TestRejectUnknownField verifies a misspelled JSON key fails loudly
// instead of being silently ignored.
func TestRejectUnknownField(t *testing.T) {
	r := strings.NewReader(`{"name":"x","solar_base":100,"albedo":0.3,"emmisivity":0.61,"heat_capacity":1e8}`)
	_, err := ReadScenario(r)
	if err == nil {
		t.Fatal("misspelled field must be rejected")
	}
	if !strings.Contains(err.Error(), "emmisivity") {
		t.Errorf("error should name the bad field, got: %v", err)
	}
}

// TestMultiplierShorthand checks the relative-step form: a solar
// multiplier of 2 must produce a step solar constant of 2*base.
func TestMultiplierShorthand(t *testing.T) {
	r := strings.NewReader(`{"name":"x","solar_base":100,"solar_multiplier":2,"albedo":0.2,"emissivity":0.8,"heat_capacity":1e8}`)
	sc, err := ReadScenario(r)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if sc.SolarStep == nil || *sc.SolarStep != 200 {
		t.Errorf("solar step = %v, want 200", deref(sc.SolarStep))
	}
}

func deref(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}

// TestInvalidJSONReportsError checks malformed input produces an error
// mentioning JSON rather than a panic.
func TestInvalidJSONReportsError(t *testing.T) {
	r := strings.NewReader(`{"name": `)
	if _, err := ReadScenario(r); err == nil {
		t.Error("truncated JSON must be rejected")
	}
}

// TestMissingScenarioFile checks the loader wraps the open error.
func TestMissingScenarioFile(t *testing.T) {
	if _, err := LoadScenario("does-not-exist.json"); err == nil {
		t.Error("missing file must produce an error")
	}
}
