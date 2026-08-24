// Command ebm-0d is a zero-dimensional planetary energy balance
// calculator. Given a scenario file with a solar constant, albedo,
// emissivity and heat capacity, it reports the equilibrium temperature,
// the linearised time constant and the relaxation curve after a step in
// the solar constant.
//
// The wiring in this file is intentionally thin: scenario loading,
// analysis and rendering all live in internal packages.
package main

import (
	"flag"
	"fmt"
	"os"

	"ebm-0d/internal/report"
	"ebm-0d/internal/transient"
)

const usageText = `ebm-0d: zero-dimensional planetary energy balance

usage:
  ebm-0d eq [flags] <scenario.json>       equilibrium and step response
  ebm-0d compare [flags] <scenario.json>  same scenario under both emission laws
  ebm-0d help                             show this help
  ebm-0d version                          print the version

subcommand eq flags:
  -model stefan|newton   emission model (default stefan)
  -k <value>             linear conductance for model=newton (W/m^2/K)
  -ref <value>           reference temperature for model=newton (K)

subcommand compare flags:
  -k <value>             linear conductance for the newtonian law
  -ref <value>           reference temperature for the newtonian law

examples:
  ebm-0d eq example/earth-now.json
  ebm-0d eq -model newton example/earth-now.json
  ebm-0d compare example/earth-now.json
`

func main() {
	os.Exit(run(os.Args[1:]))
}

// run dispatches the subcommand and returns the process exit code.
func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usageText)
		return 2
	}
	switch args[0] {
	case "eq":
		return runEq(args[1:])
	case "compare":
		return runCompare(args[1:])
	case "help", "-h", "--help":
		fmt.Print(usageText)
		return 0
	case "version", "-version", "--version":
		fmt.Println("ebm-0d 1.0.0")
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand %q\n\n%s", args[0], usageText)
		return 2
	}
}

// runEq executes the "eq" subcommand and returns the exit code.
func runEq(args []string) int {
	fs := flag.NewFlagSet("eq", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	model := fs.String("model", "stefan", "emission model: stefan or newton")
	conductance := fs.Float64("k", 3.3, "linear conductance for model=newton")
	reference := fs.Float64("ref", 250.0, "reference temperature for model=newton")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "usage: ebm-0d eq [flags] <scenario.json>")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "eq expects exactly one scenario file")
		return 2
	}
	law, err := resolveLaw(*model, *conductance, *reference)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}
	summary, err := report.ComputeEqLaw(fs.Arg(0), law)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	fmt.Print(summary.Render())
	return 0
}

// resolveLaw maps the -model flag to a rate law, rejecting unknown
// model names with a clear message.
func resolveLaw(model string, conductance, reference float64) (transient.RateLaw, error) {
	switch model {
	case "stefan", "":
		return transient.StefanRate{}, nil
	case "newton":
		if conductance <= 0 {
			return nil, fmt.Errorf("conductance must be positive for model=newton")
		}
		return transient.NewtonRate{Conductance: conductance, Reference: reference}, nil
	default:
		return nil, fmt.Errorf("unknown model %q (expected stefan or newton)", model)
	}
}

// runCompare executes the "compare" subcommand and returns the exit
// code. It runs the same scenario under both emission laws so the
// influence of the radiation parameterisation is visible in one glance.
func runCompare(args []string) int {
	fs := flag.NewFlagSet("compare", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	conductance := fs.Float64("k", 3.3, "linear conductance for the newtonian law")
	reference := fs.Float64("ref", 250.0, "reference temperature for the newtonian law")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "usage: ebm-0d compare [flags] <scenario.json>")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "compare expects exactly one scenario file")
		return 2
	}
	result, err := report.ComputeCompare(fs.Arg(0), *conductance, *reference)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	fmt.Print(result.Render())
	return 0
}
