package ebm

func AlbedoEffect(p PlanetParams, dAlbedo float64) (float64, error) {
	q := p
	q.Albedo += dAlbedo
	if q.Albedo < 0 || q.Albedo >= 1 {
		return 0, ErrAlbedoOutOfRange
	}
	return EquilibriumTemperature(q)
}

func SolarScaledEquilibrium(p PlanetParams, factor float64) (float64, error) {
	if factor <= 0 {
		return 0, ErrSolarConstantNonPositive
	}
	q := p.WithSolar(p.SolarConstant * factor)
	return EquilibriumTemperature(q)
}

func TemperatureRatioForSolarFactor(factor float64) float64 {
	return FourthRoot(factor)
}

func EmissivityEffect(p PlanetParams, emissivity float64) (float64, error) {
	if emissivity <= 0 || emissivity > 1 {
		return 0, ErrEmissivityOutOfRange
	}
	q := p
	q.Emissivity = emissivity
	return EquilibriumTemperature(q)
}

func WarmingPercent(before, after float64) float64 {
	if before <= 0 {
		return 0
	}
	return 100 * (after - before) / before
}
