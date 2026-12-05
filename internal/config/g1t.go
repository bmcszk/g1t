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
	"strings"
	"sync"
	"time"

	"github.com/bmcszk/g1t/internal/config/data"
	"github.com/bmcszk/g1t/internal/slogs"
)

type gpuVendors map[string]string

// KnownGPUVendors tracks a set of known GPU vendors.
var KnownGPUVendors = defaultGPUVendors

var defaultGPUVendors = gpuVendors{
	"nvidia":        "nvidia.com/gpu",
	"nvidia-shared": "nvidia.com/gpu.shared",
	"amd":           "amd.com/gpu",
	"intel":         "gpu.intel.com/i915",
}

// G1t tracks the application configuration.
type G1t struct {
	LiveViewAutoRefresh bool       `json:"liveViewAutoRefresh" yaml:"liveViewAutoRefresh"`
	GPUVendors          gpuVendors `json:"gpuVendors" yaml:"gpuVendors"`
	ScreenDumpDir       string     `json:"screenDumpDir" yaml:"screenDumpDir,omitempty"`
	RefreshRate         float32    `json:"refreshRate" yaml:"refreshRate"`
	APIServerTimeout    string     `json:"apiServerTimeout" yaml:"apiServerTimeout"`
	MaxConnRetry        int32      `json:"maxConnRetry" yaml:"maxConnRetry"`
	ReadOnly            bool       `json:"readOnly" yaml:"readOnly"`
	NoExitOnCtrlC       bool       `json:"noExitOnCtrlC" yaml:"noExitOnCtrlC"`
	PortForwardAddress  string     `json:"portForwardAddress" yaml:"portForwardAddress"`
	UI                  UI         `json:"ui" yaml:"ui"`
	SkipLatestRevCheck  bool       `json:"skipLatestRevCheck" yaml:"skipLatestRevCheck"`
	DisablePodCounting  bool       `json:"disablePodCounting" yaml:"disablePodCounting"`
	ImageScans          ImageScans `json:"imageScans" yaml:"imageScans"`
	Logger              Logger     `json:"logger" yaml:"logger"`
	Thresholds          Threshold  `json:"thresholds" yaml:"thresholds"`
	DefaultView         string     `json:"defaultView" yaml:"defaultView"`
	manualRefreshRate   float32
	manualReadOnly      *bool
	manualCommand       *string
	manualScreenDumpDir *string
	refreshRateWarned   bool
	dir                 *data.Dir
	activeContextName   string
	activeConfig        *data.Config
	mx                  sync.RWMutex
	contextSwitch       bool
}

// NewG1t returns a configuration holding the g1t defaults.
func NewG1t() *G1t {
	return &G1t{
		// g1t v1 draws ASCII glyphs by default: a terminal without a nerd font must never see tofu.
		UI:                 UI{NoIcons: true},
		RefreshRate:        defaultRefreshRate,
		GPUVendors:         make(gpuVendors),
		MaxConnRetry:       defaultMaxConnRetry,
		ScreenDumpDir:      AppDumpsDir,
		Logger:             NewLogger(),
		Thresholds:         NewThreshold(),
		PortForwardAddress: defaultPFAddress(),
		dir:                data.NewDir(AppContextsDir),
	}
}

func (k *G1t) ToggleContextSwitch(b bool) {
	k.mx.Lock()
	defer k.mx.Unlock()

	k.contextSwitch = b
}

func (k *G1t) getContextSwitch() bool {
	k.mx.Lock()
	defer k.mx.Unlock()

	return k.contextSwitch
}

// Save writes the active context configuration to disk.
func (k *G1t) Save(contextName string, force bool) error {
	path := filepath.Join(
		AppContextsDir,
		data.SanitizeFileName(contextName),
		data.MainConfigFile,
	)

	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) || force {
		slog.Debug("[CONFIG] Saving context config to disk",
			slogs.Path, path,
			slogs.Cluster, k.getActiveConfig().Context.GetClusterName(),
			slogs.Context, k.getActiveContextName(),
		)
		return k.dir.Save(path, k.getActiveConfig())
	}

	return nil
}

