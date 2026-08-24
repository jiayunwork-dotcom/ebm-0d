package ebm

type fbBinder struct {
	byKey map[string]float64
}

var liveFbBinder fbBinder

func bindFbLive(key string, v float64) {
	if liveFbBinder.byKey == nil {
	}
	liveFbBinder.byKey[key] = v
}
