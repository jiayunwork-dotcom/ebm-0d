package server

import (
	"encoding/json"
	"fmt"
	"net/http"

	"ebm-0d/internal/report"
)

type sensitivityRequest struct {
	Scenario    report.Scenario `json:"scenario"`
	Model       string          `json:"model"`
	Conductance float64         `json:"conductance"`
	Reference   float64         `json:"reference"`
}

func handleSensitivity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	var req sensitivityRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	law, err := resolveLaw(req.Model, req.Conductance, req.Reference)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	result, err := report.SensitivityAnalyze(&req.Scenario, law)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

type sweepRequest struct {
	Scenario report.Scenario `json:"scenario"`
	Start    float64         `json:"start"`
	Stop     float64         `json:"stop"`
	Step     float64         `json:"step"`
	Model    string          `json:"model"`
}

func handleSweep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	var req sweepRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	law, err := resolveLaw(req.Model, 0, 0)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if req.Start <= 0 {
		req.Start = 1200
	}
	if req.Stop <= req.Start {
		req.Stop = req.Start * 1.2
	}
	if req.Step <= 0 {
		req.Step = 50
	}
	result, err := report.SolarSweep(&req.Scenario, req.Start, req.Stop, req.Step, law)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}