// Merge folds k1 into the receiver.
func (k *G1t) Merge(k1 *G1t) {
	if k1 == nil {
		return
	}
	k.mx.Lock()
	defer k.mx.Unlock()

	for k, v := range k1.GPUVendors {
		KnownGPUVendors[k] = v
	}

	k.LiveViewAutoRefresh = k1.LiveViewAutoRefresh
	k.DefaultView = k1.DefaultView
	k.ScreenDumpDir = k1.ScreenDumpDir
	k.RefreshRate = k1.RefreshRate
	k.APIServerTimeout = k1.APIServerTimeout
	k.MaxConnRetry = k1.MaxConnRetry
	k.ReadOnly = k1.ReadOnly
	k.NoExitOnCtrlC = k1.NoExitOnCtrlC
	k.PortForwardAddress = k1.PortForwardAddress
	k.UI = k1.UI
	k.SkipLatestRevCheck = k1.SkipLatestRevCheck
	k.DisablePodCounting = k1.DisablePodCounting
	k.Logger = k1.Logger
	k.ImageScans = k1.ImageScans
	if k1.Thresholds != nil {
		k.Thresholds = k1.Thresholds
	}
}

// AppScreenDumpDir fetch screen dumps dir.
func (k *G1t) AppScreenDumpDir() string {
	d := k.ScreenDumpDir
	if isStringSet(k.manualScreenDumpDir) {
		d = *k.manualScreenDumpDir
		k.ScreenDumpDir = d
	}
	if d == "" {
		d = AppDumpsDir
	}

	return d
}

// ContextScreenDumpDir fetch context specific screen dumps dir.
func (k *G1t) ContextScreenDumpDir() string {
	return filepath.Join(k.AppScreenDumpDir(), k.contextPath())
}

func (k *G1t) contextPath() string {
	if k.getActiveConfig() == nil {
		return "na"
	}

	return data.SanitizeContextSubpath(
		k.getActiveConfig().Context.GetClusterName(),
		k.ActiveContextName(),
	)
}

// Reset resets configuration and context.
func (k *G1t) Reset() {
	k.setActiveConfig(nil)
	k.setActiveContextName("")
}

// ActiveContextNamespace fetch the context active ns.
func (k *G1t) ActiveContextNamespace() (string, error) {
	// If no context is set, return default namespace
	if k.ActiveContextName() == "" {
		return data.DefaultNamespace, nil
	}
	act, err := k.ActiveContext()
	if err != nil {
		return "", err
	}

	return act.Namespace.Active, nil
}

// ActiveContextName returns the active context name.
func (k *G1t) ActiveContextName() string {
	return k.getActiveContextName()
}

// ActiveContext returns the currently active context.
func (k *G1t) ActiveContext() (*data.Context, error) {
	if cfg := k.getActiveConfig(); cfg != nil && cfg.Context != nil {
		return cfg.Context, nil
	}
	ctxName := k.ActiveContextName()
	if ctxName == "" {
		return nil, errors.New("no active context available")
	}
	ct, err := k.ActivateContext(ctxName)

	return ct, err
}

func (k *G1t) setActiveConfig(c *data.Config) {
	k.mx.Lock()
	defer k.mx.Unlock()

	k.activeConfig = c
}

func (k *G1t) getActiveConfig() *data.Config {
	k.mx.RLock()
	defer k.mx.RUnlock()

	return k.activeConfig
}

func (k *G1t) setActiveContextName(n string) {
	k.mx.Lock()
	defer k.mx.Unlock()

	k.activeContextName = n
}

func (k *G1t) getActiveContextName() string {
	k.mx.RLock()
	defer k.mx.RUnlock()

	return k.activeContextName
}

// ActivateContext initializes the active context if not present.
func (k *G1t) ActivateContext(contextName string) (*data.Context, error) {
	k.setActiveContextName(contextName)
	cfg, err := k.dir.Load(contextName)
	if err != nil {
		return nil, err
	}
	k.setActiveConfig(cfg)
	k.Validate()
	if k.getActiveConfig().Context.Namespace.Active == "" {
		k.getActiveConfig().Context.Namespace.Active = data.DefaultNamespace
	}
	if k.getActiveConfig().Context == nil {
		return nil, fmt.Errorf("context activation failed for: %s", contextName)
	}

	return k.getActiveConfig().Context, nil
}

// Reload reloads the context config from disk.
func (k *G1t) Reload() error {
	// Switching context skipping reload...
	if k.getContextSwitch() {
		return nil
	}
	ctxName := k.getActiveContextName()
	if ctxName == "" {
		return errors.New("no active context available")
	}
	cfg, err := k.dir.Load(ctxName)
	if err != nil {
		return err
	}
	k.setActiveConfig(cfg)
	k.getActiveConfig().Validate()

	return nil
}

