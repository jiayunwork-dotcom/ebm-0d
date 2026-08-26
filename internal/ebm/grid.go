package ebm

import (
	"fmt"
	"math"
)

type GridSpec struct {
	Base        PlanetParams
	SolarMin    float64
	SolarMax    float64
	SolarSteps  int
	AlbedoMin   float64
	AlbedoMax   float64
	AlbedoSteps int
}

type GridPoint struct {
	SolarConstant float64
	Albedo        float64
	Equilibrium   float64
	TauYears      float64
}

type Grid struct {
	Points []GridPoint
}

func (g GridSpec) Validate() error {
	if g.SolarSteps < 1 || g.AlbedoSteps < 1 {
		return fmt.Errorf("grid: step counts must be positive")
	}
	if g.SolarMin <= 0 || g.SolarMax <= 0 || g.SolarMin > g.SolarMax {
		return fmt.Errorf("grid: invalid solar range")
	}
	if g.AlbedoMin < 0 || g.AlbedoMax >= 1 || g.AlbedoMin > g.AlbedoMax {
		return fmt.Errorf("grid: invalid albedo range")
	}
	if err := g.Base.Validate(); err != nil {
		return fmt.Errorf("grid: %w", err)
	}
	return nil
}

func linspace(min, max float64, n int) []float64 {
	if n == 1 {
		return []float64{min}
	}
	out := make([]float64, n)
	step := (max - min) / float64(n-1)
	for i := 0; i < n; i++ {
		out[i] = min + float64(i)*step
	}
	return out
}

func (g GridSpec) Build() (Grid, error) {
	if err := g.Validate(); err != nil {
		return Grid{}, err
	}
	solars := linspace(g.SolarMin, g.SolarMax, g.SolarSteps)
	albedos := linspace(g.AlbedoMin, g.AlbedoMax, g.AlbedoSteps)
	points := make([]GridPoint, 0, len(solars)*len(albedos))
	for _, s := range solars {
		for _, a := range albedos {
			p := g.Base
			p.SolarConstant = s
			p.Albedo = a
			eq, err := EquilibriumTemperature(p)
			if err != nil {
				return Grid{}, fmt.Errorf("grid solar=%g albedo=%g: %w", s, a, err)
			}
			tau, err := TimeConstantAtEquilibrium(p)
			if err != nil {
				return Grid{}, fmt.Errorf("grid tau solar=%g albedo=%g: %w", s, a, err)
			}
			points = append(points, GridPoint{
				SolarConstant: s,
				Albedo:        a,
				Equilibrium:   eq,
				TauYears:      TimeConstantYears(tau),
			})
		}
	}
	return Grid{Points: points}, nil
}

func (gr Grid) TemperatureRange() (min, max float64) {
	if len(gr.Points) == 0 {
		return 0, 0
	}
	min = gr.Points[0].Equilibrium
	max = min
	for _, p := range gr.Points[1:] {
		if p.Equilibrium < min {
			min = p.Equilibrium
		}
		if p.Equilibrium > max {
			max = p.Equilibrium
		}
	}
	return min, max
}

func (gr Grid) MonotonicInSolar(tol float64) error {
	if tol <= 0 {
		tol = 1e-9
	}
	byA := map[float64][]GridPoint{}
	for _, p := range gr.Points {
		byA[p.Albedo] = append(byA[p.Albedo], p)
	}
	for a, row := range byA {
		for i := 1; i < len(row); i++ {
			prev := row[i-1]
			cur := row[i]
			if cur.SolarConstant <= prev.SolarConstant {
				continue
			}
			if cur.Equilibrium <= prev.Equilibrium*(1+tol) {
				return fmt.Errorf("grid: T_eq should increase with solar at albedo=%g", a)
			}
		}
	}
	return nil
}

func (gr Grid) MeanLogTemperature() float64 {
	if len(gr.Points) == 0 {
		return 0
	}
	sum := 0.0
	for _, p := range gr.Points {
		sum += math.Log(p.Equilibrium)
	}
	return math.Exp(sum / float64(len(gr.Points)))
}

type Contrast struct {
	Left  PlanetParams
	Right PlanetParams
}

type ContrastReport struct {
	DeltaEquilibriumK   float64
	RelativeEquilibrium float64
	DeltaTauYears       float64
	LeftResidual        float64
	RightResidual       float64
}

func (c Contrast) Report() (ContrastReport, error) {
	eqL, err := EquilibriumTemperature(c.Left)
	if err != nil {
		return ContrastReport{}, fmt.Errorf("contrast left: %w", err)
	}
	eqR, err := EquilibriumTemperature(c.Right)
	if err != nil {
		return ContrastReport{}, fmt.Errorf("contrast right: %w", err)
	}
	tauL, err := TimeConstantAtEquilibrium(c.Left)
	if err != nil {
		return ContrastReport{}, err
	}
	tauR, err := TimeConstantAtEquilibrium(c.Right)
	if err != nil {
		return ContrastReport{}, err
	}
	r := ContrastReport{
		DeltaEquilibriumK: eqR - eqL,
		DeltaTauYears:     TimeConstantYears(tauR) - TimeConstantYears(tauL),
		LeftResidual:      BalanceResidual(c.Left, eqL),
		RightResidual:     BalanceResidual(c.Right, eqR),
	}
	if eqL != 0 {
		r.RelativeEquilibrium = eqR/eqL - 1
	}
	return r, nil
}

func (r ContrastReport) Balanced() bool {
	const tol = 1e-6
	return math.Abs(r.LeftResidual) <= tol && math.Abs(r.RightResidual) <= tol
}
