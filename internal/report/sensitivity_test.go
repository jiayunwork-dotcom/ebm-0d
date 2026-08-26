package report

import (
	"testing"

	"ebm-0d/internal/transient"
)

func TestSensitivityAnalyze(t *testing.T) {
	sc := &Scenario{
		Name:         "test",
		SolarBase:    1361,
		Albedo:       0.3,
		Emissivity:   0.61,
		HeatCapacity: 1.05e8,
		Years:        20,
	}
	out, err := SensitivityAnalyze(sc, transient.StefanRate{})
	if err != nil {
		t.Fatal(err)
	}
	if out.EquilibriumK < 250 || out.EquilibriumK > 290 {
		t.Fatalf("eq=%v", out.EquilibriumK)
	}
	if len(out.Perturbations) != 4 {
		t.Fatalf("perturbations=%d", len(out.Perturbations))
	}
}

func TestSolarSweepMonotonic(t *testing.T) {
	sc := &Scenario{
		Name:         "test",
		SolarBase:    1361,
		Albedo:       0.3,
		Emissivity:   0.61,
		HeatCapacity: 1.05e8,
	}
	out, err := SolarSweep(sc, 1200, 1500, 100, transient.StefanRate{})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Points) < 2 {
		t.Fatalf("points=%d", len(out.Points))
	}
	for i := 1; i < len(out.Points); i++ {
		if out.Points[i].EquilibriumK <= out.Points[i-1].EquilibriumK {
			t.Fatalf("not increasing at i=%d", i)
		}
	}
}
