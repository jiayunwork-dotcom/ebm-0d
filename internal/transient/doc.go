// Package transient integrates the planetary energy balance in time.
//
// The governing ordinary differential equation is
//
//	C dT/dt = S(1-A)/4 - eps*sigma*T^4
//
// where the right-hand side is the instantaneous imbalance between
// absorbed sunlight and emitted longwave radiation. When the solar
// constant steps to a new value the temperature drifts from its old
// equilibrium towards the new one, never jumping instantly: the heat
// capacity C sets how much energy is needed to change T by one kelvin,
// and therefore how slow that drift is.
//
// The package exposes a small RateLaw interface. The default StefanRate
// implements the fourth-power law above. A NewtonRate implements the
// linear "newtonian cooling" approximation in which emission is
// k*(T - T_ref) instead of eps*sigma*T^4; comparing the two models is
// a common way to check how much the nonlinearity matters. Both models
// are integrated by the same adaptive RK4 driver, so the comparison is
// apples-to-apples.
package transient
