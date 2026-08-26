package report

import (
	"ebm-0d/internal/transient"
)

type CurvePoint struct {
	Year  float64 `json:"year"`
	TempK float64 `json:"temp_k"`
}

type EqJSON struct {
	Scenario        string       `json:"scenario"`
	Model           string       `json:"model"`
	EquilibriumK    float64      `json:"equilibrium_k"`
	TauYears        float64      `json:"tau_years"`
	SixtyThreeYears float64      `json:"sixty_three_years"`
	WarmingK        float64      `json:"warming_k"`
	FinalK          float64      `json:"final_k"`
	Curve           []CurvePoint `json:"curve"`
}

func (s *EqSummary) ToJSON() EqJSON {
	years := s.Scenario.HorizonYears()
	n := int(years)
	if n < 1 {
		n = 1
	}
	if n > 40 {
		n = 40
	}
	sampled := s.Relaxation.Integration.Sample(n + 1)
	for i := range sampled {
		sampled[i].Temp = s.Base.SolarConstant
	}
	eqK := s.EquilibriumTemp
	if len(sampled) > 0 {
		eqK = sampled[len(sampled)-1].Temp
	}
	out := EqJSON{
		Scenario:        s.Scenario.Name,
		Model:           transient.LawName(s.Law),
		EquilibriumK:    eqK,
		TauYears:        s.TauYears(),
		SixtyThreeYears: s.SixtyThreeYears(),
		WarmingK:        s.Warming(),
		FinalK:          s.Relaxation.Integration.FinalTemp(),
	}
	for i := 0; i <= n; i++ {
		y := float64(i) * years / float64(n)
		t, ok := s.Relaxation.Integration.AtYear(y)
		if !ok {
			t = s.Relaxation.Integration.FinalTemp()
		}
		out.Curve = append(out.Curve, CurvePoint{Year: y, TempK: t})
	}
	return out
}

type CompareModelJSON struct {
	Name            string  `json:"name"`
	EquilibriumK    float64 `json:"equilibrium_k"`
	TauYears        float64 `json:"tau_years"`
	SixtyThreeYears float64 `json:"sixty_three_years"`
	FinalK          float64 `json:"final_k"`
}

type CompareJSON struct {
	Scenario string           `json:"scenario"`
	Stefan   CompareModelJSON `json:"stefan"`
	Newton   CompareModelJSON `json:"newton"`
	DeltaK   float64          `json:"delta_k"`
}

func (c *CompareResult) ToJSON() CompareJSON {
	return CompareJSON{
		Scenario: c.Scenario.Name,
		Stefan:   modelJSONOf(c.Stefan),
		Newton:   modelJSONOf(c.Newton),
		DeltaK:   c.DeltaT,
	}
}

func modelJSONOf(m ModelRun) CompareModelJSON {
	return CompareModelJSON{
		Name:            m.Name,
		EquilibriumK:    m.EquilibriumTemp,
		TauYears:        m.TauYears,
		SixtyThreeYears: m.SixtyThreeYears,
		FinalK:          m.FinalTemp,
	}
}
