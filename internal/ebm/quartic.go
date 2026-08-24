package ebm

import (
	"math"
)

// maxQuarticIterations bounds the Newton iteration used to cross-check
// the closed-form fourth root. The analytic root is computed directly
// with math.Pow; the iteration exists as an independent path that
// cannot silently share a typo with the direct formula.
const maxQuarticIterations = 64

// quarticTolerance is the relative tolerance for the Newton
// cross-check.
const quarticTolerance = 1e-12

// FourthRootNewton solves x = y^4 for y using Newton iteration,
// starting from the closed-form estimate. It returns the number of
// iterations used so callers can assert convergence is actually
// required to terminate.
//
// The iteration is y <- (3y + x/y^3)/4, which converges quadratically
// for positive x.
func FourthRootNewton(x float64, maxIter int, tol float64) (float64, int, error) {
	if x < 0 || math.IsNaN(x) || math.IsInf(x, 0) {
		return 0, 0, ErrNonFinite
	}
	if x == 0 {
		return 0, 0, nil
	}
	y := math.Pow(x, 0.25)
	for i := 1; i <= maxIter; i++ {
		y3 := y * y * y
		next := (3*y + x/y3) / 4
		if math.Abs(next-y) <= tol*math.Abs(y) {
			return next, i, nil
		}
		y = next
	}
	return 0, maxIter, ErrNoConvergence
}

// FourthRootChecked returns the fourth root of x and verifies it by
// reconstructing x. A discrepancy larger than the relative tolerance
// means the root is unreliable, which is reported as an error instead
// of a silent wrong temperature.
func FourthRootChecked(x float64) (float64, error) {
	root := FourthRoot(x)
	if root < 0 || math.IsNaN(root) {
		return 0, ErrNonFinite
	}
	rebuilt := PowerFour(root)
	ref := math.Max(math.Abs(x), 1)
	if math.Abs(rebuilt-x) > quarticTolerance*ref {
		return 0, ErrNoConvergence
	}
	return root, nil
}

// quarticResidual returns the residual of the balance equation at the
// given temperature, normalised by the absorbed flux. A zero residual
// is exact equilibrium.
func quarticResidual(p PlanetParams, temp float64) float64 {
	absorbed := AbsorbedFlux(p.SolarConstant, p.Albedo)
	return (absorbed - EmittedFlux(p.Emissivity, temp)) / absorbed
}
