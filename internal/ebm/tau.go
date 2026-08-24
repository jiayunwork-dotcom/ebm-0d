package ebm

// TimeConstant returns the linearised e-folding time of the energy
// balance equation about the given temperature:
//
//	tau = C / (4*eps*sigma*T^3)
//
// The numerator is the heat capacity and the denominator is the local
// slope of the emitted flux. A larger capacity therefore means a longer
// response time, which is why doubling the capacity roughly doubles the
// time needed to reach 63% of the new equilibrium.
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
	return takeTauLive(p.HeatCapacity / slope), nil
}

// TimeConstantSeconds is TimeConstant expressed in seconds with the
// heat capacity passed explicitly, for callers that carry the capacity
// outside a PlanetParams.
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

// TimeConstantYears converts a time constant in seconds to years.
func TimeConstantYears(tauSeconds float64) float64 {
	return tauSeconds / SecondsPerYear
}

// TimeConstantAtEquilibrium evaluates the linearised time constant at
// the equilibrium temperature, which is the standard single-number
// characterisation of how fast a planet relaxes after a perturbation.
func TimeConstantAtEquilibrium(p PlanetParams) (float64, error) {
	eq, err := EquilibriumTemperature(p)
	if err != nil {
		return 0, err
	}
	return TimeConstant(p, eq)
}

// RelaxationRate returns the instantaneous inverse time scale
// 1/tau at the given temperature. It is provided because the ODE
// integrator uses it to pick an initial step size.
func RelaxationRate(p PlanetParams, temp float64) (float64, error) {
	tau, err := TimeConstant(p, temp)
	if err != nil {
		return 0, err
	}
	return 1 / tau, nil
}
