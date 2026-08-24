// Package ebm implements the physical core of a zero-dimensional
// planetary energy balance model.
//
// A planet in this package is treated as a single well-mixed layer that
// exchanges energy with space through two channels:
//
//   - shortwave absorption of incoming sunlight, S(1-A)/4 per unit area,
//     where S is the solar constant and A the planetary albedo;
//   - longwave emission to space, eps*sigma*T^4, where eps is the infrared
//     emissivity, sigma the Stefan-Boltzmann constant and T the surface
//     temperature.
//
// At steady state the two fluxes balance:
//
//	S(1-A)/4 = eps*sigma*T^4
//
// which closes to an exact quartic root for the equilibrium temperature.
// The package also provides the linearised time constant used by the
// transient integrator in the sibling package "transient".
//
// All exported helpers take plain float64 arguments or a PlanetParams
// value and never write to package state, so they stay easy to test and
// easy to reason about.
package ebm
