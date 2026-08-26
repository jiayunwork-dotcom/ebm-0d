package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	mux := New()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("code=%d", rr.Code)
	}
	var body map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ok" {
		t.Fatalf("%v", body)
	}
}

func TestEqEndpoint(t *testing.T) {
	mux := New()
	payload := `{"scenario":{"name":"earth","solar_base":1361,"solar_step":1375,"albedo":0.3,"emissivity":0.61,"heat_capacity":1.05e8,"years":20},"model":"stefan"}`
	req := httptest.NewRequest(http.MethodPost, "/api/eq", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var out map[string]any
	if err := json.NewDecoder(rr.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	eq, ok := out["equilibrium_k"].(float64)
	if !ok || eq < 250 || eq > 290 {
		t.Fatalf("equilibrium_k=%v", out["equilibrium_k"])
	}
}

func TestEqBadMethod(t *testing.T) {
	mux := New()
	req := httptest.NewRequest(http.MethodGet, "/api/eq", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("code=%d", rr.Code)
	}
}

func TestCompareEndpoint(t *testing.T) {
	mux := New()
	payload := `{"scenario":{"name":"earth","solar_base":1361,"albedo":0.3,"emissivity":0.61,"heat_capacity":1.05e8,"years":20},"conductance":3.3,"reference":250}`
	req := httptest.NewRequest(http.MethodPost, "/api/compare", strings.NewReader(payload))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}
