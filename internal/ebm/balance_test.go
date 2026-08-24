package ebm

import (
	"math"
	"testing"
)

// TestEquilibriumKnownValue checks the balance equation against a value
// computed by hand: S=100, A=0.2, eps=0.8 gives
// T = (100*0.8/(4*0.8*5.670374419e-8))^(1/4).
func TestEquilibriumKnownValue(t *testing.T) {
	p := PlanetParams{SolarConstant: 100, Albedo: 0.2, Emissivity: 0.8, HeatCapacity: 1e8}
	eq, err := EquilibriumTemperature(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := math.Pow(100*0.8/(4*0.8*StefanBoltzmann), 0.25)
	if math.Abs(eq-want) > 1e-9*want {
		t.Errorf("equilibrium = %v, want %v", eq, want)
	}
}

// TestAlbedoIncreaseCoolsEquilibrium is the monotonic rule: raising the
// albedo must always lower the equilibrium temperature.
func TestAlbedoIncreaseCoolsEquilibrium(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.2, Emissivity: 0.7, HeatCapacity: 1e8}
	before, err := EquilibriumTemperature(p)
	if err != nil {
		t.Fatalf("base equilibrium failed: %v", err)
	}
	for _, dA := range []float64{0.05, 0.1, 0.2} {
		after, err := AlbedoEffect(p, dA)
		if err != nil {
			t.Fatalf("albedo effect failed: %v", err)
		}
		if after >= before {
			t.Errorf("albedo +%v must cool: %v -> %v", dA, before, after)
		}
	}
}

// TestSixteenFoldSolarDoublesTemperature is the scaling rule: because
// T_eq is proportional to S^(1/4), scaling the solar constant by 16
// must double the equilibrium temperature exactly.
func TestSixteenFoldSolarDoublesTemperature(t *testing.T) {
	p := PlanetParams{SolarConstant: 100, Albedo: 0.2, Emissivity: 0.8, HeatCapacity: 1e8}
	t1, err := EquilibriumTemperature(p)
	if err != nil {
		t.Fatalf("base equilibrium failed: %v", err)
	}
	t16, err := SolarScaledEquilibrium(p, 16)
	if err != nil {
		t.Fatalf("scaled equilibrium failed: %v", err)
	}
	ratio := t16 / t1
	if math.Abs(ratio-2) > 1e-9 {
		t.Errorf("solar x16 must double T: ratio = %v, want 2", ratio)
	}
}

// TestDivisorFourContract pins the factor-of-four in the absorbed flux
// S(1-A)/4. Dropping the four would push the earth-like equilibrium to
// roughly 400 K instead of the observed 250-290 K band.
func TestDivisorFourContract(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1.05e8}
	eq, err := EquilibriumTemperature(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if eq < 250 || eq > 290 {
		t.Errorf("earth-like equilibrium %v K outside expected 250-290 K band", eq)
	}
	// If the divisor four were missing: absorbed = S(1-A), T ~ 400 K.
	noFour := math.Pow(p.SolarConstant*(1-p.Albedo)/(p.Emissivity*StefanBoltzmann), 0.25)
	if noFour < 350 {
		t.Errorf("check factor-of-four assumption: missing divisor gives %v K, expected about 400 K", noFour)
	}
}

// TestBalanceSolarInverts verifies that BalanceSolar is the exact
// inverse of EquilibriumTemperature.
func TestBalanceSolarInverts(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	eq, err := EquilibriumTemperature(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s, err := BalanceSolar(p.Albedo, p.Emissivity, eq)
	if err != nil {
		t.Fatalf("balance solar failed: %v", err)
	}
	if math.Abs(s-p.SolarConstant) > 1e-6*p.SolarConstant {
		t.Errorf("BalanceSolar = %v, want %v", s, p.SolarConstant)
	}
}

// TestEmissivityIncreaseCoolsEquilibrium checks the emissivity rule:
// a higher emissivity radiates more and therefore cools the planet.
func TestEmissivityIncreaseCoolsEquilibrium(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	low, err := EmissivityEffect(p, 0.5)
	if err != nil {
		t.Fatalf("low emissivity failed: %v", err)
	}
	high, err := EmissivityEffect(p, 0.9)
	if err != nil {
		t.Fatalf("high emissivity failed: %v", err)
	}
	if high >= low {
		t.Errorf("higher emissivity must cool: %v -> %v", low, high)
	}
}

// TestFourthRootNewtonConverges exercises the iterative root path that
// cross-checks the closed form.
func TestFourthRootNewtonConverges(t *testing.T) {
	root, iters, err := FourthRootNewton(81, 32, 1e-12)
	if err != nil {
		t.Fatalf("newton root failed: %v", err)
	}
	if math.Abs(root-3) > 1e-10 {
		t.Errorf("fourth root of 81 = %v, want 3", root)
	}
	if iters == 0 {
		t.Error("newton iteration reported zero iterations")
	}
}

// TestFourthRootNewtonFailsOnNegative checks that the iterative root
// refuses non-finite input instead of returning NaN.
func TestFourthRootNewtonFailsOnNegative(t *testing.T) {
	if _, _, err := FourthRootNewton(-1, 16, 1e-12); err == nil {
		t.Error("negative input must be rejected")
	}
}
