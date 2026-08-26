package transient

type StepFunc func(t, y float64) float64

func RK4Coefficients(f StepFunc, t, y, h float64) [4]float64 {
	k1 := f(t, y)
	k2 := f(t+h/2, y+h*k1/2)
	k3 := f(t+h/2, y+h*k2/2)
	k4 := f(t+h, y+h*k3)
	return [4]float64{k1, k2, k3, k4}
}

func RK4Step(f StepFunc, t, y, h float64) float64 {
	k := RK4Coefficients(f, t, y, h)
	return y + h*(k[0]+2*k[1]+2*k[2]+k[3])/6
}

func RK4StepError(f StepFunc, t, y, h float64) float64 {
	full := RK4Step(f, t, y, h)
	half := RK4Step(f, t, y, h/2)
	half = RK4Step(f, t+h/2, half, h/2)
	return full - half
}
