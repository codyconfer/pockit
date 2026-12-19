package pi

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const PiPackage = "@earendil-works/pi-coding-agent@latest"

// Plan captures the Pi home snapshot and the packages to restore after reset.
type Plan struct {
	Version    int      `json:"version"`
	PiHome     string   `json:"pi_home"`
	Snapshot   string   `json:"snapshot_sha256"`
	PiPackage  string   `json:"pi_package"`
	Extensions []string `json:"extensions"`
	Skills     string   `json:"skills,omitempty"`
}

func NewPlan(home string, extensions []string, skills string) (Plan, error) {
	if home == "" {
		var err error
		home, err = os.UserHomeDir()
		if err != nil {
			return Plan{}, err
		}
	}
	home, err := filepath.Abs(home)
	if err != nil {
		return Plan{}, err
	}
	piHome := filepath.Join(home, ".pi")
	digest, err := Snapshot(piHome)
	if err != nil {
		return Plan{}, err
	}
	return Plan{Version: 1, PiHome: piHome, Snapshot: digest, PiPackage: PiPackage, Extensions: append([]string(nil), extensions...), Skills: skills}, nil
}

// Snapshot hashes sorted relative paths, types, permissions, symlink targets,
// and regular file bytes. It never follows symlinks and fails closed on special files.
func Snapshot(root string) (string, error) {
	info, err := os.Lstat(root)
	if errors.Is(err, os.ErrNotExist) {
		sum := sha256.Sum256([]byte("missing\x00"))
		return hex.EncodeToString(sum[:]), nil
	}
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return "", fmt.Errorf("Pi home must be a real directory, not a symlink or file: %s", root)
	}
	var entries []string
	err = filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == "." {
			rel = ""
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		kind := "file"
		extra := ""
		switch {
		case info.IsDir():
			kind = "dir"
		case info.Mode().IsRegular():
			body, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			content := sha256.Sum256(body)
			extra = hex.EncodeToString(content[:])
		case info.Mode()&os.ModeSymlink != 0:
			kind = "symlink"
			extra, err = os.Readlink(path)
			if err != nil {
				return err
			}
		default:
			return fmt.Errorf("unsupported Pi home entry type: %s", path)
		}
		entries = append(entries, fmt.Sprintf("%s\x00%s\x00%04o\x00%s", filepath.ToSlash(rel), kind, info.Mode().Perm(), extra))
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(entries)
	body, err := json.Marshal(entries)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:]), nil
}

func Save(path string, plan Plan) error {
	body, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, body, 0600)
}

func Load(path string) (Plan, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return Plan{}, err
	}
	var plan Plan
	if err := json.Unmarshal(body, &plan); err != nil {
		return Plan{}, err
	}
	if plan.Version != 1 || plan.Snapshot == "" || plan.PiPackage != PiPackage {
		return Plan{}, fmt.Errorf("invalid or unsupported Pi reset plan")
	}
	for _, extension := range plan.Extensions {
		if strings.TrimSpace(extension) == "" || strings.HasPrefix(extension, "-") {
			return Plan{}, fmt.Errorf("invalid Pi extension package spec")
		}
	}
	if strings.HasPrefix(plan.Skills, "-") {
		return Plan{}, fmt.Errorf("invalid Pi skills package path")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return Plan{}, err
	}
	want, err := filepath.Abs(filepath.Join(home, ".pi"))
	if err != nil {
		return Plan{}, err
	}
	got, err := filepath.Abs(plan.PiHome)
	if err != nil || got != want {
		return Plan{}, fmt.Errorf("plan target must be the current user's ~/.pi directory")
	}
	return plan, nil
}

// ConfirmChanged reads a confirmation line only when the snapshot changed.
func ConfirmChanged(in io.Reader, out io.Writer, expected, actual string) (bool, error) {
	if expected == actual {
		return true, nil
	}
	if _, err := fmt.Fprintf(out, "Pi home changed since this plan (planned %s, current %s). Type RESET to delete it: ", expected, actual); err != nil {
		return false, err
	}
	var answer string
	if _, err := fmt.Fscanln(in, &answer); err != nil {
		return false, err
	}
	return answer == "RESET", nil
}