// Override applies the cli flags over the loaded configuration.
func (k *G1t) Override(flags *Flags) {
	if flags.RefreshRate != nil && *flags.RefreshRate != DefaultRefreshRate {
		k.manualRefreshRate = float32(*flags.RefreshRate)
	}

	k.UI.manualHeadless = flags.Headless
	k.UI.manualNoIcons = flags.NoIcons
	k.UI.manualLogoless = flags.Logoless
	k.UI.manualCrumbsless = flags.Crumbsless
	k.UI.manualSplashless = flags.Splashless
	k.UI.manualInvert = flags.Invert
	if flags.ReadOnly != nil && *flags.ReadOnly {
		k.manualReadOnly = flags.ReadOnly
	}
	if flags.Write != nil && *flags.Write {
		var falseVal bool
		k.manualReadOnly = &falseVal
	}
	k.manualCommand = flags.Command
	k.manualScreenDumpDir = flags.ScreenDumpDir
	if isStringSet(k.manualScreenDumpDir) {
		k.ScreenDumpDir = *k.manualScreenDumpDir
	}
}

// IsHeadless returns headless setting.
func (k *G1t) IsHeadless() bool {
	if IsBoolSet(k.UI.manualHeadless) {
		return true
	}

	return k.UI.Headless
}

// IsNoIcons returns true when the ui must draw ASCII glyphs instead of nerd-font icons.
func (k *G1t) IsNoIcons() bool {
	if IsBoolSet(k.UI.manualNoIcons) {
		return true
	}

	return k.UI.NoIcons
}

// IsLogoless returns logoless setting.
func (k *G1t) IsLogoless() bool {
	if IsBoolSet(k.UI.manualLogoless) {
		return true
	}

	return k.UI.Logoless
}

// IsCrumbsless returns crumbsless setting.
func (k *G1t) IsCrumbsless() bool {
	if IsBoolSet(k.UI.manualCrumbsless) {
		return true
	}

	return k.UI.Crumbsless
}

// IsSplashless returns splashless setting.
func (k *G1t) IsSplashless() bool {
	if IsBoolSet(k.UI.manualSplashless) {
		return true
	}

	return k.UI.Splashless
}

// IsInvert returns invert setting.
func (k *G1t) IsInvert() bool {
	if IsBoolSet(k.UI.manualInvert) {
		return true
	}

	return k.UI.Invert
}

// Logo returns the configured header logo ascii art.
func (k *G1t) Logo() string {
	if cfg := k.getActiveConfig(); cfg != nil {
		if art := cfg.Logo(); strings.TrimSpace(art) != "" {
			return art
		}
	}
	k.mx.RLock()
	defer k.mx.RUnlock()
	if strings.TrimSpace(k.UI.Logo) == "" {
		return ""
	}

	return k.UI.Logo
}

// GetRefreshRate returns the current refresh rate.
func (k *G1t) GetRefreshRate() float32 {
	k.mx.Lock()
	defer k.mx.Unlock()

	rate := k.RefreshRate
	if k.manualRefreshRate != 0 {
		rate = k.manualRefreshRate
	}
	if rate < DefaultRefreshRate {
		if !k.refreshRateWarned {
			slog.Warn("Refresh rate is below minimum, capping to minimum value",
				slogs.Requested, float64(rate),
				slogs.Minimum, float64(DefaultRefreshRate))
			k.refreshRateWarned = true
		}
		return DefaultRefreshRate
	}
	return rate
}

// RefreshDuration returns the refresh rate as a time.Duration.
func (k *G1t) RefreshDuration() time.Duration {
	return time.Duration(k.GetRefreshRate() * float32(time.Second))
}

// IsReadOnly returns the readonly setting.
func (k *G1t) IsReadOnly() bool {
	ro := k.ReadOnly
	if cfg := k.getActiveConfig(); cfg != nil && cfg.Context.ReadOnly != nil {
		ro = *cfg.Context.ReadOnly
	}
	if k.manualReadOnly != nil {
		ro = *k.manualReadOnly
	}

	return ro
}

// Validate the current configuration.
func (k *G1t) Validate() {
	if k.RefreshRate <= 0 {
		k.RefreshRate = defaultRefreshRate
	}
	if k.MaxConnRetry <= 0 {
		k.MaxConnRetry = defaultMaxConnRetry
	}

	if a := os.Getenv(envPFAddress); a != "" {
		k.PortForwardAddress = a
	}
	if k.PortForwardAddress == "" {
		k.PortForwardAddress = defaultPFAddress()
	}

	if k.getActiveConfig() == nil {
		_, _ = k.ActivateContext(k.getActiveContextName())
	}
	k.Logger = k.Logger.Validate()
	k.Thresholds = k.Thresholds.Validate()

	if cfg := k.getActiveConfig(); cfg != nil {
		cfg.Validate()
	}
}
