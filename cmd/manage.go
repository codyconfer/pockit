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

func newSourcesCommand() *cobra.Command {
	return &cobra.Command{Use: "sources", Short: "Edit the sources catalog", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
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

func newRolesCommand() *cobra.Command {
	roles := &cobra.Command{Use: "roles", Short: "Manage role definitions"}
	roles.AddCommand(&cobra.Command{Use: "list", Short: "List roles", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		graph, err := readRoles()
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
	roles.AddCommand(&cobra.Command{Use: "get NAME", Short: "Show role parents", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		g, e := readRoles()
		if e != nil {
			return e
		}
		p, ok := g[args[0]]
		if !ok {
			return fmt.Errorf("role %q not found", args[0])
		}
		b, _ := json.MarshalIndent(map[string][]string{args[0]: p}, "", "  ")
		_, e = fmt.Fprintln(cmd.OutOrStdout(), string(b))
		return e
	}})
	var parents string
	add := &cobra.Command{Use: "add NAME", Short: "Add a role", Args: cobra.ExactArgs(1), RunE: func(_ *cobra.Command, args []string) error {
		g, e := readRoles()
		if e != nil {
			return e
		}
		if _, ok := g[args[0]]; ok {
			return fmt.Errorf("role %q already exists", args[0])
		}
		g[args[0]] = splitCSV(parents)
		return saveRoles(g)
	}}
	add.Flags().StringVar(&parents, "parents", "", "comma-separated parent roles")
	roles.AddCommand(add)
	var updatedParents string
	update := &cobra.Command{Use: "update NAME", Aliases: []string{"edit"}, Short: "Update a role's parents", Args: cobra.ExactArgs(1), RunE: func(_ *cobra.Command, args []string) error {
		g, e := readRoles()
		if e != nil {
			return e
		}
		if _, ok := g[args[0]]; !ok {
			return fmt.Errorf("role %q not found", args[0])
		}
		g[args[0]] = splitCSV(updatedParents)
		return saveRoles(g)
	}}
	update.Flags().StringVar(&updatedParents, "parents", "", "comma-separated parent roles")
	roles.AddCommand(update)
	roles.AddCommand(&cobra.Command{Use: "delete NAME", Aliases: []string{"remove"}, Short: "Delete a role", Args: cobra.ExactArgs(1), RunE: func(_ *cobra.Command, args []string) error {
		g, e := readRoles()
		if e != nil {
			return e
		}
		if _, ok := g[args[0]]; !ok {
			return fmt.Errorf("role %q not found", args[0])
		}
		delete(g, args[0])
		return saveRoles(g)
	}})
	return roles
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
func readRoles() (map[string][]string, error) {
	path, e := config.ConfigPath()
	if e != nil {
		return nil, e
	}
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		b = data.Roles
	} else if e != nil {
		return nil, e
	}
	var root struct {
		Roles map[string][]string `json:"roles"`
	}
	if e = json.Unmarshal(b, &root); e != nil {
		return nil, e
	}
	if root.Roles == nil {
		root.Roles = map[string][]string{}
	}
	return root.Roles, nil
}
func saveRoles(g map[string][]string) error {
	path, e := config.ConfigPath()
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
	var root map[string]json.RawMessage
	if len(body) > 0 {
		if e = json.Unmarshal(body, &root); e != nil {
			return e
		}
	}
	if root == nil {
		root = map[string]json.RawMessage{}
	}
	roles, e := json.Marshal(g)
	if e != nil {
		return e
	}
	root["roles"] = roles
	body, e = json.MarshalIndent(root, "", "  ")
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
