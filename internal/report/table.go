package report

import "strings"

func Table(header [2]string, rows [][2]string, indent string) string {
	var b strings.Builder
	w0, w1 := len(header[0]), len(header[1])
	for _, r := range rows {
		if len(r[0]) > w0 {
			w0 = len(r[0])
		}
		if len(r[1]) > w1 {
			w1 = len(r[1])
		}
	}
	line := func(a, b string) string {
		return indent + PadRight(a, w0) + "  " + b + "\n"
	}
	b.WriteString(line(header[0], header[1]))
	b.WriteString(indent + strings.Repeat("-", w0+w1+2) + "\n")
	for _, r := range rows {
		b.WriteString(line(r[0], r[1]))
	}
	return b.String()
}

func KeyValueLines(pairs [][2]string, indent string, width int) string {
	var b strings.Builder
	for _, p := range pairs {
		b.WriteString(indent + LabeledValue(p[0], p[1], width) + "\n")
	}
	return b.String()
}
