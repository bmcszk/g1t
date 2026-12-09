// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/fsnotify/fsnotify"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/slogs"
)

const envSkin = "G1T_SKIN"

// Synchronizer manages ui event queue.
type synchronizer interface {
	Flash() *model.Flash
	Logo() *Logo
	QueueUpdateDraw(func())
	QueueUpdate(func())
	ConfigChanged()
}

// Configurator represents an application configuration.
type Configurator struct {
	Config      *config.Config
	Styles      *config.Styles
	customView  *config.CustomView
	customJumps *config.CustomJumps
	skinFile    string
}

func (c *Configurator) CustomView() *config.CustomView {
	if c.customView == nil {
		c.customView = config.NewCustomView()
	}

	return c.customView
}

// CustomJumps returns the custom jumps configuration.
func (c *Configurator) CustomJumps() *config.CustomJumps {
	if c.customJumps == nil {
		c.customJumps = config.NewCustomJumps()
	}

	return c.customJumps
}

// HasSkin returns true if a skin file was located.
func (c *Configurator) HasSkin() bool {
	return c.skinFile != ""
}

// CustomViewsWatcher watches for view config file changes.
func (c *Configurator) CustomViewsWatcher(ctx context.Context, s synchronizer) error {
	file := config.AppViewsFile
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	watchLoop(ctx, w, watchLabels{
		failed:     "CustomView watcher failed",
		cancel:     "CustomViewWatcher canceled",
		cancelFile: file,
		closing:    "Closing CustomView watcher",
	}, func(evt fsnotify.Event) {
		if evt.Name != file || evt.Op == fsnotify.Chmod {
			return
		}
		s.QueueUpdateDraw(func() {
			if err := c.RefreshCustomViews(); err != nil {
				slog.Warn("Custom views refresh failed", slogs.Error, err)
			}
		})
	})

	if err := w.Add(file); err != nil {
		return err
	}
	slog.Debug("Loading custom views", slogs.FileName, file)

	return c.RefreshCustomViews()
}

// RefreshCustomViews load view configuration changes.
func (c *Configurator) RefreshCustomViews() error {
	c.CustomView().Reset()

	return c.CustomView().Load(config.AppViewsFile)
}

// CustomJumpsWatcher watches for jump config file changes.
func (c *Configurator) CustomJumpsWatcher(ctx context.Context, s synchronizer) error {
	file := config.AppJumpsFile
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	watchLoop(ctx, w, watchLabels{
		failed:     "CustomJumps watcher failed",
		cancel:     "CustomJumpsWatcher canceled",
		cancelFile: file,
		closing:    "Closing CustomJumps watcher",
	}, func(evt fsnotify.Event) {
		if evt.Name != file || evt.Op == fsnotify.Chmod {
			return
		}
		s.QueueUpdateDraw(func() {
			if err := c.RefreshCustomJumps(); err != nil {
				slog.Warn("Custom jumps refresh failed", slogs.Error, err)
			}
		})
	})

	if err := w.Add(file); err != nil {
		return err
	}
	slog.Debug("Loading custom jumps", slogs.FileName, file)

	return c.RefreshCustomJumps()
}

// RefreshCustomJumps load jump configuration changes.
func (c *Configurator) RefreshCustomJumps() error {
	c.CustomJumps().Reset()

	return c.CustomJumps().Load(config.AppJumpsFile)
}

// SkinsDirWatcher watches for skin directory file changes.
func (c *Configurator) SkinsDirWatcher(ctx context.Context, s synchronizer) error {
	if _, err := os.Stat(config.AppSkinsDir); errors.Is(err, fs.ErrNotExist) {
		return err
	}
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	watchLoop(ctx, w, watchLabels{
		failed:     "Skin watcher failed",
		cancel:     "SkinWatcher canceled",
		cancelFile: c.skinFile,
		closing:    "Closing Skin watcher",
	}, func(evt fsnotify.Event) {
		if evt.Op == fsnotify.Chmod || filepath.Base(evt.Name) != filepath.Base(c.skinFile) {
			return
		}
		slog.Debug("Skin file changed detected", slogs.FileName, c.skinFile)
		s.QueueUpdateDraw(func() {
			c.RefreshStyles(s)
		})
	})

	slog.Debug("SkinWatcher initialized", slogs.Dir, config.AppSkinsDir)

	return w.Add(config.AppSkinsDir)
}

