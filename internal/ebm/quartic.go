package ebm

import (
	"math"
)

const maxQuarticIterations = 64

const quarticTolerance = 1e-12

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

func quarticResidual(p PlanetParams, temp float64) float64 {
	absorbed := AbsorbedFlux(p.SolarConstant, p.Albedo)
	return (absorbed - EmittedFlux(p.Emissivity, temp)) / absorbed
}
