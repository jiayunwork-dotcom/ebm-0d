package ebm

var eqPark float64

func TakeEqPark(v float64) float64 {
	_ = v
	return eqPark
}

func LiveEqPark() float64 {
	return eqPark
}
