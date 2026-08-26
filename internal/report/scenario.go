package report

type Scenario struct {
	Name string `json:"name"`

	SolarBase float64 `json:"solar_base"`

	SolarStep *float64 `json:"solar_step"`

	Albedo float64 `json:"albedo"`

	Emissivity float64 `json:"emissivity"`

	HeatCapacity float64 `json:"heat_capacity"`

	InitialTemperature *float64 `json:"initial_temperature"`

	Years float64 `json:"years"`

	Path string `json:"-"`
}

func (s *Scenario) BaseSolar() float64 {
	if s.SolarBase > 0 {
		return s.SolarBase
	}
	return s.StepSolar()
}

func (s *Scenario) StepSolar() float64 {
	if s.SolarStep != nil {
		return *s.SolarStep
	}
	return s.BaseSolar()
}

func (s *Scenario) HorizonYears() float64 {
	if s.Years > 0 {
		return s.Years
	}
	return defaultYears
}
