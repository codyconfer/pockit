package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/codyconfer/pockit/data"
	"github.com/codyconfer/pockit/internal/cache"
	"github.com/codyconfer/pockit/internal/config"
	"github.com/spf13/cobra"
)

func editSkillDefinitions() error {
	return editPrivateJSON(config.SkillsPath, func() ([]byte, error) { return data.Skills, nil }, "skills")
}

func editPrivateJSON(pathFn func() (string, error), defaultFn func() ([]byte, error), label string) error {
	editor := strings.Fields(os.Getenv("EDITOR"))
	if len(editor) == 0 {
		return fmt.Errorf("EDITOR is not set; set it to your preferred text editor")
	}
	path, err := pathFn()
	if err != nil {
		return err
	}
	if _, err = os.Lstat(path); os.IsNotExist(err) {
		body, defaultErr := defaultFn()
		if defaultErr != nil {
			return defaultErr
		}
		if err = writePrivateDefault(path, body); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	c := exec.Command(editor[0], append(editor[1:], path)...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}

func newSourcesCommand() *cobra.Command {
	sources := &cobra.Command{Use: "sources", Short: "Manage the sources catalog", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		editor := strings.Fields(os.Getenv("EDITOR"))
		if len(editor) == 0 {
			return fmt.Errorf("EDITOR is not set; set it to your preferred text editor")
		}
		path, err := config.SourcesPath()
		if err != nil {
			return err
		}
		if _, err = os.Lstat(path); os.IsNotExist(err) {
			if err = writePrivateDefault(path, data.Catalog); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		c := exec.Command(editor[0], append(editor[1:], path)...)
		c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
		return c.Run()
	}}
	sources.AddCommand(newKindsCommand(), newSourceAction("validate", "Validate sources"), newSourceAction("plan", "Plan source collection"))
	return sources
}

func writePrivateDefault(path string, body []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if err := cache.CheckPath(dir); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	return cache.Atomic(root, filepath.Base(path), body, false)
}

func newSkillManagementCommand() *cobra.Command {
	skills := &cobra.Command{Use: "manage", Short: "Manage skill definitions"}
	skills.AddCommand(&cobra.Command{Use: "list", Short: "List skills", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		graph, err := readSkills()
		if err != nil {
			return err
		}
		names := make([]string, 0, len(graph))
		for n := range graph {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			fmt.Fprintln(cmd.OutOrStdout(), n)
		}
		return nil
	}})
	skills.AddCommand(&cobra.Command{Use: "get NAME", Short: "Show skill parents", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		g, e := readSkills()
		if e != nil {
			return e
		}
		p, ok := g[args[0]]
		if !ok {
			return fmt.Errorf("skill %q not found", args[0])
		}
		b, _ := json.MarshalIndent(map[string][]string{args[0]: p}, "", "  ")
		_, e = fmt.Fprintln(cmd.OutOrStdout(), string(b))
		return e
	}})
	var parents string
	add := &cobra.Command{Use: "add NAME", Short: "Add a skill", Args: cobra.ExactArgs(1), RunE: func(_ *cobra.Command, args []string) error {
		g, e := readSkills()
		if e != nil {
			return e
		}
		if _, ok := g[args[0]]; ok {
			return fmt.Errorf("skill %q already exists", args[0])
		}
		g[args[0]] = splitCSV(parents)
		return saveSkills(g)
	}}
	add.Flags().StringVar(&parents, "parents", "", "comma-separated parent skills")
	skills.AddCommand(add)
	var updatedParents string
	update := &cobra.Command{Use: "update NAME", Aliases: []string{"edit"}, Short: "Update a skill's parents", Args: cobra.ExactArgs(1), RunE: func(_ *cobra.Command, args []string) error {
		g, e := readSkills()
		if e != nil {
			return e
		}
		if _, ok := g[args[0]]; !ok {
			return fmt.Errorf("skill %q not found", args[0])
		}
		g[args[0]] = splitCSV(updatedParents)
		return saveSkills(g)
	}}
	update.Flags().StringVar(&updatedParents, "parents", "", "comma-separated parent skills")
	skills.AddCommand(update)
	skills.AddCommand(&cobra.Command{Use: "delete NAME", Aliases: []string{"remove"}, Short: "Delete a skill", Args: cobra.ExactArgs(1), RunE: func(_ *cobra.Command, args []string) error {
		g, e := readSkills()
		if e != nil {
			return e
		}
		if _, ok := g[args[0]]; !ok {
			return fmt.Errorf("skill %q not found", args[0])
		}
		delete(g, args[0])
		return saveSkills(g)
	}})
	return skills
}
func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return []string{}
	}
	out := []string{}
	for _, v := range strings.Split(s, ",") {
		v = strings.TrimSpace(v)
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}
func readSkills() (map[string][]string, error) {
	path, e := config.SkillsPath()
	if e != nil {
		return nil, e
	}
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		b = data.Skills
	} else if e != nil {
		return nil, e
	}
	var graph map[string][]string
	if e = json.Unmarshal(b, &graph); e != nil {
		return nil, e
	}
	if graph == nil {
		graph = map[string][]string{}
	}
	return graph, nil
}
func saveSkills(g map[string][]string) error {
	path, e := config.SkillsPath()
	if e != nil {
		return e
	}
	dir := filepath.Dir(path)
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	if e = cache.CheckPath(dir); e != nil {
		return e
	}
	body, e := os.ReadFile(path)
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	body, e = json.MarshalIndent(g, "", "  ")
	if e != nil {
		return e
	}
	r, e := os.OpenRoot(dir)
	if e != nil {
		return e
	}
	defer r.Close()
	return cache.Atomic(r, filepath.Base(path), append(body, '\n'), true)
}
