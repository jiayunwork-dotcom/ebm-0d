package report

import (
	"fmt"
	"strconv"
	"strings"
)

func FormatTemperature(t float64) string {
	return fmt.Sprintf("%.4g K", t)
}

func FormatYears(years float64) string {
	return fmt.Sprintf("%.4g yr", years)
}

func FormatFlux(flux float64) string {
	return fmt.Sprintf("%.5g W/m^2", flux)
}

func FormatCapacity(c float64) string {
	return fmt.Sprintf("%.5g J/(m^2 K)", c)
}

func FormatNumber(v float64) string {
	return strconv.FormatFloat(v, 'g', 5, 64)
}

func PadRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}

func LabeledValue(label, value string, width int) string {
	return PadRight(label, width) + ": " + value
}
