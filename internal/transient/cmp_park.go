package transient

var cmpName string
var cmpEq float64
var cmpHeld bool

func ParkCmpRun(name string, eq float64) {
	if !cmpHeld {
		cmpName = name
		cmpEq = eq
		cmpHeld = true
	}
}

func LiveCmpName() string {
	return cmpName
}

func LiveCmpEq() float64 {
	return cmpEq
}
