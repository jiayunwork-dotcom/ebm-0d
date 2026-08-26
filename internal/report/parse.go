package report

import (
	"encoding/json"
	"fmt"
)

var knownKeys = map[string]bool{
	"name":                true,
	"solar_base":          true,
	"solar_step":          true,
	"solar_multiplier":    true,
	"albedo":              true,
	"emissivity":          true,
	"heat_capacity":       true,
	"initial_temperature": true,
	"years":               true,
}

const solarMultiplierKey = "solar_multiplier"

func rejectUnknownKeys(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil
	}
	for key := range raw {
		if !knownKeys[key] {
			return fmt.Errorf("unknown scenario field %q", key)
		}
	}
	return nil
}

func applyOptionalMultiplier(sc *Scenario, data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil
	}
	msg, ok := raw[solarMultiplierKey]
	if !ok {
		return nil
	}
	var m float64
	if err := json.Unmarshal(msg, &m); err != nil {
		return fmt.Errorf("field %q is not a number", solarMultiplierKey)
	}
	if m <= 0 {
		return fmt.Errorf("field %q must be positive", solarMultiplierKey)
	}
	v := sc.BaseSolar() * m
	sc.SolarStep = &v
	return nil
}
