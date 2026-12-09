// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/slogs"
	"github.com/bmcszk/g1t/internal/ui"
	"github.com/bmcszk/g1t/internal/ui/dialog"
)

// AllScopes represents actions available for all views.
const AllScopes = "all"

// Runner represents a runnable action handler.
type Runner interface {
	// App returns the current app.
	App() *App

	// GetSelectedItem returns the current selected item.
	GetSelectedItem() string

	// Aliases returns all aliases associated with the view resource.
	Aliases() []string

	// EnvFn returns the current environment function.
	EnvFn() EnvFunc
}

// keyActionTask binds a visible action into one task block of the view's menu and help column: the hints of a block sit
// together, and the blocks follow the ranks their view declares.
func keyActionTask(rank int, d string, a ui.ActionHandler) ui.KeyAction {
	return keyActionTaskWhen(rank, d, a, nil)
}

// keyActionTaskWhen also gates the hint on view state, which the diff view does for the keys that only apply to a
// worktree patch.
func keyActionTaskWhen(rank int, d string, a ui.ActionHandler, applies func() bool) ui.KeyAction {
	return ui.NewKeyActionWithOpts(d, a, ui.ActionOpts{Visible: true, Group: rank, Applies: applies})
}

// keyActionDanger binds a visible action whose key destroys work, so Help and the menu column can flag it.
func keyActionDanger(d string, a ui.ActionHandler) ui.KeyAction {
	return ui.NewKeyActionWithOpts(d, a, ui.ActionOpts{Visible: true, Dangerous: true})
}

func hasAll(scopes []string) bool {
	return slices.Contains(scopes, AllScopes)
}

func includes(aliases []string, s string) bool {
	return slices.Contains(aliases, s)
}

func inScope(scopes, aliases []string) bool {
	if hasAll(scopes) {
		return true
	}
	for _, s := range scopes {
		if slices.Contains(aliases, s) {
			return true
		}
	}

	return false
}

// bindHotKeys reloads the hotkeys file into a view's actions: the view's own keys win, and a stale hotkey binding from
// an earlier load is dropped first, so an edited file takes effect on the next refresh.
func bindHotKeys(r Runner, aa *ui.KeyActions) {
	if err := hotKeyActions(r, aa); err != nil {
		slog.Warn("Hotkeys load failed", slogs.Error, err)
		r.App().Logo().Warn("HotKeys load failed!")
	}
}

func hotKeyActions(r Runner, aa *ui.KeyActions) error {
	hh := config.NewHotKeys()
	aa.Range(func(k tcell.Key, a ui.KeyAction) {
		if a.Opts.HotKey {
			aa.Delete(k)
		}
	})

	var errs error
	if err := hh.Load(r.App().Config.ContextHotkeysPath()); err != nil {
		errs = errors.Join(errs, err)
	}

	for k, hk := range hh.HotKey {
		key, err := asKey(hk.ShortCut)
		if err != nil {
			errs = errors.Join(errs, err)
			continue
		}
		if _, ok := aa.Get(key); ok {
			if !hk.Override {
				errs = errors.Join(errs, fmt.Errorf("duplicate hotkey found for %q in %q", hk.ShortCut, k))
				continue
			}
			slog.Debug("HotKey overrode action shortcut",
				slogs.Shortcut, hk.ShortCut,
				slogs.Key, k,
			)
		}

		command, err := r.EnvFn()().Substitute(hk.Command)
		if err != nil {
			slog.Warn("Invalid shortcut command", slogs.Error, err)
			continue
		}

		aa.Add(key, ui.NewKeyActionWithOpts(
			hk.Description,
			gotoCmd(r, command, "", !hk.KeepHistory),
			ui.ActionOpts{
				Shared: true,
				HotKey: true,
			},
		))
	}

	return errs
}

func gotoCmd(r Runner, cmd, path string, clearStack bool) ui.ActionHandler {
	return func(*tcell.EventKey) *tcell.EventKey {
		r.App().gotoResource(cmd, path, clearStack, true)
		return nil
	}
}

func pluginActions(r Runner, aa *ui.KeyActions) error {
	removePluginActions(aa)

	path, err := r.App().Config.ContextPluginsPath()
	if err != nil {
		return err
	}
	pp := config.NewPlugins()
	if err := pp.Load(path, true); err != nil {
		return err
	}

	return addPluginActions(r, aa, pp)
}

// removePluginActions drops the plugin actions of a previous load.
func removePluginActions(aa *ui.KeyActions) {
	aa.Range(func(k tcell.Key, a ui.KeyAction) {
		if a.Opts.Plugin {
			aa.Delete(k)
		}
	})
}

// addPluginActions binds every plugin in scope, joining a bad shortcut or a taken key into the returned error.
func addPluginActions(r Runner, aa *ui.KeyActions, pp config.Plugins) error {
	var (
		errs    error
		aliases = r.Aliases()
		ro      = r.App().Config.IsReadOnly()
	)
	for k := range pp.Plugins {
		plugin := pp.Plugins[k]
		if !inScope(plugin.Scopes, aliases) || (ro && plugin.Dangerous) {
			continue
		}
		key, err := asKey(plugin.ShortCut)
		if err != nil {
			errs = errors.Join(errs, err)
			continue
		}
		if err := bindPluginAction(r, aa, k, key, &plugin); err != nil {
			errs = errors.Join(errs, err)
		}
	}

	return errs
}

