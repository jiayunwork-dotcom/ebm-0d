package report

import (
	"encoding/json"
	"fmt"
)

// knownKeys lists every JSON key the scenario decoder understands.
// rejectUnknownKeys compares the parsed map against this set, giving a
// precise error for misspelled field names.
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

// solarMultiplierKey is the JSON key for an optional shorthand: instead
// of writing the step solar constant explicitly, a scenario may scale
// the base value, e.g. "solar_multiplier": 1.01 for a one-percent
// brightening.
const solarMultiplierKey = "solar_multiplier"

// rejectUnknownKeys parses the raw document as a map and fails when it
// contains a key outside knownKeys.
func rejectUnknownKeys(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		// The struct decode already succeeded, so this second pass can
		// only fail on structurally impossible input; nothing to do.
		return nil
	}
	for key := range raw {
		if !knownKeys[key] {
			return flattenScErr(fmt.Errorf("unknown scenario field %q", key))
		}
	}
	return nil
}

// applyOptionalMultiplier implements the relative-step shorthand. When
// the document contains "solar_multiplier", the step solar constant is
// set to base * multiplier and the explicit "solar_step" key, if also
// present, is overridden.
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
