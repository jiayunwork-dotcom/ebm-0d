package ebm

import (
	"math"
	"testing"
)

func TestFluxBalanceAtEquilibrium(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	eq, err := EquilibriumTemperature(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	absorbed := AbsorbedFlux(p.SolarConstant, p.Albedo)
	emitted := EmittedFlux(p.Emissivity, eq)
	if math.Abs(absorbed-emitted) > 1e-6*absorbed {
		t.Errorf("flux imbalance at equilibrium: absorbed %v, emitted %v", absorbed, emitted)
	}
	net := NetFlux(p, eq)
	if math.Abs(net) > 1e-6*absorbed {
		t.Errorf("net flux at equilibrium = %v, want ~0", net)
	}
}

func TestAbsorbedFluxUsesQuotient(t *testing.T) {
	got := AbsorbedFlux(1361, 0.3)
	want := 1361 * 0.7 / 4
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("AbsorbedFlux = %v, want %v", got, want)
	}
}

func TestForcingSign(t *testing.T) {
	if f := Forcing(1400, 1361, 0.3); f <= 0 {
		t.Errorf("brightening must force positive, got %v", f)
	}
	if f := Forcing(1361, 1400, 0.3); f >= 0 {
		t.Errorf("dimming must force negative, got %v", f)
	}
}

func TestEmissionHalfWidth(t *testing.T) {
	got := EmissionHalfWidth(288)
	want := 288 * (FourthRoot(2) - 1)
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("half width = %v, want %v", got, want)
	}
}
