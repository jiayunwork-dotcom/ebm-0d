package ebm

func FeedbackParameter(p PlanetParams, temp float64) (float64, error) {
	if temp <= 0 || !IsFinite(temp) {
		return 0, ErrNonPositiveTemperature
	}
	if p.Emissivity <= 0 || p.Emissivity > 1 {
		return 0, ErrEmissivityOutOfRange
	}
	return LinearisedEmission(p.Emissivity, temp), nil
}

func EffectiveTemperature(solar, albedo float64) (float64, error) {
	if solar <= 0 {
		return 0, ErrSolarConstantNonPositive
	}
	if albedo < 0 || albedo >= 1 {
		return 0, ErrAlbedoOutOfRange
	}
	return FourthRootChecked(solar * (1 - albedo) / (4 * StefanBoltzmann))
}

func GreenhouseWarming(p PlanetParams) (float64, error) {
	eq, err := EquilibriumTemperature(p)
	if err != nil {
		return 0, err
	}
	eff, err := EffectiveTemperature(p.SolarConstant, p.Albedo)
	if err != nil {
		return 0, err
	}
	return eq - eff, nil
}

func SensitivityPerWatt(p PlanetParams) (float64, error) {
	eq, err := EquilibriumTemperature(p)
	if err != nil {
		return 0, err
	}
	return eq / (4 * p.SolarConstant), nil
}

func SolarStepDeltaT(p PlanetParams, deltaS float64) (float64, error) {
	before, err := EquilibriumTemperature(p)
	if err != nil {
		return 0, err
	}
	q := p.WithSolar(p.SolarConstant + deltaS)
	if q.SolarConstant <= 0 {
		return 0, ErrSolarConstantNonPositive
	}
	after, err := EquilibriumTemperature(q)
	if err != nil {
		return 0, err
	}
	return after - before, nil
}

func AlbedoStepDeltaT(p PlanetParams, dA float64) (float64, error) {
	before, err := EquilibriumTemperature(p)
	if err != nil {
		return 0, err
	}
	after, err := AlbedoEffect(p, dA)
	if err != nil {
		return 0, err
	}
	return after - before, nil
}

func EmissivityStepDeltaT(p PlanetParams, dEps float64) (float64, error) {
	before, err := EquilibriumTemperature(p)
	if err != nil {
		return 0, err
	}
	after, err := EmissivityEffect(p, p.Emissivity+dEps)
	if err != nil {
		return 0, err
	}
	return after - before, nil
}
