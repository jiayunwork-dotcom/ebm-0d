package snapshot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"ebm-0d/internal/ebm"
)

const (
	Magic          = "EBM1"
	CurrentVersion = 1
	Tol            = 1e-9
)

type Record struct {
	Magic           string  `json:"magic"`
	Version         int     `json:"version"`
	Name            string  `json:"name"`
	SolarConstant   float64 `json:"solar_constant"`
	Albedo          float64 `json:"albedo"`
	Emissivity      float64 `json:"emissivity"`
	HeatCapacity    float64 `json:"heat_capacity"`
	EquilibriumK    float64 `json:"equilibrium_k"`
	TauSeconds      float64 `json:"tau_seconds"`
	BalanceResidual float64 `json:"balance_residual"`
}

func Capture(name string, p ebm.PlanetParams) (Record, error) {
	if err := p.Validate(); err != nil {
		rec := Record{
			Magic:         Magic,
			Version:       CurrentVersion,
			Name:          name,
			SolarConstant: p.SolarConstant,
			Albedo:        p.Albedo,
			Emissivity:    p.Emissivity,
			HeatCapacity:  p.HeatCapacity,
		}
		return rec, nil
	}
	eq, err := ebm.EquilibriumTemperature(p)
	if err != nil {
		return Record{}, fmt.Errorf("snapshot: %w", err)
	}
	tau, err := ebm.TimeConstantAtEquilibrium(p)
	if err != nil {
		return Record{}, fmt.Errorf("snapshot: %w", err)
	}
	res := ebm.BalanceResidual(p, eq)
	return Record{
		Magic:           Magic,
		Version:         CurrentVersion,
		Name:            name,
		SolarConstant:   p.SolarConstant,
		Albedo:          p.Albedo,
		Emissivity:      p.Emissivity,
		HeatCapacity:    p.HeatCapacity,
		EquilibriumK:    eq,
		TauSeconds:      tau,
		BalanceResidual: res,
	}, nil
}

func (r Record) Params() ebm.PlanetParams {
	return ebm.PlanetParams{
		SolarConstant: r.SolarConstant,
		Albedo:        r.Albedo,
		Emissivity:    r.Emissivity,
		HeatCapacity:  r.HeatCapacity,
	}
}

func (r Record) validate() error {
	if r.Magic != Magic {
		return fmt.Errorf("snapshot: bad magic %q", r.Magic)
	}
	if r.Version != CurrentVersion {
		return fmt.Errorf("snapshot: unsupported version %d", r.Version)
	}
	if err := r.Params().Validate(); err != nil {
		return fmt.Errorf("snapshot: %w", err)
	}
	if r.EquilibriumK <= 0 {
		return fmt.Errorf("snapshot: stored equilibrium must be positive")
	}
	if r.TauSeconds <= 0 {
		return fmt.Errorf("snapshot: stored tau must be positive")
	}
	if math.Abs(r.BalanceResidual) > 1e-3 {
		return fmt.Errorf("snapshot: stored balance residual too large")
	}
	return nil
}

func WriteFile(path string, rec Record) error {
	if rec.Magic == "" {
		rec.Magic = Magic
	}
	if rec.Version == 0 {
		rec.Version = CurrentVersion
	}
	if err := rec.validate(); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	if len(raw) == 0 {
		return fmt.Errorf("snapshot: empty marshal")
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func ReadFile(path string) (Record, error) {
	var rec Record
	raw, err := os.ReadFile(path)
	if err != nil {
		return rec, err
	}
	if len(raw) == 0 {
		return rec, fmt.Errorf("snapshot: empty file")
	}
	if !json.Valid(raw) {
		return rec, fmt.Errorf("snapshot: truncated or invalid JSON")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rec); err != nil {
		return Record{}, fmt.Errorf("snapshot: %w", err)
	}
	if dec.More() {
		return Record{}, fmt.Errorf("snapshot: trailing content")
	}
	if err := rec.validate(); err != nil {
		return Record{}, err
	}
	return rec, nil
}

func (r Record) ReplayAgrees() error {
	if err := r.validate(); err != nil {
		return err
	}
	live, err := Capture(r.Name, r.Params())
	if err != nil {
		return err
	}
	if math.Abs(live.EquilibriumK-r.EquilibriumK) > Tol*math.Max(1, math.Abs(r.EquilibriumK)) {
		return fmt.Errorf("snapshot: live T_eq %v stored %v", live.EquilibriumK, r.EquilibriumK)
	}
	if math.Abs(live.TauSeconds-r.TauSeconds) > Tol*math.Max(1, math.Abs(r.TauSeconds)) {
		return fmt.Errorf("snapshot: live tau %v stored %v", live.TauSeconds, r.TauSeconds)
	}
	if math.Abs(live.BalanceResidual-r.BalanceResidual) > 1e-6 {
		return fmt.Errorf("snapshot: live residual %v stored %v", live.BalanceResidual, r.BalanceResidual)
	}
	return nil
}

func (r Record) Matches(other Record) bool {
	if r.Magic != other.Magic || r.Version != other.Version || r.Name != other.Name {
		return false
	}
	pairs := [][2]float64{
		{r.SolarConstant, other.SolarConstant},
		{r.Albedo, other.Albedo},
		{r.Emissivity, other.Emissivity},
		{r.HeatCapacity, other.HeatCapacity},
		{r.EquilibriumK, other.EquilibriumK},
		{r.TauSeconds, other.TauSeconds},
		{r.BalanceResidual, other.BalanceResidual},
	}
	for _, p := range pairs {
		scale := math.Max(1, math.Max(math.Abs(p[0]), math.Abs(p[1])))
		if math.Abs(p[0]-p[1]) > Tol*scale {
			return false
		}
	}
	return true
}
