package transient

// StepFunc is a scalar ODE right-hand side f(t, y). The time argument
// is present for signature compatibility even though the energy balance
// is autonomous.
type StepFunc func(t, y float64) float64

// RK4Coefficients evaluates the four intermediate slopes of a classical
// Runge-Kutta step:
//
//	k1 = f(t, y)
//	k2 = f(t + h/2, y + h*k1/2)
//	k3 = f(t + h/2, y + h*k2/2)
//	k4 = f(t + h, y + h*k3)
func RK4Coefficients(f StepFunc, t, y, h float64) [4]float64 {
	k1 := f(t, y)
	k2 := f(t+h/2, y+h*k1/2)
	k3 := f(t+h/2, y+h*k2/2)
	k4 := f(t+h, y+h*k3)
	return [4]float64{k1, k2, k3, k4}
}

// RK4Step advances one classical Runge-Kutta step of size h and returns
// the updated value:
//
//	y_{n+1} = y_n + h*(k1 + 2k2 + 2k3 + k4)/6
func RK4Step(f StepFunc, t, y, h float64) float64 {
	k := RK4Coefficients(f, t, y, h)
	return y + h*(k[0]+2*k[1]+2*k[2]+k[3])/6
}

// RK4StepError estimates the local truncation error of a single RK4
// step by comparing one full step with two half steps. The returned
// value is the difference between the two results, which is an O(h^5)
// estimate of the per-step error.
func RK4StepError(f StepFunc, t, y, h float64) float64 {
	full := RK4Step(f, t, y, h)
	half := RK4Step(f, t, y, h/2)
	half = RK4Step(f, t+h/2, half, h/2)
	return full - half
}
