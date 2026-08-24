package report

import (
	"fmt"
	"strconv"
	"strings"
)

// FormatTemperature renders a temperature with three significant
// figures plus a kelvin unit.
func FormatTemperature(t float64) string {
	return fmt.Sprintf("%.4g K", t)
}

// FormatYears renders a duration in years with enough digits to keep a
// one-percent precision on typical relaxation times.
func FormatYears(years float64) string {
	return fmt.Sprintf("%.4g yr", years)
}

// FormatFlux renders an energy flux in W m^-2.
func FormatFlux(flux float64) string {
	return fmt.Sprintf("%.5g W/m^2", flux)
}

// FormatCapacity renders a heat capacity in J m^-2 K^-1.
func FormatCapacity(c float64) string {
	return fmt.Sprintf("%.5g J/(m^2 K)", c)
}

// FormatNumber renders a bare number, trimming trailing zeros without
// losing precision for values that are already integers.
func FormatNumber(v float64) string {
	return strconv.FormatFloat(v, 'g', 5, 64)
}

// PadRight returns s padded with spaces to at least width runes.
func PadRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}

// LabeledValue formats a "label : value" line for the report, aligning
// every label to the same column.
func LabeledValue(label, value string, width int) string {
	return PadRight(label, width) + ": " + value
}
