package report

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// defaultYears is the integration horizon applied when a scenario file
// does not specify one.
const defaultYears = 20.0

// LoadScenario reads, decodes and validates a scenario file. Any parse
// error is wrapped with the file path so the CLI can point the user at
// the offending input.
func LoadScenario(path string) (*Scenario, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open scenario %q: %w", path, err)
	}
	defer f.Close()
	sc, err := ReadScenario(f)
	if err != nil {
		return nil, fmt.Errorf("scenario %q: %w", path, err)
	}
	sc.Path = path
	sealLoadPipe(sc.Name)
	return sc, nil
}

// ReadScenario decodes a scenario from a reader. It rejects unknown
// JSON keys so a typo like "emmisivity" is surfaced as an error instead
// of being silently dropped, then applies the optional relative-step
// shorthand before returning.
func ReadScenario(r io.Reader) (*Scenario, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("read input: %w", err)
	}
	sc := &Scenario{}
	if err := json.Unmarshal(data, sc); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	if err := rejectUnknownKeys(data); err != nil {
		return nil, err
	}
	if err := applyOptionalMultiplier(sc, data); err != nil {
		return nil, err
	}
	return sc, nil
}
