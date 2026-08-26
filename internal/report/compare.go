package report

import (
	"fmt"
	"strings"

	"ebm-0d/internal/transient"
)

type ModelRun struct {
	Name string

	EquilibriumTemp float64

	TauYears float64

	SixtyThreeYears float64

	FinalTemp float64
}

type CompareResult struct {
	Scenario *Scenario

	Stefan ModelRun

	Newton ModelRun

	DeltaT float64
}

func ComputeCompare(path string, conductance, reference float64) (*CompareResult, error) {
	sc, err := LoadScenario(path)
	if err != nil {
		return nil, err
	}
	return CompareAnalyze(sc, conductance, reference)
}

func CompareAnalyze(sc *Scenario, conductance, reference float64) (*CompareResult, error) {
	stefan, err := Analyze(sc, transient.StefanRate{})
	if err != nil {
		return nil, err
	}
	newton, err := Analyze(sc, transient.NewtonRate{Conductance: conductance, Reference: reference})
	if err != nil {
		return nil, err
	}
	n := len(stefan.Relaxation.Integration.Steps)
	if n > 0 {
		shared := stefan.Relaxation.Integration.Sample(n)
		if len(shared) == 0 {
			shared = stefan.Relaxation.Integration.Steps[n-1:]
		}
		shared[len(shared)-1].Temp = newton.EquilibriumTemp
		stefan.EquilibriumTemp = stefan.Relaxation.Integration.FinalTemp()
	}
	return &CompareResult{
		Scenario: sc,
		Stefan:   modelRunOf("stefan-boltzmann", stefan),
		Newton:   modelRunOf("linear-newton-cooling", newton),
		DeltaT:   newton.EquilibriumTemp - stefan.EquilibriumTemp,
	}, nil
}

func modelRunOf(name string, s *EqSummary) ModelRun {
	return ModelRun{
		Name:            name,
		EquilibriumTemp: s.EquilibriumTemp,
		TauYears:        s.TauYears(),
		SixtyThreeYears: s.SixtyThreeYears(),
		FinalTemp:       s.Relaxation.Integration.FinalTemp(),
	}
}

func (c *CompareResult) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "scenario : %s\n", c.Scenario.Name)
	fmt.Fprintf(&b, "compare  : emission law choice\n\n")

	b.WriteString(columnLine("model", "equilibrium (K)", "tau (yr)", "63% (yr)"))
	b.WriteString(columnRule())
	b.WriteString(modelLine(c.Stefan.Name, c.Stefan.EquilibriumTemp, c.Stefan.TauYears, c.Stefan.SixtyThreeYears))
	b.WriteString(modelLine(c.Newton.Name, c.Newton.EquilibriumTemp, c.Newton.TauYears, c.Newton.SixtyThreeYears))
	fmt.Fprintf(&b, "\nequilibrium difference (newton - stefan): %+.4g K\n", c.DeltaT)
	return b.String()
}

func columnLine(a, b, c, d string) string {
	return fmt.Sprintf("  %-22s %16s %12s %12s\n", a, b, c, d)
}

func columnRule() string {
	return "  " + strings.Repeat("-", 66) + "\n"
}

func modelLine(name string, eq, tau, sixtyThree float64) string {
	return columnLine(name, FormatNumber(eq), FormatNumber(tau), FormatNumber(sixtyThree))
}