// bindPluginAction adds the plugin's action under its key, unless a built-in holds the key and the plugin may not override.
func bindPluginAction(r Runner, aa *ui.KeyActions, name string, key tcell.Key, plugin *config.Plugin) error {
	if existing, ok := aa.Get(key); ok {
		if !plugin.Override {
			return pluginKeyConflict(name, plugin.ShortCut, existing)
		}
		slog.Debug("Plugin overrode action shortcut",
			slogs.Plugin, name,
			slogs.Key, plugin.ShortCut,
		)
	}
	aa.Add(key, ui.NewKeyActionWithOpts(
		plugin.Description,
		pluginAction(r, plugin),
		ui.ActionOpts{
			Visible:   true,
			Plugin:    true,
			Dangerous: plugin.Dangerous,
		},
	))

	return nil
}

// pluginKeyConflict names the clash: a second plugin on a plugin key, or a plugin on a built-in shortcut.
func pluginKeyConflict(name, shortcut string, existing ui.KeyAction) error {
	if existing.Opts.Plugin {
		return fmt.Errorf("duplicate plugin key found for %q in %q", shortcut, name)
	}

	return fmt.Errorf("plugin %q key %q conflicts with built-in shortcut (use 'override: true' to force)", name, shortcut)
}

func pluginAction(r Runner, p *config.Plugin) ui.ActionHandler {
	return func(evt *tcell.EventKey) *tcell.EventKey {
		path := r.GetSelectedItem()
		if path == "" {
			return evt
		}
		if r.EnvFn() == nil {
			return nil
		}

		// Collect inputs if defined, then execute plugin
		if len(p.Inputs) > 0 {
			d := r.App().Styles.Dialog()
			dialog.ShowPluginInputs(&d, r.App().Content.Pages, "Plugin Inputs", p.Inputs,
				func(msg string) {
					r.App().Flash().Warn(msg)
				},
				func(inputValues dialog.PluginInputValues) {
					executePlugin(r, p, inputValues)
				},
				func() {},
			)
			return nil
		}

		executePlugin(r, p, nil)
		return nil
	}
}

func executePlugin(r Runner, p *config.Plugin, inputValues dialog.PluginInputValues) {
	args, ok := pluginArgs(r, p, inputValues)
	if !ok {
		return
	}
	if !p.ShouldConfirm() {
		launchPlugin(r, p, args)
		return
	}
	confirmPlugin(r, p, args)
}

// pluginArgs substitutes the plugin's args with the collected inputs in the environment; ok is false when a match fails.
func pluginArgs(r Runner, p *config.Plugin, inputValues dialog.PluginInputValues) ([]string, bool) {
	env := r.EnvFn()()
	for name, value := range inputValues {
		env["INPUT_"+strings.ToUpper(name)] = value
	}
	args := make([]string, len(p.Args))
	for i, a := range p.Args {
		arg, err := env.Substitute(a)
		if err != nil {
			slog.Error("Plugin Args match failed", slogs.Error, err)
			return nil, false
		}
		args[i] = arg
	}

	return args, true
}

// confirmPlugin asks before running the command.
func confirmPlugin(r Runner, p *config.Plugin, args []string) {
	msg := fmt.Sprintf("Run?\n%s %s", p.Command, strings.Join(args, " "))
	d := r.App().Styles.Dialog()
	dialog.ShowConfirm(&d, r.App().Content.Pages, "Confirm "+p.Description, msg, func() {
		launchPlugin(r, p, args)
	}, func() {})
}

// launchPlugin runs the command and reports its outcome.
func launchPlugin(r Runner, p *config.Plugin, args []string) {
	opts := shellOpts{
		binary:     p.Command,
		background: p.Background,
		pipes:      p.Pipes,
		args:       args,
	}
	suspend, errChan, statusChan := run(r.App(), &opts)
	if !suspend {
		r.App().Flash().Infof("Plugin command failed: %q", p.Description)
		return
	}
	if errs := collectErrors(errChan); errs != nil {
		if !strings.Contains(errs.Error(), "signal: interrupt") {
			slog.Error("Plugin command failed", slogs.Error, errs)
			r.App().cowCmd(errs.Error())
			return
		}
	}
	go watchPluginStatus(r, p, statusChan)
}

// collectErrors drains the command's error stream.
func collectErrors(errChan <-chan error) error {
	var errs error
	for e := range errChan {
		errs = errors.Join(errs, e)
	}

	return errs
}

// watchPluginStatus reports the launch, or the command's own output line when the plugin overwrites the view.
func watchPluginStatus(r Runner, p *config.Plugin, statusChan <-chan string) {
	for st := range statusChan {
		if !p.OverwriteOutput {
			r.App().Flash().Infof("Plugin command launched successfully: %q", st)
			continue
		}
		if strings.Contains(st, outputPrefix) {
			infoMsg := strings.TrimPrefix(st, outputPrefix)
			r.App().Flash().Info(strings.TrimSpace(infoMsg))
			return
		}
	}
}
