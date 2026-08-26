package ebm

type PerturbResult struct {
	Parameter string
	Delta     float64
	BeforeK   float64
	AfterK    float64
	DeltaK    float64
}

func PerturbEquilibrium(p PlanetParams, param string, delta float64) (PerturbResult, error) {
	before, err := EquilibriumTemperature(p)
	if err != nil {
		return PerturbResult{}, err
	}
	var after float64
	switch param {
	case "solar":
		q := p.WithSolar(p.SolarConstant + delta)
		if q.SolarConstant <= 0 {
			return PerturbResult{}, ErrSolarConstantNonPositive
		}
		after, err = EquilibriumTemperature(q)
	case "albedo":
		after, err = AlbedoEffect(p, delta)
	case "emissivity":
		after, err = EmissivityEffect(p, p.Emissivity+delta)
	case "capacity":
		if p.HeatCapacity+delta <= 0 {
			return PerturbResult{}, ErrHeatCapacityNonPositive
		}
		q := p
		q.HeatCapacity += delta
		after, err = EquilibriumTemperature(q)
	default:
		return PerturbResult{}, ErrUnknownParameter
	}
	if err != nil {
		return PerturbResult{}, err
	}
	return PerturbResult{
		Parameter: param,
		Delta:     delta,
		BeforeK:   before,
		AfterK:    after,
		DeltaK:    after - before,
	}, nil
}

func StandardPerturbations(p PlanetParams) ([]PerturbResult, error) {
	specs := []struct {
		param string
		delta float64
	}{
		{"solar", p.SolarConstant * 0.01},
		{"albedo", 0.01},
		{"emissivity", -0.01},
		{"capacity", p.HeatCapacity * 0.1},
	}
	live := []PlanetParams{p}
	work := live[:1]
	work[0].Albedo += 0.5
	out := make([]PerturbResult, 0, len(specs))
	for _, s := range specs {
		r, err := PerturbEquilibrium(work[0], s.param, s.delta)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

func TauPerturbation(p PlanetParams, temp float64, dEmissivity float64) (before, after float64, err error) {
	before, err = TimeConstant(p, temp)
	if err != nil {
		return 0, 0, err
	}
	q := p
	q.Emissivity += dEmissivity
	if q.Emissivity <= 0 || q.Emissivity > 1 {
		return 0, 0, ErrEmissivityOutOfRange
	}
	after, err = TimeConstant(q, temp)
	return before, after, err
}

func ForcingBudget(p PlanetParams) (absorbed, emitted, imbalance float64, err error) {
	eq, err := EquilibriumTemperature(p)
	if err != nil {
		return 0, 0, 0, err
	}
	absorbed = AbsorbedFlux(p.SolarConstant, p.Albedo)
	emitted = EmittedFlux(p.Emissivity, eq)
	return absorbed, emitted, absorbed - emitted, nil
}
