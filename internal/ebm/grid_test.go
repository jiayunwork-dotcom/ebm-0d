package ebm_test

import (
	"testing"

	"ebm-0d/internal/ebm"
)

func TestGridMonotonicInSolar(t *testing.T) {
	base := ebm.PlanetParams{
		SolarConstant: 1361,
		Albedo:        0.3,
		Emissivity:    0.61,
		HeatCapacity:  1.05e8,
	}
	spec := ebm.GridSpec{
		Base:        base,
		SolarMin:    1200,
		SolarMax:    1500,
		SolarSteps:  4,
		AlbedoMin:   0.2,
		AlbedoMax:   0.4,
		AlbedoSteps: 3,
	}
	grid, err := spec.Build()
	if err != nil {
		t.Fatal(err)
	}
	if err := grid.MonotonicInSolar(1e-9); err != nil {
		t.Fatal(err)
	}
}

func TestContrastBalanced(t *testing.T) {
	left := ebm.PlanetParams{
		SolarConstant: 1361,
		Albedo:        0.3,
		Emissivity:    0.61,
		HeatCapacity:  1.05e8,
	}
	right := left.WithSolar(1375)
	rep, err := ebm.Contrast{Left: left, Right: right}.Report()
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Balanced() {
		t.Fatalf("residuals not balanced: left=%g right=%g", rep.LeftResidual, rep.RightResidual)
	}
	if rep.DeltaEquilibriumK <= 0 {
		t.Fatalf("expected warmer planet with higher solar")
	}
}
