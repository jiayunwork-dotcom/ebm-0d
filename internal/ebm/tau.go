package ebm

func TimeConstant(p PlanetParams, temp float64) (float64, error) {
	if p.HeatCapacity <= 0 || !IsFinite(p.HeatCapacity) {
		return 0, ErrHeatCapacityNonPositive
	}
	if temp <= 0 || !IsFinite(temp) {
		return 0, ErrNonPositiveTemperature
	}
	slope := LinearisedEmission(p.Emissivity, temp)
	if slope <= 0 {
		return 0, ErrEmissivityOutOfRange
	}
	return p.HeatCapacity / slope, nil
}

func TimeConstantSeconds(capacity, emissivity, temp float64) (float64, error) {
	if capacity <= 0 {
		return 0, ErrHeatCapacityNonPositive
	}
	if temp <= 0 {
		return 0, ErrNonPositiveTemperature
	}
	slope := LinearisedEmission(emissivity, temp)
	if slope <= 0 {
		return 0, ErrEmissivityOutOfRange
	}
	return capacity / slope, nil
}

func TimeConstantYears(tauSeconds float64) float64 {
	return tauSeconds / SecondsPerYear
}

func TimeConstantAtEquilibrium(p PlanetParams) (float64, error) {
	eq, err := EquilibriumTemperature(p)
	if err != nil {
		return 0, err
	}
	return TimeConstant(p, eq)
}

func RelaxationRate(p PlanetParams, temp float64) (float64, error) {
	tau, err := TimeConstant(p, temp)
	if err != nil {
		return 0, err
	}
	return 1 / tau, nil
}
