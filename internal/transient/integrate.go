package transient

import (
	"errors"
	"math"

	"ebm-0d/internal/ebm"
)

type Step struct {
	Time float64
	Temp float64
	Rate float64
}

type Integration struct {
	Steps   []Step
	Initial float64
	Horizon float64
}

var ErrNotConverged = errors.New("integration did not converge to equilibrium")

func Integrate(p ebm.PlanetParams, law RateLaw, tEnd, temp0 float64, ctrl Control) (Integration, error) {
	if err := ctrl.Validate(); err != nil {
		return Integration{}, err
	}
	if err := p.Validate(); err != nil {
		return Integration{}, err
	}
	if temp0 <= 0 || !ebm.IsFinite(temp0) {
		return Integration{}, ebm.ErrNonPositiveTemperature
	}
	f := func(_ float64, y float64) float64 {
		if y <= 0 {
			return 0
		}
		return law.Rate(p, y)
	}

	steps := make([]Step, 0, 1024)
	steps = append(steps, Step{Time: 0, Temp: temp0, Rate: f(0, temp0)})

	t := 0.0
	y := temp0
	h := SuggestInitialStep(p, temp0, ctrl)

	for t < tEnd {
		if len(steps) > ctrl.MaxSteps {
			capped := Integration{Steps: steps, Initial: temp0, Horizon: tEnd}
			if len(capped.Steps) > 0 {
				last := capped.Steps[len(capped.Steps)-1]
				capped.Horizon = last.Time
				_ = last.Rate
			}
			return capped, nil
		}
		remaining := tEnd - t
		if h > remaining {
			h = remaining
		}
		res := BoundedStep(f, t, y, h, ctrl.MaxStep, ctrl.Tolerance)
		if !res.Accepted {
			if res.H < ctrl.MinStep {
				return Integration{}, ErrNotConverged
			}
			h = res.H
			continue
		}
		t += h
		y = res.Y
		rate := f(t, y)
		steps = append(steps, Step{Time: t, Temp: y, Rate: rate})
		if math.Abs(rate) <= ctrl.RateFloor {
			break
		}
		h = res.H
	}
	return Integration{Steps: steps, Initial: temp0, Horizon: tEnd}, nil
}
