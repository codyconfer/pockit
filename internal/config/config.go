package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/codyconfer/pockit/data"
	"github.com/codyconfer/pockit/internal/cache"
)

var ErrRefused = errors.New("config output safety refusal")

func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(base) {
		return "", fmt.Errorf("user config directory must be absolute")
	}
	return filepath.Join(base, "pockit"), nil
}

func InputPath(explicit, name string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	return path, nil
}

func writeFiles(dir string, names []string, contents [][]byte, overwrite bool) ([]string, error) {
	if err := cache.CheckPath(dir); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRefused, err)
	}
	paths := make([]string, len(names))
	for i, name := range names {
		paths[i] = filepath.Join(dir, name)
		info, err := os.Lstat(paths[i])
		if err == nil && (!overwrite || !info.Mode().IsRegular()) {
			return nil, fmt.Errorf("%w: %s already exists or is not a regular file; use --overwrite for regular files", ErrRefused, paths[i])
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	if err := cache.CheckPath(dir); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRefused, err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	for i, name := range names {
		if err := cache.Atomic(root, name, contents[i], overwrite); err != nil {
			return nil, err
		}
	}
	return paths, nil
}

func ConfigPath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

func SourcesPath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sources.json"), nil
}

func SkillsPath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "skills.json"), nil
}

func PiPath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "pi.json"), nil
}

func LoadSources() ([]byte, error) {
	path, err := SourcesPath()
	if err != nil {
		return nil, err
	}
	body, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return data.Catalog, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read sources: %w", err)
	}
	return body, nil
}

func Load() (catalog, skills []byte, err error) {
	body, err := LoadSources()
	if err != nil {
		return nil, nil, err
	}
	path, err := SkillsPath()
	if err != nil {
		return nil, nil, err
	}
	skills, err = os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		configPath, pathErr := ConfigPath()
		if pathErr != nil {
			return nil, nil, pathErr
		}
		legacy, readErr := os.ReadFile(configPath)
		if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
			return nil, nil, fmt.Errorf("read config: %w", readErr)
		}
		var root struct {
			Skills json.RawMessage `json:"skills"`
			Roles  json.RawMessage `json:"roles"`
		}
		if len(legacy) > 0 {
			if readErr = json.Unmarshal(legacy, &root); readErr != nil {
				return nil, nil, fmt.Errorf("parse config: %w", readErr)
			}
		}
		skills = root.Skills
		if len(skills) == 0 {
			skills = root.Roles
		}
		if len(skills) == 0 {
			skills = data.Skills
		}
	} else if err != nil {
		return nil, nil, fmt.Errorf("read skills: %w", err)
	}
	return body, skills, nil
}

func Defaults() ([]byte, error) {
	return []byte("{}\n"), nil
}

func PiDefaults() ([]byte, error) {
	return json.MarshalIndent(PiSettings{Extensions: []string{"npm:billion-context-pi"}}, "", "  ")
}

func Install(overwrite bool) ([]string, error) {
	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	body, err := Defaults()
	if err != nil {
		return nil, err
	}
	pi, err := PiDefaults()
	if err != nil {
		return nil, err
	}
	return writeFiles(dir, []string{"config.json", "skills.json", "pi.json"}, [][]byte{body, data.Skills, pi}, overwrite)
}

func ExportSchema(path string, overwrite bool) error {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	_, err = writeFiles(filepath.Dir(absolute), []string{filepath.Base(absolute)}, [][]byte{data.Schema}, overwrite)
	return err
}
