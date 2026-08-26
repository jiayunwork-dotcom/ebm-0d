package ebm

func EquilibriumTemperature(p PlanetParams) (float64, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	root, err := FourthRootChecked(p.Normalised())
	if err != nil {
		return 0, err
	}
	return root, nil
}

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

func EquilibriumFromFluxes(absorbed, emissivity float64) (float64, error) {
	if absorbed <= 0 || emissivity <= 0 {
		return 0, ErrSolarConstantNonPositive
	}
	return FourthRootChecked(absorbed / (emissivity * StefanBoltzmann))
}

func EquilibriumSolar(albedo, emissivity, temp float64) (float64, error) {
	return BalanceSolar(albedo, emissivity, temp)
}

func SensitivityRatio(solarFactor float64) float64 {
	return mathPowQuarter(solarFactor)
}

func mathPowQuarter(x float64) float64 {
	return FourthRoot(x)
}