// ConfigWatcher watches for config settings changes.
func (c *Configurator) ConfigWatcher(ctx context.Context, s synchronizer) error {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	watchLoop(ctx, w, watchLabels{
		failed:  "ConfigWatcher failed",
		cancel:  "ConfigWatcher canceled",
		closing: "Canceling ConfigWatcher",
	}, func(evt fsnotify.Event) {
		c.reloadChangedConfig(evt, s)
	})

	slog.Debug("ConfigWatcher watching", slogs.FileName, config.AppConfigFile)
	if err := w.Add(config.AppConfigFile); err != nil {
		return err
	}

	ct, ok := c.activeConfig()
	if !ok {
		return nil
	}
	ctConfigFile := config.AppContextConfig(ct)
	slog.Debug("ConfigWatcher watching", slogs.FileName, ctConfigFile)

	return w.Add(ctConfigFile)
}

// reloadChangedConfig re-reads the changed file's config and tells the app to follow.
func (c *Configurator) reloadChangedConfig(evt fsnotify.Event, s synchronizer) {
	if !evt.Has(fsnotify.Create) && !evt.Has(fsnotify.Write) {
		return
	}
	slog.Debug("ConfigWatcher file changed", slogs.FileName, evt.Name)
	if evt.Name == config.AppConfigFile {
		c.reloadAppConfig(evt.Name, s)
	} else {
		c.reloadContextConfig(s)
	}
	s.ConfigChanged()
	s.QueueUpdateDraw(func() {
		c.RefreshStyles(s)
	})
}

// reloadAppConfig re-reads the app config file, reporting a failure on the flash and the logo.
func (c *Configurator) reloadAppConfig(name string, s synchronizer) {
	if err := c.Config.Load(name, false); err != nil {
		slog.Error("g1t config reload failed", slogs.Error, err)
		s.Flash().Warn("g1t config reload failed. Check g1t logs!")
		s.Logo().Warn("g1t config reload failed!")
	}
}

// reloadContextConfig re-reads the active context's config, reporting a failure on the flash and the logo.
func (c *Configurator) reloadContextConfig(s synchronizer) {
	if err := c.Config.G1t.Reload(); err != nil {
		slog.Error("g1t context config reload failed", slogs.Error, err)
		s.Flash().Warn("Context config reload failed. Check g1t logs!")
		s.Logo().Warn("Context config reload failed!")
	}
}

// watchLabels names one watcher in its log lines; an empty cancelFile logs the cancel without a file field.
type watchLabels struct {
	failed     string
	cancel     string
	cancelFile string
	closing    string
}

// watchLoop runs the watcher's event loop off the caller's goroutine until the event stream fails or the context ends.
func watchLoop(ctx context.Context, w *fsnotify.Watcher, labels watchLabels, onEvent func(fsnotify.Event)) {
	go func() {
		for {
			select {
			case evt := <-w.Events:
				onEvent(evt)
			case err := <-w.Errors:
				slog.Warn(labels.failed, slogs.Error, err)
				return
			case <-ctx.Done():
				closeWatcher(w, labels)
				return
			}
		}
	}()
}

// closeWatcher logs the end of a watch and releases the watcher.
func closeWatcher(w *fsnotify.Watcher, labels watchLabels) {
	if labels.cancelFile == "" {
		slog.Debug(labels.cancel)
	} else {
		slog.Debug(labels.cancel, slogs.FileName, labels.cancelFile)
	}
	if err := w.Close(); err != nil {
		slog.Error(labels.closing, slogs.Error, err)
	}
}

