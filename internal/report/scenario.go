package report

// Scenario is the input document for a step-response experiment. Field
// names in the JSON file use the lower-case underscore naming that the
// example files follow.
type Scenario struct {
	// Name is a free-form label printed in the output header.
	Name string `json:"name"`

	// SolarBase is the solar constant before the step, W m^-2. It
	// defines the equilibrium the planet starts from when no explicit
	// initial temperature is given.
	SolarBase float64 `json:"solar_base"`

	// SolarStep is the solar constant after the step, W m^-2. The
	// balance and the relaxation curve are both computed against this
	// value. When omitted it defaults to SolarBase.
	SolarStep *float64 `json:"solar_step"`

	// Albedo is the planetary albedo in [0, 1).
	Albedo float64 `json:"albedo"`

	// Emissivity is the infrared emissivity in (0, 1].
	Emissivity float64 `json:"emissivity"`

	// HeatCapacity is the effective heat capacity in J m^-2 K^-1.
	HeatCapacity float64 `json:"heat_capacity"`

	// InitialTemperature is the temperature at the start of the step
	// experiment, in kelvin. When omitted, the equilibrium of the base
	// solar constant is used, i.e. the planet starts fully settled and
	// is then perturbed.
	InitialTemperature *float64 `json:"initial_temperature"`

	// Years is the integration horizon in years.
	Years float64 `json:"years"`

	// Path records the file the scenario was loaded from, when loaded
	// through LoadScenario. It is used only for error messages.
	Path string `json:"-"`
}

// BaseSolar returns the solar constant to use before the step, which is
// SolarBase unless it was left at zero (the JSON zero value), in which
// case the step value is the only solar value available.
func (s *Scenario) BaseSolar() float64 {
	if s.SolarBase > 0 {
		return s.SolarBase
	}
	return s.StepSolar()
}

// StepSolar returns the solar constant to use after the step. An
// explicit value always wins, even when it is invalid, so the
// validation pass can report it; only an omitted field falls back to
// the base value, turning the run into a plain balance check.
func (s *Scenario) StepSolar() float64 {
	if s.SolarStep != nil {
		return *s.SolarStep
	}
	return s.BaseSolar()
}

// HorizonYears returns the integration horizon, defaulting to 20 years
// when the field was left empty.
func (s *Scenario) HorizonYears() float64 {
	if s.Years > 0 {
		return s.Years
	}
	return defaultYears
}
