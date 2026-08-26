package ebm

import "testing"

func TestPerturbEquilibriumSolar(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	r, err := PerturbEquilibrium(p, "solar", 13.61)
	if err != nil {
		t.Fatal(err)
	}
	if r.DeltaK <= 0 {
		t.Fatalf("expected warming delta=%v", r.DeltaK)
	}
}

func TestStandardPerturbations(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	rows, err := StandardPerturbations(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 4 {
		t.Fatalf("len=%d", len(rows))
	}
}

func TestForcingBudgetBalanced(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	_, _, imb, err := ForcingBudget(p)
	if err != nil {
		t.Fatal(err)
	}
	if imb > 1 || imb < -1 {
		t.Fatalf("imbalance=%v", imb)
	}
}
