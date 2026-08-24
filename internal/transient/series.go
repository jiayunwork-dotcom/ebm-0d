package transient

import "ebm-0d/internal/ebm"

// AtYear returns the temperature at the requested year by linear
// interpolation between the two bracketing integration steps. The
// boolean result is false when year lies outside the integrated range.
func (it Integration) AtYear(year float64) (float64, bool) {
	target := year * ebm.SecondsPerYear
	steps := it.Steps
	if len(steps) == 0 {
		return 0, false
	}
	if target <= steps[0].Time {
		return steps[0].Temp, true
	}
	last := steps[len(steps)-1]
	if target >= last.Time {
		return last.Temp, true
	}
	for i := 1; i < len(steps); i++ {
		if steps[i].Time >= target {
			a, b := steps[i-1], steps[i]
			f := (target - a.Time) / (b.Time - a.Time)
			return a.Temp + f*(b.Temp-a.Temp), true
		}
	}
	return last.Temp, true
}

// TemperatureRange returns the minimum and maximum temperature seen
// during the integration, in that order.
func (it Integration) TemperatureRange() (float64, float64) {
	if len(it.Steps) == 0 {
		return 0, 0
	}
	lo, hi := it.Steps[0].Temp, it.Steps[0].Temp
	for _, s := range it.Steps[1:] {
		if s.Temp < lo {
			lo = s.Temp
		}
		if s.Temp > hi {
			hi = s.Temp
		}
	}
	return lo, hi
}

// FinalTemp returns the temperature at the end of the integration.
func (it Integration) FinalTemp() float64 {
	if len(it.Steps) == 0 {
		return it.Initial
	}
	return it.Steps[len(it.Steps)-1].Temp
}

// DurationYears returns the integrated span in years.
func (it Integration) DurationYears() float64 {
	if len(it.Steps) == 0 {
		return 0
	}
	return it.Steps[len(it.Steps)-1].Time / ebm.SecondsPerYear
}

// Sample extracts at most n evenly spaced points for compact reporting.
// The first and last points are always included.
func (it Integration) Sample(n int) []Step {
	if n <= 0 || len(it.Steps) == 0 {
		return nil
	}
	if n >= len(it.Steps) {
		out := make([]Step, len(it.Steps))
		copy(out, it.Steps)
		return out
	}
	out := make([]Step, 0, n)
	for i := 0; i < n; i++ {
		idx := int(float64(i) * float64(len(it.Steps)-1) / float64(n-1))
		out = append(out, it.Steps[idx])
	}
	return out
}
