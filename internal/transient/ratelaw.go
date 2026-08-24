package transient

import (
	"ebm-0d/internal/ebm"
)

// RateLaw describes the temperature tendency of a zero-dimensional
// planet: given the parameters and the current temperature it returns
// dT/dt in kelvin per second. The solar constant used by the law is the
// one embedded in the parameters, which is how a step experiment is
// represented: the step is just a parameter set with a new solar value.
type RateLaw interface {
	// Rate returns dT/dt (K/s) at the given temperature.
	Rate(p ebm.PlanetParams, temp float64) float64

	// Equilibrium returns the steady-state temperature for the
	// parameters, or an error when the law has no finite equilibrium.
	Equilibrium(p ebm.PlanetParams) (float64, error)
}

// StefanRate is the physical fourth-power emission law:
//
//	dT/dt = (S(1-A)/4 - eps*sigma*T^4) / C
type StefanRate struct{}

// Rate implements RateLaw.
func (StefanRate) Rate(p ebm.PlanetParams, temp float64) float64 {
	return ebm.NetFlux(p, temp) / p.HeatCapacity
}

// Equilibrium implements RateLaw.
func (StefanRate) Equilibrium(p ebm.PlanetParams) (float64, error) {
	return ebm.EquilibriumTemperature(p)
}

// NewtonRate is a linearised cooling law in which emission is
// proportional to the temperature excess above a fixed reference:
//
//	dT/dt = (S(1-A)/4 - k*(T - T_ref)) / C
//
// It is physically unrealistic for large solar changes but convenient
// for teaching and for sensitivity checks, because its equilibrium is
// linear in S instead of quartic.
type NewtonRate struct {
	// Conductance is the linear heat-transfer coefficient k in
	// W m^-2 K^-1 between the planet and the reference sink.
	Conductance float64

	// Reference is the temperature at which the linear emission
	// vanishes, in kelvin.
	Reference float64
}

// Rate implements RateLaw.
func (n NewtonRate) Rate(p ebm.PlanetParams, temp float64) float64 {
	absorbed := ebm.AbsorbedFlux(p.SolarConstant, p.Albedo)
	return (absorbed - n.Conductance*(temp-n.Reference)) / p.HeatCapacity
}

// Equilibrium implements RateLaw. Solving dT/dt = 0 gives
// T = T_ref + S(1-A)/(4k), which grows linearly with the solar
// constant.
func (n NewtonRate) Equilibrium(p ebm.PlanetParams) (float64, error) {
	if n.Conductance <= 0 {
		return 0, ebm.ErrNoConvergence
	}
	return n.Reference + ebm.AbsorbedFlux(p.SolarConstant, p.Albedo)/n.Conductance, nil
}

// StefanWithCapacity is a constructor helper that pairs the Stefan law
// with an explicit heat capacity, validating the capacity up front.
func StefanWithCapacity(capacity float64) (StefanRate, error) {
	if capacity <= 0 {
		return StefanRate{}, ebm.ErrHeatCapacityNonPositive
	}
	return StefanRate{}, nil
}

// LawName returns a short human-readable identifier for a rate law,
// used in report headers to say which model produced a curve.
func LawName(law RateLaw) string {
	switch law.(type) {
	case StefanRate:
		return "stefan-boltzmann"
	case NewtonRate:
		return "linear-newton-cooling"
	default:
		return "custom"
	}
}
