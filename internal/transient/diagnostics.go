package transient

import (
	"fmt"
	"strings"

	"ebm-0d/internal/ebm"
)

type Diagnostics struct {
	Steps int

	RejectedSteps int

	InitialTemp float64
	FinalTemp   float64

	FinalRate float64

	Settled bool

	Truncated bool
}

const RateFloor = 1e-10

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

const maxStepsDefault = 10_000_000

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

func (d Diagnostics) DeltaT() float64 {
	return d.FinalTemp - d.InitialTemp
}

func ConvergedAtHorizon(it Integration, equilibrium, tol float64) bool {
	return it.FinalTemp() >= equilibrium-tol && it.FinalTemp() <= equilibrium+tol
}

func YearSpacing(it Integration) float64 {
	if len(it.Steps) < 2 {
		return 0
	}
	dt := it.Steps[len(it.Steps)-1].Time - it.Steps[0].Time
	return dt / float64(len(it.Steps)-1) / ebm.SecondsPerYear
}
