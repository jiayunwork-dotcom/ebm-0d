package report

import (
	"ebm-0d/internal/ebm"
	"ebm-0d/internal/transient"
)

type PerturbRow struct {
	Parameter string  `json:"parameter"`
	Delta     float64 `json:"delta"`
	BeforeK   float64 `json:"before_k"`
	AfterK    float64 `json:"after_k"`
	DeltaK    float64 `json:"delta_k"`
}

type SensitivityJSON struct {
	Scenario           string       `json:"scenario"`
	EquilibriumK       float64      `json:"equilibrium_k"`
	TauYears           float64      `json:"tau_years"`
	GreenhouseK        float64      `json:"greenhouse_k"`
	SensitivityPerWatt float64      `json:"sensitivity_per_watt_k_per_w"`
	Perturbations      []PerturbRow `json:"perturbations"`
	ForcingWm2         struct {
		Absorbed  float64 `json:"absorbed"`
		Emitted   float64 `json:"emitted"`
		Imbalance float64 `json:"imbalance"`
	} `json:"forcing_w_m2"`
}

func SensitivityAnalyze(sc *Scenario, law transient.RateLaw) (*SensitivityJSON, error) {
	_, step, err := sc.ApplyDefaults()
	if err != nil {
		return nil, err
	}
	eq, err := law.Equilibrium(step)
	if err != nil {
		return nil, err
	}
	tau, err := ebm.TimeConstant(step, eq)
	if err != nil {
		return nil, err
	}
	gh, err := ebm.GreenhouseWarming(step)
	if err != nil {
		return nil, err
	}
	sens, err := ebm.SensitivityPerWatt(step)
	if err != nil {
		return nil, err
	}
	rows, err := ebm.StandardPerturbations(step)
	if err != nil {
		return nil, err
	}
	abs, em, imb, err := ebm.ForcingBudget(step)
	if err != nil {
		return nil, err
	}
	out := &SensitivityJSON{
		Scenario:           sc.Name,
		EquilibriumK:       eq,
		TauYears:           tau / ebm.SecondsPerYear,
		GreenhouseK:        gh,
		SensitivityPerWatt: sens,
	}
	out.ForcingWm2.Absorbed = abs
	out.ForcingWm2.Emitted = em
	out.ForcingWm2.Imbalance = imb
	for _, r := range rows {
		out.Perturbations = append(out.Perturbations, PerturbRow{
			Parameter: r.Parameter,
			Delta:     r.Delta,
			BeforeK:   r.BeforeK,
			AfterK:    r.AfterK,
			DeltaK:    r.DeltaK,
		})
	}
	if len(rows) > 0 {
		out.EquilibriumK = rows[0].AfterK
	}
	return out, nil
}

type SweepPoint struct {
	SolarWm2     float64 `json:"solar_w_m2"`
	EquilibriumK float64 `json:"equilibrium_k"`
	TauYears     float64 `json:"tau_years"`
}

type SweepJSON struct {
	Scenario string       `json:"scenario"`
	Points   []SweepPoint `json:"points"`
}

func SolarSweep(sc *Scenario, start, stop, step float64, law transient.RateLaw) (*SweepJSON, error) {
	_, base, err := sc.ApplyDefaults()
	if err != nil {
		return nil, err
	}
	if step <= 0 || stop < start {
		return nil, ebm.ErrNonFinite
	}
	out := &SweepJSON{Scenario: sc.Name}
	for s := start; s <= stop+step*0.5; s += step {
		q := base.WithSolar(s)
		if err := q.Validate(); err != nil {
			continue
		}
		eq, err := law.Equilibrium(q)
		if err != nil {
			continue
		}
		tau, err := ebm.TimeConstant(q, eq)
		if err != nil {
			continue
		}
		out.Points = append(out.Points, SweepPoint{
			SolarWm2:     s,
			EquilibriumK: eq,
			TauYears:     tau / ebm.SecondsPerYear,
		})
	}
	if len(out.Points) == 0 {
		return nil, ebm.ErrNoConvergence
	}
	return out, nil
}
