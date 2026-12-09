// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/adrg/xdg"
	"github.com/karrick/godirwalk"
	"gopkg.in/yaml.v3"

	"github.com/bmcszk/g1t/internal/config/data"
	"github.com/bmcszk/g1t/internal/config/json"
	"github.com/bmcszk/g1t/internal/slogs"
)

type plugins map[string]Plugin

// Plugins represents a collection of plugins.
type Plugins struct {
	Plugins plugins `yaml:"plugins"`
}

// PluginInputType represents the type of input field.
type PluginInputType string

const (
	InputTypeString   PluginInputType = "string"
	InputTypeNumber   PluginInputType = "number"
	InputTypeBool     PluginInputType = "bool"
	InputTypeDropdown PluginInputType = "dropdown"
)

// PluginInput describes an input field for a plugin.
type PluginInput struct {
	Name     string          `yaml:"name"`
	Label    string          `yaml:"label"`
	Type     PluginInputType `yaml:"type"`
	Required bool            `yaml:"required"`
	Default  string          `yaml:"default"`
	Options  []string        `yaml:"options"`
}

// Plugin describes a plugin entry.
type Plugin struct {
	Scopes          []string      `yaml:"scopes"`
	Args            []string      `yaml:"args"`
	ShortCut        string        `yaml:"shortCut"`
	Override        bool          `yaml:"override"`
	Pipes           []string      `yaml:"pipes"`
	Description     string        `yaml:"description"`
	Command         string        `yaml:"command"`
	Confirm         *bool         `yaml:"confirm"`
	Background      bool          `yaml:"background"`
	Dangerous       bool          `yaml:"dangerous"`
	OverwriteOutput bool          `yaml:"overwriteOutput"`
	Inputs          []PluginInput `yaml:"inputs"`
}

func (p Plugin) String() string {
	return fmt.Sprintf("[%s] %s(%s)", p.ShortCut, p.Command, strings.Join(p.Args, " "))
}

// ShouldConfirm returns whether the plugin should show a confirmation dialog.
// Defaults to true when inputs are defined, false otherwise.
func (p *Plugin) ShouldConfirm() bool {
	if p.Confirm != nil {
		return *p.Confirm
	}
	return len(p.Inputs) > 0
}

// Validate checks the plugin configuration for errors.
func (p *Plugin) Validate() error {
	seen := make(map[string]struct{}, len(p.Inputs))
	for _, input := range p.Inputs {
		if _, ok := seen[input.Name]; ok {
			return fmt.Errorf("duplicate input name %q", input.Name)
		}
		seen[input.Name] = struct{}{}

		if err := validateInputDefault(&input); err != nil {
			return err
		}
	}

	return nil
}

// validateInputDefault checks the declared default against the input's type; a blank default is always valid.
func validateInputDefault(input *PluginInput) error {
	if input.Default == "" {
		return nil
	}

	switch input.Type {
	case InputTypeDropdown:
		if !slices.Contains(input.Options, input.Default) {
			return fmt.Errorf("default value %q for input %q is not a valid option", input.Default, input.Name)
		}
	case InputTypeBool:
		if input.Default != "true" && input.Default != "false" {
			return fmt.Errorf("default value %q for bool input %q must be \"true\" or \"false\"", input.Default, input.Name)
		}
	case InputTypeNumber:
		if _, err := strconv.ParseFloat(input.Default, 64); err != nil {
			return fmt.Errorf("default value %q for number input %q is not a valid number", input.Default, input.Name)
		}
	}

	return nil
}

// NewPlugins returns a new plugin.
func NewPlugins() Plugins {
	return Plugins{
		Plugins: make(map[string]Plugin),
	}
}

