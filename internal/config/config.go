// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/bmcszk/g1t/internal/config/data"
	"github.com/bmcszk/g1t/internal/config/json"
	"github.com/bmcszk/g1t/internal/slogs"
	"github.com/bmcszk/g1t/internal/view/cmd"
)

// Config holds the g1t configuration.
type Config struct {
	G1t *G1t `yaml:"g1t" json:"g1t"`
}

// NewConfig creates a new default config.
func NewConfig() *Config {
	return &Config{
		G1t: NewG1t(),
	}
}

// IsReadOnly reports whether g1t runs in read-only mode.
func (c *Config) IsReadOnly() bool {
	return c.G1t.IsReadOnly()
}

// ContextHotkeysPath returns a context specific hotkeys file spec.
func (c *Config) ContextHotkeysPath() string {
	if _, err := c.G1t.ActiveContext(); err != nil {
		return ""
	}

	return AppContextHotkeysFile(c.G1t.activeContextName)
}

// ContextAliasesPath returns a context specific aliases file spec.
func (c *Config) ContextAliasesPath() string {
	if _, err := c.G1t.ActiveContext(); err != nil {
		return ""
	}

	return AppContextAliasesFile(c.G1t.activeContextName)
}

// ContextPluginsPath returns a context specific plugins file spec.
func (c *Config) ContextPluginsPath() (string, error) {
	if _, err := c.G1t.ActiveContext(); err != nil {
		return "", err
	}

	return AppContextPluginsFile(c.G1t.activeContextName), nil
}

// Reset resets the context to the new current context/cluster.
func (c *Config) Reset() {
	c.G1t.Reset()
}

func (c *Config) ActivateContext(n string) (*data.Context, error) {
	ct, err := c.G1t.ActivateContext(n)
	if err != nil {
		return nil, fmt.Errorf("set current context failed. %w", err)
	}

	return ct, nil
}

// CurrentContext fetch the configuration active context.
func (c *Config) CurrentContext() (*data.Context, error) {
	return c.G1t.ActiveContext()
}

// ActiveNamespace returns the active namespace in the current context.
// If none found return the empty ns.
func (c *Config) ActiveNamespace() string {
	ns, err := c.G1t.ActiveContextNamespace()
	if err != nil {
		slog.Error("Unable to assert active namespace. Using default", slogs.Error, err)
		ns = data.DefaultNamespace
	}

	return ns
}

// FavNamespaces returns fav namespaces in the current context.
func (c *Config) FavNamespaces() []string {
	ct, err := c.G1t.ActiveContext()
	if err != nil {
		return nil
	}
	return ct.Namespace.Favorites
}

// SetActiveNamespace set the active namespace in the current context.
func (c *Config) SetActiveNamespace(ns string) error {
	if ns == data.ClusterScope {
		slog.Debug("No namespace given. skipping!", slogs.Namespace, ns)
		return nil
	}
	// If no context is configured, skip setting active namespace
	if c.G1t.ActiveContextName() == "" {
		slog.Debug("No context configured, skipping set active namespace")
		return nil
	}
	ct, err := c.G1t.ActiveContext()
	if err != nil {
		return err
	}

	return ct.Namespace.SetActive(ns)
}

// ActiveView returns the active view in the current context.
func (c *Config) ActiveView() string {
	ct, err := c.G1t.ActiveContext()
	if err != nil {
		return data.DefaultView
	}
	v := ct.View.Active
	if c.G1t.manualCommand != nil && *c.G1t.manualCommand != "" {
		v = *c.G1t.manualCommand
		// We reset the manualCommand property because
		// the command-line switch should only be considered once,
		// on startup.
		*c.G1t.manualCommand = ""
	}

	return v
}

func (c *Config) ResetActiveView() {
	if isStringSet(c.G1t.manualCommand) {
		return
	}
	v := c.ActiveView()
	if v == "" {
		return
	}
	p := cmd.NewInterpreter(v)
	if p.HasNS() {
		c.SetActiveView(p.Cmd())
	}
}

// SetActiveView sets current context active view.
func (c *Config) SetActiveView(view string) {
	if ct, err := c.G1t.ActiveContext(); err == nil {
		ct.View.Active = view
	}
}

func (c *Config) ActiveContextName() string {
	return c.G1t.activeContextName
}

func (c *Config) Merge(c1 *Config) {
	c.G1t.Merge(c1.G1t)
}

// Load loads the global g1t configuration from file.
func (c *Config) Load(path string, force bool) error {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		if err := c.Save(force); err != nil {
			return err
		}
	}

	return c.loadFile(path)
}

// LoadRepoOverride merges the worktree's own g1t.yml over the global config, so one repository can carry its own
// view/skin/threshold settings. A worktree without the file is not an error.
func (c *Config) LoadRepoOverride(dir string) error {
	if dir == "" {
		return nil
	}
	path := filepath.Join(dir, data.RepoConfigFile)
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	return c.loadFile(path)
}

func (c *Config) loadFile(path string) error {
	bb, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var errs error
	if err := data.JSONValidator.Validate(json.G1tSchema, bb); err != nil {
		errs = errors.Join(errs, fmt.Errorf("g1t config file %q load failed:\n%w", path, err))
	}

	var cfg Config
	if err := yaml.Unmarshal(bb, &cfg); err != nil {
		errs = errors.Join(errs, fmt.Errorf("%s load failed: %w", path, err))
	}
	c.Merge(&cfg)
	c.G1t.UI.NoIcons = noIconsSetting(bb)

	return errs
}

// noIconsSetting keeps icons off unless the document names ui.noIcons itself, which a transplanted config may not, so a
// missing key must not switch nerd-font glyphs on behind a terminal that cannot draw them.
func noIconsSetting(bb []byte) bool {
	var doc struct {
		G1t struct {
			UI struct {
				NoIcons *bool `yaml:"noIcons"`
			} `yaml:"ui"`
		} `yaml:"g1t"`
	}
	if err := yaml.Unmarshal(bb, &doc); err != nil || doc.G1t.UI.NoIcons == nil {
		return true
	}

	return *doc.G1t.UI.NoIcons
}

// Save configuration to disk.
func (c *Config) Save(force bool) error {
	contextName := c.G1t.ActiveContextName()
	// Skip saving if no context is configured
	if contextName == "" {
		slog.Debug("No context configured, skipping config save")
		return nil
	}
	c.Validate()
	if err := c.G1t.Save(contextName, force); err != nil {
		return err
	}
	if _, err := os.Stat(AppConfigFile); errors.Is(err, fs.ErrNotExist) {
		return c.SaveFile(AppConfigFile)
	}

	return nil
}

// SaveFile writes the configuration to path.
func (c *Config) SaveFile(path string) error {
	if err := data.EnsureDirPath(path, data.DefaultDirMod); err != nil {
		return err
	}

	if err := data.SaveYAML(path, c); err != nil {
		slog.Error("Unable to save g1t config file", slogs.Error, err)
		return err
	}

	slog.Info("[CONFIG] Saving g1t config to disk", slogs.Path, path)
	return nil
}

// Validate the configuration.
func (c *Config) Validate() {
	if c.G1t == nil {
		c.G1t = NewG1t()
	}
	c.G1t.Validate()
}

// Dump for debug...
func (c *Config) Dump(msg string) {
	ct, err := c.G1t.ActiveContext()
	if err == nil {
		bb, _ := yaml.Marshal(ct)
		fmt.Printf("Dump: %q\n%s\n", msg, string(bb))
	} else {
		fmt.Println("BOOM!", err)
	}
}
