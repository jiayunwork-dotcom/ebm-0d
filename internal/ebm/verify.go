package ebm

import "math"

func BalanceResidual(p PlanetParams, temp float64) float64 {
	absorbed := AbsorbedFlux(p.SolarConstant, p.Albedo)
	if absorbed == 0 {
		return 0
	}
	return (absorbed - EmittedFlux(p.Emissivity, temp)) / absorbed
}

func VerifyEquilibrium(p PlanetParams) (float64, error) {
	eq, err := EquilibriumTemperature(p)
	if err != nil {
		return 0, err
	}
	return BalanceResidual(p, eq), nil
}

type ScalingCheck struct {
	AlbedoRuleOK bool

	SolarRuleOK bool

	AlbedoDeltaK float64

	SolarRatio float64
}

const solarRuleTolerance = 1e-9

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
