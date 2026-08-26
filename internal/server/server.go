package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"ebm-0d/internal/report"
	"ebm-0d/internal/transient"
)

type Config struct {
	Addr string
}

func ListenAndServe(cfg Config) error {
	return http.ListenAndServe(cfg.Addr, New())
}

func New() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/api/eq", handleEq)
	mux.HandleFunc("/api/compare", handleCompare)
	mux.HandleFunc("/api/sensitivity", handleSensitivity)
	mux.HandleFunc("/api/sweep", handleSweep)
	return mux
}

func FormatAddr(addr string) string {
	port := ParsePort(addr)
	if port == 0 {
		return addr
	}
	return fmt.Sprintf("http://0.0.0.0:%d", port)
}

func ParsePort(addr string) int {
	parts := strings.Split(addr, ":")
	if len(parts) < 2 {
		return 0
	}
	p, _ := strconv.Atoi(parts[len(parts)-1])
	return p
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func writeErr(w http.ResponseWriter, code int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

type eqRequest struct {
	Scenario    report.Scenario `json:"scenario"`
	Model       string          `json:"model"`
	Conductance float64         `json:"conductance"`
	Reference   float64         `json:"reference"`
}

func handleEq(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	var req eqRequest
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
	sc := req.Scenario
	summary, err := report.Analyze(&sc, law)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(summary.ToJSON())
}

type compareRequest struct {
	Scenario    report.Scenario `json:"scenario"`
	Conductance float64         `json:"conductance"`
	Reference   float64         `json:"reference"`
}

func handleCompare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	var req compareRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	k := req.Conductance
	if k <= 0 {
		k = 3.3
	}
	ref := req.Reference
	if ref <= 0 {
		ref = 250.0
	}
	result, err := report.CompareAnalyze(&req.Scenario, k, ref)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result.ToJSON())
}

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
