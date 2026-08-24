package report

import (
	"strings"
	"testing"
)

// TestCompareAnalyze runs both emission laws on one scenario and checks
// the two models produce different equilibria, since the linear law
// lacks the fourth-power feedback.
func TestCompareAnalyze(t *testing.T) {
	sc := &Scenario{
		Name: "cmp", SolarBase: 1361,
		Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1.05e8,
		InitialTemperature: ptr(280.0), Years: 20,
	}
	res, err := CompareAnalyze(sc, 3.3, 250)
	if err != nil {
		t.Fatalf("compare failed: %v", err)
	}
	if res.Stefan.Name != "stefan-boltzmann" {
		t.Errorf("stefan name = %q", res.Stefan.Name)
	}
	if res.Newton.Name != "linear-newton-cooling" {
		t.Errorf("newton name = %q", res.Newton.Name)
	}
	if res.DeltaT == 0 {
		t.Error("the two laws must not agree exactly")
	}
	if res.Stefan.EquilibriumTemp < 250 || res.Stefan.EquilibriumTemp > 290 {
		t.Errorf("stefan equilibrium %v K outside earth band", res.Stefan.EquilibriumTemp)
	}
}

// TestCompareRender checks the compare report carries both model names
// and the equilibrium difference line.
func TestCompareRender(t *testing.T) {
	sc := &Scenario{
		Name: "cmp", SolarBase: 1361,
		Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1.05e8,
		InitialTemperature: ptr(280.0), Years: 20,
	}
	res, err := CompareAnalyze(sc, 3.3, 250)
	if err != nil {
		t.Fatalf("compare failed: %v", err)
	}
	out := res.Render()
	if !strings.Contains(out, "stefan-boltzmann") {
		t.Error("stefan label missing")
	}
	if !strings.Contains(out, "linear-newton-cooling") {
		t.Error("newton label missing")
	}
	if !strings.Contains(out, "difference") {
		t.Error("difference line missing")
	}
}

// TestCompareRejectsBadScenario checks the compare path surfaces the
// validation error of the shared analysis.
func TestCompareRejectsBadScenario(t *testing.T) {
	sc := &Scenario{
		Name: "bad", SolarBase: 1361,
		Albedo: 1.0, Emissivity: 0.61, HeatCapacity: 1e8,
	}
	if _, err := CompareAnalyze(sc, 3.3, 250); err == nil {
		t.Error("albedo=1 must fail compare")
	}
}
