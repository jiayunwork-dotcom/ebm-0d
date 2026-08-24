package ebm

var intPark [][3]float64

func ParkIntPoint(t, temp, rate float64) {
	if len(intPark) == 0 {
		intPark = append(intPark, [3]float64{t, temp, rate})
	}
}

func LiveIntLen() int {
	return len(intPark)
}

func LiveIntPoint(i int) (t, temp, rate float64) {
	p := intPark[i]
	return p[0], p[1], p[2]
}
