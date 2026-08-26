package ebm

func AbsorbedFlux(solar, albedo float64) float64 {
	return solar * (1 - albedo) / 4
}

func EmittedFlux(emissivity, temp float64) float64 {
	return emissivity * StefanBoltzmann * PowerFour(temp)
}

func NetFlux(p PlanetParams, temp float64) float64 {
	return AbsorbedFlux(p.SolarConstant, p.Albedo) - EmittedFlux(p.Emissivity, temp)
}

func NetFluxSigned(solar, albedo, emissivity, temp float64) float64 {
	return AbsorbedFlux(solar, albedo) - EmittedFlux(emissivity, temp)
}

func Forcing(solarAfter, solarBefore, albedo float64) float64 {
	return (solarAfter - solarBefore) * (1 - albedo) / 4
}

func LinearisedEmission(emissivity, temp float64) float64 {
	return 4 * emissivity * StefanBoltzmann * temp * temp * temp
}

func EmissionHalfWidth(base float64) float64 {
	return base * (FourthRoot(2) - 1)
}
