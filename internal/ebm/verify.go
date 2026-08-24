package ebm

import "math"

// BalanceResidual returns the signed relative residual of the balance
// equation at the given temperature:
//
//	r = (S(1-A)/4 - eps*sigma*T^4) / (S(1-A)/4)
//
// Zero means exact balance, a positive value means the planet would
// warm and a negative value that it would cool.
func BalanceResidual(p PlanetParams, temp float64) float64 {
	absorbed := AbsorbedFlux(p.SolarConstant, p.Albedo)
	if absorbed == 0 {
		return 0
	}
	return (absorbed - EmittedFlux(p.Emissivity, temp)) / absorbed
}

// VerifyEquilibrium re-evaluates the balance at the computed
// equilibrium temperature. The returned residual must be near machine
// epsilon; anything else indicates the quartic root and the flux
// formula disagree.
func VerifyEquilibrium(p PlanetParams) (float64, error) {
	eq, err := EquilibriumTemperature(p)
	if err != nil {
		return 0, err
	}
	return BalanceResidual(p, eq), nil
}

// ScalingCheck reports how well a parameter set honours the two
// cross-parameter rules that the spec requires to hold everywhere:
//   - raising the albedo always cools the equilibrium;
//   - scaling the solar constant by 16 doubles the equilibrium.
type ScalingCheck struct {
	// AlbedoRuleOK is true when the albedo step cools the planet.
	AlbedoRuleOK bool

	// SolarRuleOK is true when the sixteenfold solar scaling doubles
	// the temperature within the relative tolerance.
	SolarRuleOK bool

	// AlbedoDeltaK is the temperature change from the albedo step.
	AlbedoDeltaK float64

	// SolarRatio is the observed temperature ratio for the 16x solar
	// scaling.
	SolarRatio float64
}

// solarRuleTolerance bounds how far the sixteenfold temperature ratio
// may deviate from exactly two before the rule is judged broken.
const solarRuleTolerance = 1e-9

// CheckScalingRules evaluates both cross-parameter rules for a given
// configuration. The albedo step is taken from the argument so callers
// can probe different perturbation sizes.
func CheckScalingRules(p PlanetParams, albedoStep float64) ScalingCheck {
	check := ScalingCheck{}
	before, err := EquilibriumTemperature(p)
	if err != nil {
		return check
	}
	if after, err := AlbedoEffect(p, albedoStep); err == nil {
		check.AlbedoDeltaK = after - before
		check.AlbedoRuleOK = after < before
	}
	if scaled, err := SolarScaledEquilibrium(p, 16); err == nil {
		check.SolarRatio = scaled / before
		check.SolarRuleOK = math.Abs(check.SolarRatio-2) <= solarRuleTolerance
	}
	return check
}