// Load plugins from the config file, the given extra one, and the XDG plugin dirs.
func (p Plugins) Load(path string, loadExtra bool) error {
	var errs error

	// Load from global config file
	if err := p.load(AppPluginsFile); err != nil {
		errs = errors.Join(errs, err)
	}

	// Load from cluster/context config
	if err := p.load(path); err != nil {
		errs = errors.Join(errs, err)
	}

	if !loadExtra {
		return errs
	}
	// Load from XDG dirs
	const pluginsDir = "g1t/plugins"
	for _, dir := range append(xdg.DataDirs, xdg.DataHome, xdg.ConfigHome) {
		path := filepath.Join(dir, pluginsDir)
		if err := p.loadDir(path); err != nil {
			errs = errors.Join(errs, err)
		}
	}

	return errs
}

func (p *Plugins) load(path string) error {
	bb, scheme, err := readPluginsFile(path)
	if err != nil {
		return err
	}

	switch scheme {
	case json.PluginSchema:
		return p.loadPlugin(path, bb)
	case json.PluginsSchema:
		return p.loadPlugins(path, bb)
	case json.PluginMultiSchema:
		return p.loadPluginMulti(path, bb)
	}

	return nil
}

// readPluginsFile returns the plugin file bytes and the schema they validate against; a missing file is no error.
func readPluginsFile(path string) (bb []byte, scheme string, err error) {
	if _, statErr := os.Stat(path); errors.Is(statErr, fs.ErrNotExist) {
		return nil, "", nil
	}
	bb, err = os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	scheme, err = data.JSONValidator.ValidatePlugins(bb)
	if err != nil {
		slog.Warn("Plugin schema validation failed",
			slogs.Path, path,
			slogs.Error, err,
		)
		return nil, "", fmt.Errorf("plugin validation failed for %s: %w", path, err)
	}

	d := yaml.NewDecoder(bytes.NewReader(bb))
	d.KnownFields(true)

	return bb, scheme, nil
}

// loadPlugin reads a file holding one plugin, named after the file.
func (p *Plugins) loadPlugin(path string, bb []byte) error {
	var o Plugin
	if err := yaml.Unmarshal(bb, &o); err != nil {
		return fmt.Errorf("plugin unmarshal failed for %s: %w", path, err)
	}
	if err := o.Validate(); err != nil {
		return fmt.Errorf("plugin validation failed for %s: %w", path, err)
	}
	p.Plugins[strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))] = o

	return nil
}

// loadPlugins reads a file holding a plugins section.
func (p *Plugins) loadPlugins(path string, bb []byte) error {
	var oo Plugins
	if err := yaml.Unmarshal(bb, &oo); err != nil {
		return fmt.Errorf("plugin unmarshal failed for %s: %w", path, err)
	}

	return p.addValidated(path, oo.Plugins)
}

// loadPluginMulti reads a file holding the plugin set directly.
func (p *Plugins) loadPluginMulti(path string, bb []byte) error {
	var oo plugins
	if err := yaml.Unmarshal(bb, &oo); err != nil {
		return fmt.Errorf("plugin unmarshal failed for %s: %w", path, err)
	}

	return p.addValidated(path, oo)
}

// addValidated validates each plugin of the set and adds it under its key.
func (p *Plugins) addValidated(path string, set plugins) error {
	for k := range set {
		plug := set[k]
		if err := plug.Validate(); err != nil {
			return fmt.Errorf("plugin %q validation failed for %s: %w", k, path, err)
		}
		p.Plugins[k] = plug
	}

	return nil
}

func (p Plugins) loadDir(dir string) error {
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	var errs error
	errs = errors.Join(errs, godirwalk.Walk(dir, &godirwalk.Options{
		FollowSymbolicLinks: true,
		Callback: func(path string, de *godirwalk.Dirent) error {
			if de.IsDir() || !isYamlFile(de.Name()) {
				return nil
			}
			errs = errors.Join(errs, p.load(path))
			return nil
		},
		ErrorCallback: func(osPathname string, err error) godirwalk.ErrorAction {
			slog.Warn("Error at %s: %v - skipping node", slogs.Path, osPathname, slogs.Error, err)
			return godirwalk.SkipNode
		},
	}))

	return errs
}
