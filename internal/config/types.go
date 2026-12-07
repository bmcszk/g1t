// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config

const (
	defaultRefreshRate  = 2
	defaultMaxConnRetry = 5

	// CPU tracks cpu usage.
	CPU = "cpu"

	// MEM tracks memory usage.
	MEM = "memory"
)

// UI tracks ui specific configs.
type UI struct {
	// EnableMouse toggles mouse support.
	EnableMouse bool `json:"enableMouse" yaml:"enableMouse"`

	// Headless toggles top header display.
	Headless bool `json:"headless" yaml:"headless"`

	// LogoLess toggles the g1t logo.
	Logoless bool `json:"logoless" yaml:"logoless"`

	// Crumbsless toggles nav crumb display.
	Crumbsless bool `json:"crumbsless" yaml:"crumbsless"`

	// Splashless disables the splash screen on startup.
	Splashless bool `json:"splashless" yaml:"splashless"`

	// Reactive toggles reactive ui changes.
	Reactive bool `json:"reactive" yaml:"reactive"`

	// NoIcons toggles nerd-font icons; true draws the ASCII fallbacks instead.
	NoIcons bool `json:"noIcons" yaml:"noIcons"`

	// Invert inverts all skin colors using Oklch lightness inversion.
	Invert bool `json:"invert" yaml:"invert"`

	// Skin names the skin to load when the context sets none.
	// Can be overridden per context.
	Skin string `json:"skin" yaml:"skin,omitempty"`

	// Logo represents custom header ascii art.
	// Can be overridden per context.
	Logo string `json:"logo" yaml:"logo,omitempty"`

	// DefaultsToFullScreen toggles fullscreen on views like logs, yaml, details.
	DefaultsToFullScreen bool `json:"defaultsToFullScreen" yaml:"defaultsToFullScreen"`

	// UseFullGVRTitle toggles the display of full GVR (group/version/resource) vs R in views title.
	UseFullGVRTitle bool `json:"useFullGVRTitle" yaml:"useFullGVRTitle"`

	// EllipsisColor paints the marker a clipped table row ends with; empty falls back to the skin title counter color.
	EllipsisColor Color `json:"ellipsisColor,omitempty" yaml:"ellipsisColor,omitempty"`

	manualHeadless   *bool
	manualNoIcons    *bool
	manualLogoless   *bool
	manualCrumbsless *bool
	manualSplashless *bool
	manualInvert     *bool
}
