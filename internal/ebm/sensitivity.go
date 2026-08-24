package ebm

// AlbedoEffect computes the equilibrium temperature of a planet whose
// albedo has been raised by dAlbedo relative to p. Because increasing
// the albedo removes absorbed sunlight, the temperature must always
// decrease; the helper exposes that monotonic relation as a concrete
// function.
func AlbedoEffect(p PlanetParams, dAlbedo float64) (float64, error) {
	q := p
	q.Albedo += dAlbedo
	if q.Albedo < 0 || q.Albedo >= 1 {
		return 0, ErrAlbedoOutOfRange
	}
	return EquilibriumTemperature(q)
}

// SolarScaledEquilibrium returns the equilibrium temperature after the
// solar constant is scaled by the given factor. With the fourth-power
// law, scaling the solar constant by f scales the temperature by
// f^(1/4).
func SolarScaledEquilibrium(p PlanetParams, factor float64) (float64, error) {
	if factor <= 0 {
		return 0, ErrSolarConstantNonPositive
	}
	q := p.WithSolar(p.SolarConstant * factor)
	return EquilibriumTemperature(q)
}

// TemperatureRatioForSolarFactor is the closed-form temperature ratio
// for a given solar scaling factor under the fourth-power law.
func TemperatureRatioForSolarFactor(factor float64) float64 {
	return FourthRoot(factor)
}

// EmissivityEffect returns the equilibrium temperature after the
// emissivity has been changed to the given value. Lower emissivity
// traps more radiation and therefore raises the temperature; the
// function keeps the albedo and solar constant unchanged.
func EmissivityEffect(p PlanetParams, emissivity float64) (float64, error) {
	if emissivity <= 0 || emissivity > 1 {
		return 0, ErrEmissivityOutOfRange
	}
	q := p
	q.Emissivity = emissivity
	return EquilibriumTemperature(q)
}

// WarmingPercent expresses the temperature change between two states as
// a percentage of the reference temperature.
func WarmingPercent(before, after float64) float64 {
	if before <= 0 {
		return 0
	}
	return 100 * (after - before) / before
}
