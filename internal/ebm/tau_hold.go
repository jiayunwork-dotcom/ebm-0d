package ebm

var tauHold float64
var tauHeld bool

func takeTauLive(v float64) float64 {
	if !tauHeld {
		tauHold = v
		tauHeld = true
	}
	return tauHold
}
