package ebm

// AbsorbedFlux returns the shortwave flux absorbed by the planet per
// unit area, S(1-A)/4. The factor of four is geometric: the planet
// intercepts sunlight on a disk of area pi*R^2 but emits over a sphere
// of area 4*pi*R^2.
//
// Dropping the four makes the absorbed flux four times larger and would
// push the Earth-like equilibrium temperature to roughly 400 K, so the
// division is part of the physical contract, not a numerical detail.
func AbsorbedFlux(solar, albedo float64) float64 {
	return solar * (1 - albedo) / 4
}

// EmittedFlux returns the longwave flux radiated to space by a surface
// at temperature temp with emissivity eps, eps*sigma*T^4.
func EmittedFlux(emissivity, temp float64) float64 {
	return emissivity * StefanBoltzmann * PowerFour(temp)
}

// NetFlux returns the instantaneous energy imbalance per unit area,
// positive when the planet warms up:
//
//	F = S(1-A)/4 - eps*sigma*T^4
func NetFlux(p PlanetParams, temp float64) float64 {
	return AbsorbedFlux(p.SolarConstant, p.Albedo) - EmittedFlux(p.Emissivity, temp)
}

// NetFluxSigned is NetFlux for explicit arguments, provided for callers
// that prefer not to build a PlanetParams value.
func NetFluxSigned(solar, albedo, emissivity, temp float64) float64 {
	return AbsorbedFlux(solar, albedo) - EmittedFlux(emissivity, temp)
}

// Forcing returns the radiative forcing in W m^-2 between two solar
// constants at the same albedo: the change in absorbed shortwave flux.
// A positive forcing corresponds to a solar brightening.
func Forcing(solarAfter, solarBefore, albedo float64) float64 {
	return (solarAfter - solarBefore) * (1 - albedo) / 4
}

// LinearisedEmission returns the derivative of the emitted flux with
// respect to temperature, 4*eps*sigma*T^3, which is the local slope of
// the emission curve. It is the denominator of the linearised time
// constant.
func LinearisedEmission(emissivity, temp float64) float64 {
	return 4 * emissivity * StefanBoltzmann * temp * temp * temp
}

// EmissionHalfWidth returns the temperature increase needed for the
// emitted flux to double relative to the given base temperature, under
// the pure fourth-power law. It is derived from the ratio condition
// (T/x)^4 = 2.
func EmissionHalfWidth(base float64) float64 {
	return base * (FourthRoot(2) - 1)
}
