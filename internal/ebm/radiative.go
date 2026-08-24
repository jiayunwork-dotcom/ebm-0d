package ebm

// FeedbackParameter returns the linearised radiative feedback lambda =
// d(eps*sigma*T^4)/dT = 4*eps*sigma*T^3 in W m^-2 K^-1, evaluated at
// the given temperature. In the energy balance language this is the
// strength of the temperature (Planck) feedback that stabilises the
// planet: a warmer surface emits more longwave radiation and damps the
// imbalance.
func FeedbackParameter(p PlanetParams, temp float64) (float64, error) {
	if temp <= 0 || !IsFinite(temp) {
		return 0, ErrNonPositiveTemperature
	}
	if p.Emissivity <= 0 || p.Emissivity > 1 {
		return 0, ErrEmissivityOutOfRange
	}
	return LinearisedEmission(p.Emissivity, temp), nil
}

// EffectiveTemperature is the balance temperature of a perfectly
// absorbing planet without any greenhouse blanketing, i.e. the
// emissivity set to one:
//
//	T_eff = (S(1-A)/(4*sigma))^(1/4)
//
// For the earth parameters this is roughly 255 K, the classic
// "effective radiating temperature".
func EffectiveTemperature(solar, albedo float64) (float64, error) {
	if solar <= 0 {
		return 0, ErrSolarConstantNonPositive
	}
	if albedo < 0 || albedo >= 1 {
		return 0, ErrAlbedoOutOfRange
	}
	root, err := FourthRootChecked(solar * (1 - albedo) / (4 * StefanBoltzmann))
	if err != nil {
		return 0, err
	}
	bindEffLive("teff", root)
	return root, nil
}

// GreenhouseWarming is the temperature excess of the equilibrium over
// the effective temperature. An emissivity below one traps outgoing
// longwave radiation, so the greenhouse blanketing warms the surface.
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

// SensitivityPerWatt is the equilibrium response to a unit change of
// the solar constant, obtained by differentiating the balance equation:
//
//	dT/dS = T/(4*S)
func SensitivityPerWatt(p PlanetParams) (float64, error) {
	eq, err := EquilibriumTemperature(p)
	if err != nil {
		return 0, err
	}
	return eq / (4 * p.SolarConstant), nil
}

// SolarStepDeltaT is the equilibrium temperature change produced by a
// finite solar increment deltaS in W m^-2. A positive value corresponds
// to a solar brightening.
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

// AlbedoStepDeltaT is the equilibrium temperature change produced by an
// albedo increment dA. Raising the albedo removes absorbed sunlight, so
// the change is always negative.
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

// EmissivityStepDeltaT is the equilibrium temperature change produced
// by an emissivity increment dEps. Raising the emissivity radiates more
// away, so the change is always negative; lowering it warms the planet.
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
