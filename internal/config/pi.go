package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// PiSettings configures the full Pi reset workflow.
type PiSettings struct {
	Extensions []string `json:"extensions"`
	Skills     string   `json:"skills"`
}

// LoadPi reads optional Pi settings from the unified config. Older configs keep
// working and default to no extensions and no generated skill package.
func LoadPi() (PiSettings, error) {
	path, err := ConfigPath()
	if err != nil {
		return PiSettings{}, err
	}
	body, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return PiSettings{}, nil
	}
	if err != nil {
		return PiSettings{}, fmt.Errorf("read config: %w", err)
	}
	var root struct {
		Pi PiSettings `json:"pi"`
	}
	if err := json.Unmarshal(body, &root); err != nil {
		return PiSettings{}, fmt.Errorf("parse config: %w", err)
	}
	return root.Pi, nil
}
