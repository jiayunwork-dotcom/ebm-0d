package report

import (
	"fmt"
	"strings"

	"ebm-0d/internal/transient"
)

// Render produces the full plain-text report of an "eq" run. It is the
// only output path used by the CLI, so tests can assert on the exact
// text a user sees.
func (s *EqSummary) Render() string {
	var b strings.Builder
	s.renderHeader(&b)
	s.renderParameters(&b)
	s.renderResults(&b)
	s.renderRelaxation(&b)
	return b.String()
}

func (s *EqSummary) renderHeader(b *strings.Builder) {
	fmt.Fprintf(b, "scenario : %s\n", s.Scenario.Name)
	fmt.Fprintf(b, "model    : %s\n", transient.LawName(s.Law))
	b.WriteString("\n")
}

func (s *EqSummary) renderParameters(b *strings.Builder) {
	b.WriteString("parameters\n")
	w := 26
	write := func(label, value string) {
		fmt.Fprintf(b, "  %s\n", LabeledValue(label, value, w))
	}
	write("solar constant (base)", FormatFlux(s.Base.SolarConstant))
	write("solar constant (step)", FormatFlux(s.Step.SolarConstant))
	write("albedo", FormatNumber(s.Step.Albedo))
	write("emissivity", FormatNumber(s.Step.Emissivity))
	write("heat capacity", FormatCapacity(s.Step.HeatCapacity))
	if s.Scenario.InitialTemperature != nil {
		write("initial temperature", FormatTemperature(s.InitialTemp))
	} else {
		write("initial temperature", FormatTemperature(s.InitialTemp)+" (base balance)")
	}
	b.WriteString("\n")
}

func (s *EqSummary) renderResults(b *strings.Builder) {
	b.WriteString("step response\n")
	w := 28
	write := func(label, value string) {
		fmt.Fprintf(b, "  %s\n", LabeledValue(label, value, w))
	}
	write("equilibrium temperature", FormatTemperature(s.EquilibriumTemp))
	write("time constant tau", FormatYears(s.TauYears()))
	if s.SixtyThreeYears() > 0 {
		write("63% response time", FormatYears(s.SixtyThreeYears()))
	} else {
		write("63% response time", "not reached within horizon")
	}
	write("total warming", fmt.Sprintf("%+.4g K", s.Warming()))
	b.WriteString("\n")
}

func (s *EqSummary) renderRelaxation(b *strings.Builder) {
	b.WriteString("relaxation (year, temperature)\n")
	rows := [][2]string{}
	years := s.Scenario.HorizonYears()
	// Sample at integer years and always include the final point.
	n := int(years)
	if n < 1 {
		n = 1
	}
	if n > 40 {
		n = 40
	}
	for i := 0; i <= n; i++ {
		y := float64(i) * years / float64(n)
		t, ok := s.Relaxation.Integration.AtYear(y)
		if !ok {
			t = s.Relaxation.Integration.FinalTemp()
		}
		rows = append(rows, [2]string{FormatNumber(y), FormatNumber(t)})
	}
	b.WriteString(Table([2]string{"year", "temp (K)"}, rows, "  "))
}
