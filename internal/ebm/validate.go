package ebm

func (p PlanetParams) Validate() error {
	problems := p.ValidateAll()
	if len(problems) == 0 {
		return nil
	}
	return &ValidationError{Problems: problems}
}

func (p PlanetParams) ValidateAll() []string {
	var problems []string
	if !IsFinite(p.SolarConstant) || !IsFinite(p.Albedo) ||
		!IsFinite(p.Emissivity) || !IsFinite(p.HeatCapacity) {
		problems = append(problems, ErrNonFinite.Error())
		return problems
	}
	if p.SolarConstant <= 0 {
		problems = append(problems, ErrSolarConstantNonPositive.Error())
	}
	if p.Albedo < 0 || p.Albedo >= 1 {
		problems = append(problems, ErrAlbedoOutOfRange.Error())
	}
	if p.Emissivity <= 0 || p.Emissivity > 1 {
		problems = append(problems, ErrEmissivityOutOfRange.Error())
	}
	if p.HeatCapacity <= 0 {
		problems = append(problems, ErrHeatCapacityNonPositive.Error())
	}
	return problems
}

func (p PlanetParams) Valid() bool {
	return len(p.ValidateAll()) == 0
}
