package ebm

import (
	"fmt"
	"strings"
)

// PlanetParams bundles every scalar describing a zero-dimensional
// planet. All fields use SI units except where noted.
type PlanetParams struct {
	// SolarConstant is the incoming solar irradiance at the top of
	// the atmosphere, in W m^-2. Earth's value is about 1361.
	SolarConstant float64

	// Albedo is the fraction of sunlight reflected back to space,
	// a dimensionless number in the half-open interval [0, 1).
	Albedo float64

	// Emissivity is the infrared emissivity of the emitting layer,
	// a dimensionless number in the half-open interval (0, 1].
	Emissivity float64

	// HeatCapacity is the effective heat capacity of the column in
	// J m^-2 K^-1. It controls how fast the temperature responds to
	// an imbalance.
	HeatCapacity float64
}

// WithSolar returns a copy of p whose solar constant has been replaced
// by the given value. It is the canonical way to build the "after a
// step" parameter set without mutating the original.
func (p PlanetParams) WithSolar(solar float64) PlanetParams {
	p.SolarConstant = solar
	return p
}

// String renders a compact, single-line description of the parameters.
func (p PlanetParams) String() string {
	return fmt.Sprintf(
		"solar=%.4g W/m^2 albedo=%.4g emissivity=%.4g capacity=%.4g J/(m^2 K)",
		p.SolarConstant, p.Albedo, p.Emissivity, p.HeatCapacity,
	)
}

// Fields returns a key/value listing used by the report package to
// render the parameter block of the command output.
func (p PlanetParams) Fields() [][2]string {
	return [][2]string{
		{"solar constant", fmt.Sprintf("%.4g W/m^2", p.SolarConstant)},
		{"albedo", fmt.Sprintf("%.4g", p.Albedo)},
		{"emissivity", fmt.Sprintf("%.4g", p.Emissivity)},
		{"heat capacity", fmt.Sprintf("%.4g J/(m^2 K)", p.HeatCapacity)},
	}
}

// SetFrom fills the fields from a flat key/value map. Unknown keys are
// ignored; this keeps the function useful for merging configuration
// overlays without failing on unrelated entries.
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

// Normalised returns the dimensionless combination
// S(1-A)/(4*eps*sigma) used throughout the package. Its fourth root is
// the equilibrium temperature.
func (p PlanetParams) Normalised() float64 {
	return p.SolarConstant * (1 - p.Albedo) / (4 * p.Emissivity * StefanBoltzmann)
}
