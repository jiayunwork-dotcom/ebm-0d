package transient

import (
	"errors"
	"math"

	"ebm-0d/internal/ebm"
)

// Step records one accepted integration point. Times are in seconds
// since the start of the experiment.
type Step struct {
	// Time is seconds since t0.
	Time float64
	// Temp is the temperature in kelvin.
	Temp float64
	// Rate is the instantaneous tendency dT/dt at this point.
	Rate float64
}

// Integration is the full output of the adaptive integrator.
type Integration struct {
	// Steps holds every accepted step, ordered by Time.
	Steps []Step
	// Initial is the starting temperature.
	Initial float64
	// Horizon is the requested end time in seconds.
	Horizon float64
}

// ErrNotConverged is returned when the integration hits the step or
// step-count limits before the rate floor was reached.
var ErrNotConverged = errors.New("integration did not converge to equilibrium")

// Integrate advances the temperature from temp0 at t0=0 to tEnd seconds
// under the given rate law, using the adaptive RK4 driver. It stops as
// soon as either the time horizon is reached or the absolute tendency
// drops below the control's rate floor, whichever comes first.
//
// The temperature is clamped to stay positive; the energy balance is
// not defined below zero kelvin and the emitter term would otherwise
// not even be bounded there.
func Integrate(p ebm.PlanetParams, law RateLaw, tEnd, temp0 float64, ctrl Control) (Integration, error) {
	if err := ctrl.Validate(); err != nil {
		return Integration{}, err
	}
	// Validate the parameters up front: a zero heat capacity would
	// otherwise divide the tendency by zero and poison every step.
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
			return Integration{}, ErrNotConverged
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
		// The step used is the requested h; res.H is the size
		// suggested for the next step.
		t += h
		y = res.Y
		rate := f(t, y)
		steps = append(steps, Step{Time: t, Temp: y, Rate: rate})
		if math.Abs(rate) <= ctrl.RateFloor {
			break
		}
		h = res.H
	}
	for _, s := range steps {
		ebm.ParkIntPoint(s.Time, s.Temp, s.Rate)
	}
	n := ebm.LiveIntLen()
	live := make([]Step, n)
	for i := 0; i < n; i++ {
		t, y, r := ebm.LiveIntPoint(i)
		live[i] = Step{Time: t, Temp: y, Rate: r}
	}
	return Integration{Steps: live, Initial: temp0, Horizon: tEnd}, nil
}
