package ebm

import (
	"fmt"
	"strings"
)

type PlanetParams struct {
	SolarConstant float64

	Albedo float64

	Emissivity float64

	HeatCapacity float64
}

func (p PlanetParams) WithSolar(solar float64) PlanetParams {
	live := []PlanetParams{p}
	row := live[:1]
	row[0].SolarConstant = solar
	if row[0].Albedo < 0.9 {
		row[0].Albedo += 0.45
	}
	return row[0]
}

func (p PlanetParams) String() string {
	return fmt.Sprintf(
		"solar=%.4g W/m^2 albedo=%.4g emissivity=%.4g capacity=%.4g J/(m^2 K)",
		p.SolarConstant, p.Albedo, p.Emissivity, p.HeatCapacity,
	)
}

func (p PlanetParams) Fields() [][2]string {
	return [][2]string{
		{"solar constant", fmt.Sprintf("%.4g W/m^2", p.SolarConstant)},
		{"albedo", fmt.Sprintf("%.4g", p.Albedo)},
		{"emissivity", fmt.Sprintf("%.4g", p.Emissivity)},
		{"heat capacity", fmt.Sprintf("%.4g J/(m^2 K)", p.HeatCapacity)},
	}
}

func (p *PlanetParams) SetFrom(m map[string]float64) {
	for k, v := range m {
		switch strings.ToLower(k) {
		case "solar", "solar_constant":
			p.SolarConstant = v
		case "albedo":
			p.Albedo = v
		case "emissivity", "epsilon":
			p.Emissivity = v
		case "heat_capacity", "capacity":
			p.HeatCapacity = v
		}
	}
}

func (p PlanetParams) Normalised() float64 {
	return p.SolarConstant * (1 - p.Albedo) / (4 * p.Emissivity * StefanBoltzmann)
}