func (c *Configurator) activeSkin() (string, bool) {
	var skin string
	if c.Config == nil || c.Config.G1t == nil {
		return skin, false
	}

	if sk := os.Getenv(envSkin); sk != "" {
		if _, err := os.Stat(config.SkinFileFromName(sk)); err == nil {
			skin = sk
			slog.Debug("Loading env skin", slogs.Skin, skin)
			return skin, true
		}
	}

	if ct, err := c.Config.G1t.ActiveContext(); err == nil && ct.Skin != "" {
		if _, err := os.Stat(config.SkinFileFromName(ct.Skin)); err == nil {
			skin = ct.Skin
			slog.Debug("Loading context skin",
				slogs.Skin, skin,
				slogs.Context, c.Config.G1t.ActiveContextName(),
			)
			return skin, true
		}
	}

	if sk := c.Config.G1t.UI.Skin; sk != "" {
		if _, err := os.Stat(config.SkinFileFromName(sk)); err == nil {
			skin = sk
			slog.Debug("Loading global skin", slogs.Skin, skin)
			return skin, true
		}
	}

	return skin, skin != ""
}

func (c *Configurator) activeConfig() (contxt string, ok bool) {
	if c.Config == nil || c.Config.G1t == nil {
		return
	}
	if _, err := c.Config.G1t.ActiveContext(); err != nil {
		return
	}
	contxt = c.Config.G1t.ActiveContextName()
	ok = contxt != ""

	return
}

// RefreshStyles load for skin configuration changes.
func (c *Configurator) RefreshStyles(s synchronizer) {
	if c.Config != nil && c.Config.G1t != nil {
		if l := s.Logo(); l != nil {
			l.SetLogo(c.Config.G1t.Logo())
		}
	}
	if c.Styles == nil {
		c.Styles = config.NewStyles()
	}

	c.loadSkinFile(s)
}

func (c *Configurator) loadSkinFile(synchronizer) {
	invert := c.Config.G1t.IsInvert()
	skin, ok := c.activeSkin()
	if !ok {
		slog.Debug("No custom skin found. Using stock skin")
		c.updateStyles("", invert)
		return
	}

	skinFile := config.SkinFileFromName(skin)
	slog.Debug("Loading skin file", slogs.Skin, skinFile)
	c.Styles.Reset(invert)
	if err := c.Styles.Load(skinFile, invert); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			slog.Warn("Skin file not found in skins dir",
				slogs.Skin, filepath.Base(skinFile),
				slogs.Dir, config.AppSkinsDir,
				slogs.Error, err,
			)
			c.updateStyles("", invert)
		} else {
			slog.Error("Failed to parse skin file",
				slogs.Path, filepath.Base(skinFile),
				slogs.Error, err,
			)
			c.updateStyles(skinFile, invert)
		}
	} else {
		c.updateStyles(skinFile, invert)
	}
}

func (c *Configurator) updateStyles(f string, invert bool) {
	c.skinFile = f
	if f == "" {
		c.Styles.Reset(invert)
	}
	c.Styles.Update()

	model1.ModColor = c.Styles.Frame().Status.ModifyColor.Color()
	model1.AddColor = c.Styles.Frame().Status.AddColor.Color()
	model1.ErrColor = c.Styles.Frame().Status.ErrorColor.Color()
	model1.StdColor = c.Styles.Frame().Status.NewColor.Color()
	model1.PendingColor = c.Styles.Frame().Status.PendingColor.Color()
	model1.HighlightColor = c.Styles.Frame().Status.HighlightColor.Color()
	model1.KillColor = c.Styles.Frame().Status.KillColor.Color()
	model1.CompletedColor = c.Styles.Frame().Status.CompletedColor.Color()
}
