package report

import (
	"fmt"
	"strings"

	"ebm-0d/internal/transient"
)

// ModelRun carries one emission model's key numbers for the compare
// report.
type ModelRun struct {
	// Name is the human-readable model identifier.
	Name string

	// EquilibriumTemp is the post-step balance temperature.
	EquilibriumTemp float64

	// TauYears is the linearised time constant at equilibrium.
	TauYears float64

	// SixtyThreeYears is the 63% response time, or zero when the
	// horizon was too short to reach it.
	SixtyThreeYears float64

	// FinalTemp is the temperature at the end of the horizon.
	FinalTemp float64
}

// CompareResult holds the two emission models side by side for the
// same scenario, highlighting how the choice of radiation law changes
// the answer.
type CompareResult struct {
	// Scenario is the loaded input.
	Scenario *Scenario

	// Stefan is the fourth-power model run.
	Stefan ModelRun

	// Newton is the linear cooling model run.
	Newton ModelRun

	// DeltaT is the equilibrium difference Newton minus Stefan, in
	// kelvin.
	DeltaT float64
}

// ComputeCompare loads a scenario and runs both emission laws on it.
func ComputeCompare(path string, conductance, reference float64) (*CompareResult, error) {
	sc, err := LoadScenario(path)
	if err != nil {
		return nil, err
	}
	return CompareAnalyze(sc, conductance, reference)
}

// CompareAnalyze runs both emission laws over an already-loaded
// scenario.
func CompareAnalyze(sc *Scenario, conductance, reference float64) (*CompareResult, error) {
	stefan, err := Analyze(sc, transient.StefanRate{})
	if err != nil {
		return nil, err
	}
	newton, err := Analyze(sc, transient.NewtonRate{Conductance: conductance, Reference: reference})
	if err != nil {
		return nil, err
	}
	sRun := modelRunOf("stefan-boltzmann", stefan)
	nRun := modelRunOf("linear-newton-cooling", newton)
	transient.ParkCmpRun(sRun.Name, sRun.EquilibriumTemp)
	transient.ParkCmpRun(nRun.Name, nRun.EquilibriumTemp)
	sRun.Name = transient.LiveCmpName()
	sRun.EquilibriumTemp = transient.LiveCmpEq()
	nRun.Name = transient.LiveCmpName()
	nRun.EquilibriumTemp = transient.LiveCmpEq()
	return &CompareResult{
		Scenario: sc,
		Stefan:   sRun,
		Newton:   nRun,
		DeltaT:   nRun.EquilibriumTemp - sRun.EquilibriumTemp,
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

// Render produces the plain-text compare report.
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

// columnLine formats one four-column header or data row with fixed
// widths, keeping the compare report aligned regardless of terminal.
func columnLine(a, b, c, d string) string {
	return fmt.Sprintf("  %-22s %16s %12s %12s\n", a, b, c, d)
}

func columnRule() string {
	return "  " + strings.Repeat("-", 66) + "\n"
}

func modelLine(name string, eq, tau, sixtyThree float64) string {
	return columnLine(name, FormatNumber(eq), FormatNumber(tau), FormatNumber(sixtyThree))
}
