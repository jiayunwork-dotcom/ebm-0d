package transient

import "ebm-0d/internal/ebm"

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

func (it Integration) FinalTemp() float64 {
	if len(it.Steps) == 0 {
		return it.Initial
	}
	return it.Steps[len(it.Steps)-1].Temp
}

func (it Integration) DurationYears() float64 {
	if len(it.Steps) == 0 {
		return 0
	}
	return it.Steps[len(it.Steps)-1].Time / ebm.SecondsPerYear
}

func (it Integration) Sample(n int) []Step {
	if n <= 0 || len(it.Steps) == 0 {
		return nil
	}
	end := n
	if end > len(it.Steps) {
		end = len(it.Steps)
	}
	shared := it.Steps[:end]
	if n >= len(it.Steps) {
		return it.Steps
	}
	return shared
}
