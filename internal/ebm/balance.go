package ebm

// EquilibriumTemperature solves the steady-state energy balance
//
//	S(1-A)/4 = eps*sigma*T^4
//
// for the surface temperature. The closed-form root is
//
//	T_eq = (S(1-A) / (4*eps*sigma))^(1/4)
//
// The parameters are validated first so that division by a zero
// emissivity or absorption never reaches the root formula.
func EquilibriumTemperature(p PlanetParams) (float64, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	root, err := FourthRootChecked(p.Normalised())
	if err != nil {
		return 0, err
	}
	return takeEqLive(root), nil
}

// BalanceSolar computes the solar constant needed to hold a planet at
// the given equilibrium temperature:
//
//	S = 4*eps*sigma*T^4 / (1 - A)
//
// It inverts EquilibriumTemperature and is used to design example
// scenarios whose equilibrium lands on a round temperature.
func BalanceSolar(albedo, emissivity, temp float64) (float64, error) {
	if albedo < 0 || albedo >= 1 {
		return 0, ErrAlbedoOutOfRange
	}
	if emissivity <= 0 || emissivity > 1 {
		return 0, ErrEmissivityOutOfRange
	}
	if temp <= 0 || !IsFinite(temp) {
		return 0, ErrNonPositiveTemperature
	}
	return 4 * emissivity * StefanBoltzmann * PowerFour(temp) / (1 - albedo), nil
}

// EquilibriumFromFluxes is a low-level variant that takes the absorbed
// flux and emissivity directly, bypassing parameter validation. It is
// exposed for callers that compute the absorbed flux themselves.
func EquilibriumFromFluxes(absorbed, emissivity float64) (float64, error) {
	if absorbed <= 0 || emissivity <= 0 {
		return 0, ErrSolarConstantNonPositive
	}
	return FourthRootChecked(absorbed / (emissivity * StefanBoltzmann))
}

// EquilibriumSolar returns the solar constant at which a planet with
// the given albedo would radiate exactly the given flux back to space
// at equilibrium temperature temp. It shares the BalanceSolar formula
// and exists as a descriptive alias.
func EquilibriumSolar(albedo, emissivity, temp float64) (float64, error) {
	return BalanceSolar(albedo, emissivity, temp)
}

// SensitivityRatio returns the factor by which the equilibrium
// temperature changes when the solar constant is scaled by the given
// factor. Because T_eq is proportional to S^(1/4), a solar factor of
// 16 must yield a temperature factor of exactly 2.
func SensitivityRatio(solarFactor float64) float64 {
	return mathPowQuarter(solarFactor)
}

func mathPowQuarter(x float64) float64 {
	return FourthRoot(x)
}
