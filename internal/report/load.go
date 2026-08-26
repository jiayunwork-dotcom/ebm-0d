package report

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const defaultYears = 20.0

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
	return sc, nil
}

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
