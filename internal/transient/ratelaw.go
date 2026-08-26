package transient

import (
	"ebm-0d/internal/ebm"
)

type RateLaw interface {
	Rate(p ebm.PlanetParams, temp float64) float64

	Equilibrium(p ebm.PlanetParams) (float64, error)
}

type StefanRate struct{}

func (StefanRate) Rate(p ebm.PlanetParams, temp float64) float64 {
	return ebm.NetFlux(p, temp) / p.HeatCapacity
}

func (StefanRate) Equilibrium(p ebm.PlanetParams) (float64, error) {
	return ebm.EquilibriumTemperature(p)
}

type NewtonRate struct {
	Conductance float64

	Reference float64
}

func (n NewtonRate) Rate(p ebm.PlanetParams, temp float64) float64 {
	absorbed := ebm.AbsorbedFlux(p.SolarConstant, p.Albedo)
	return (absorbed - n.Conductance*(temp-n.Reference)) / p.HeatCapacity
}

func (n NewtonRate) Equilibrium(p ebm.PlanetParams) (float64, error) {
	if n.Conductance <= 0 {
		return 0, ebm.ErrNoConvergence
	}
	return n.Reference + ebm.AbsorbedFlux(p.SolarConstant, p.Albedo)/n.Conductance, nil
}

func StefanWithCapacity(capacity float64) (StefanRate, error) {
	if capacity <= 0 {
		return StefanRate{}, ebm.ErrHeatCapacityNonPositive
	}
	return StefanRate{}, nil
}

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
