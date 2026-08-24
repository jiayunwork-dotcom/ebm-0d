package transient

import (
	"fmt"
	"strings"

	"ebm-0d/internal/ebm"
)

// Diagnostics summarises an integration run. It is the information a
// user needs to judge whether the computed relaxation curve is
// trustworthy.
type Diagnostics struct {
	// Steps is the number of accepted integration steps.
	Steps int

	// RejectedSteps is the number of step attempts that failed the
	// tolerance and were retried with a smaller size.
	RejectedSteps int

	// InitialTemp and FinalTemp bracket the temperature range covered.
	InitialTemp float64
	FinalTemp   float64

	// FinalRate is the last tendency, near zero when the integration
	// settled before the horizon.
	FinalRate float64

	// Settled reports whether the rate floor terminated the run early.
	Settled bool

	// Truncated reports whether the run hit MaxSteps before settling.
	Truncated bool
}

// RateFloor is the tendency magnitude below which an integration is
// considered settled. It mirrors the default control value.
const RateFloor = 1e-10

// Diagnose builds a Diagnostics value from an integration. The number
// of rejected steps is reconstructed by re-running the stepper is not
// possible after the fact, so the integrator records it on the
// Integration when available; a zero means the driver did not track it.
func Diagnose(it Integration) Diagnostics {
	d := Diagnostics{
		InitialTemp: it.Initial,
		FinalTemp:   it.FinalTemp(),
		Steps:       len(it.Steps),
	}
	if len(it.Steps) == 0 {
		return d
	}
	last := it.Steps[len(it.Steps)-1]
	d.FinalRate = last.Rate
	d.Settled = d.FinalRate <= RateFloor && last.Time < it.Horizon*(1-1e-9)
	d.Truncated = len(it.Steps) >= maxStepsDefault
	return d
}

// maxStepsDefault mirrors the step-count cap of the default control.
const maxStepsDefault = 10_000_000

// String renders the diagnostics as a compact multi-line block.
func (d Diagnostics) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "steps=%d rejected=%d\n", d.Steps, d.RejectedSteps)
	fmt.Fprintf(&b, "temperature: %.4g K -> %.4g K\n", d.InitialTemp, d.FinalTemp)
	state := "settled"
	if d.Truncated {
		state = "truncated at step limit"
	} else if !d.Settled {
		state = "reached horizon"
	}
	fmt.Fprintf(&b, "final tendency: %.3g K/s (%s)\n", d.FinalRate, state)
	return b.String()
}

// DeltaT returns the total temperature change covered by the run.
func (d Diagnostics) DeltaT() float64 {
	return d.FinalTemp - d.InitialTemp
}

// ConvergedAtHorizon reports whether the final temperature is within
// the given tolerance of the equilibrium after the integration window.
func ConvergedAtHorizon(it Integration, equilibrium, tol float64) bool {
	return it.FinalTemp() >= equilibrium-tol && it.FinalTemp() <= equilibrium+tol
}

// YearSpacing returns the average wall-clock years per step, useful for
// judging whether the adaptive driver wasted steps on a slow problem.
func YearSpacing(it Integration) float64 {
	if len(it.Steps) < 2 {
		return 0
	}
	dt := it.Steps[len(it.Steps)-1].Time - it.Steps[0].Time
	return dt / float64(len(it.Steps)-1) / ebm.SecondsPerYear
}
