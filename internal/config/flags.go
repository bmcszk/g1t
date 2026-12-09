// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config

const (
	// DefaultRefreshRate represents the refresh interval.
	DefaultRefreshRate float32 = 2.0 // secs

	// DefaultLogLevel represents the default log level.
	DefaultLogLevel = "info"

	// DefaultCommand represents the default command to run.
	DefaultCommand = ""
)

// Flags holds the command line overrides.
type Flags struct {
	RefreshRate   *float32
	LogLevel      *string
	LogFile       *string
	Headless      *bool
	NoIcons       *bool
	Logoless      *bool
	Command       *string
	AllNamespaces *bool
	ReadOnly      *bool
	Write         *bool
	Crumbsless    *bool
	Splashless    *bool
	Invert        *bool
	ScreenDumpDir *string
}

// NewFlags returns new configuration flags.
func NewFlags() *Flags {
	return &Flags{
		RefreshRate:   new(DefaultRefreshRate),
		LogLevel:      new(DefaultLogLevel),
		LogFile:       new(AppLogFile),
		Headless:      new(false),
		NoIcons:       new(false),
		Logoless:      new(false),
		Command:       new(DefaultCommand),
		AllNamespaces: new(false),
		ReadOnly:      new(false),
		Write:         new(false),
		Crumbsless:    new(false),
		Splashless:    new(false),
		Invert:        new(false),
		ScreenDumpDir: new(AppDumpsDir),
	}
}
