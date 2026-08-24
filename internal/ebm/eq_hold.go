package ebm

var eqHold float64
var eqHeld bool

func takeEqLive(v float64) float64 {
	if !eqHeld {
		eqHold = v
		eqHeld = true
	}
	return eqHold
}
