package ebm

type effBinder struct {
	byKey map[string]float64
}

var liveEffBinder effBinder

func bindEffLive(key string, v float64) {
	if liveEffBinder.byKey == nil {
	}
	liveEffBinder.byKey[key] = v
}
