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

// LoadPi reads Pi settings from pi.json, falling back to legacy config.json.
func LoadPi() (PiSettings, error) {
	path, err := PiPath()
	if err != nil {
		return PiSettings{}, err
	}
	body, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		legacyPath, pathErr := ConfigPath()
		if pathErr != nil {
			return PiSettings{}, pathErr
		}
		body, err = os.ReadFile(legacyPath)
		if os.IsNotExist(err) {
			return PiSettings{}, nil
		}
		if err != nil {
			return PiSettings{}, fmt.Errorf("read config: %w", err)
		}
		var legacy struct {
			Pi PiSettings `json:"pi"`
		}
		if err := json.Unmarshal(body, &legacy); err != nil {
			return PiSettings{}, fmt.Errorf("parse config: %w", err)
		}
		return legacy.Pi, nil
	}
	if err != nil {
		return PiSettings{}, fmt.Errorf("read Pi settings: %w", err)
	}
	var settings PiSettings
	if err := json.Unmarshal(body, &settings); err != nil {
		return PiSettings{}, fmt.Errorf("parse Pi settings: %w", err)
	}
	return settings, nil
}
