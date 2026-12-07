// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package cmd

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"runtime/debug"
	"strconv"
	"time"

	"github.com/lmittmann/tint"
	"github.com/mattn/go-colorable"
	"github.com/spf13/cobra"

	"github.com/bmcszk/g1t/internal/color"
	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/config/data"
	"github.com/bmcszk/g1t/internal/slogs"
	"github.com/bmcszk/g1t/internal/view"
)

const (
	appName      = config.AppName
	shortAppDesc = "A terminal UI for git repositories."
	longAppDesc  = "g1t is a TUI for inspecting and navigating git repositories."
)

var (
	version, commit, date, skipLatestRevCheck = "dev", "dev", "n/a", ""
	flags                                     *config.Flags
	initLocsErr                               error

	rootCmd = &cobra.Command{
		Use:     appName,
		Short:   shortAppDesc,
		Long:    longAppDesc,
		Version: version,
		RunE:    run,
	}

	out = colorable.NewColorableStdout()
)

type flagError struct{ err error }

func (e flagError) Error() string { return e.err.Error() }

func init() {
	rootCmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return flagError{err: err}
	})

	rootCmd.SetVersionTemplate("g1t version {{.Version}}\n")
	rootCmd.AddCommand(versionCmd(), infoCmd(), sequenceEditorCmd())
	initLocsErr = config.InitLocs()
	initFlags()
}

// Execute root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func run(*cobra.Command, []string) error {
	if initLocsErr != nil {
		return initLocsErr
	}
	logFile, err := os.OpenFile(
		*flags.LogFile,
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		data.DefaultFileMod,
	)
	if err != nil {
		return fmt.Errorf("log file %q init failed: %w", *flags.LogFile, err)
	}
	defer func() {
		if logFile != nil {
			_ = logFile.Close()
		}
	}()
	defer func() {
		if err := recover(); err != nil {
			slog.Error("Boom!! g1t init failed", slogs.Error, err)
			slog.Error("", slogs.Stack, string(debug.Stack()))
			printLogo(color.Red)
			fmt.Printf("%s", color.Colorize("Boom!! ", color.Red))
			fmt.Printf("%v.\n", err)
		}
	}()

	slog.SetDefault(slog.New(tint.NewTextHandler(logFile, &tint.Options{
		Level:      parseLevel(*flags.LogLevel),
		TimeFormat: time.RFC3339,
	})))

	cfg, err := loadConfiguration()
	if err != nil {
		slog.Warn("Fail to load global configuration", slogs.Error, err)
	}
	app := view.NewApp(cfg)
	if app.Config.G1t.DefaultView != "" {
		app.Config.SetActiveView(app.Config.G1t.DefaultView)
	}

	if err := app.Init(version, int(*flags.RefreshRate)); err != nil {
		return err
	}
	if err := app.Run(); err != nil {
		return err
	}
	if view.ExitStatus != "" {
		return fmt.Errorf("view exit status %s", view.ExitStatus)
	}

	return nil
}

func loadConfiguration() (*config.Config, error) {
	slog.Info("🐶 g1t starting up...")

	cfg := config.NewConfig()
	var errs error

	if err := cfg.Load(config.AppConfigFile, false); err != nil {
		errs = errors.Join(errs, err)
	}
	cfg.G1t.Override(flags)
	if skipLatestRevCheck != "" {
		if b, err := strconv.ParseBool(skipLatestRevCheck); err == nil {
			cfg.G1t.SkipLatestRevCheck = b
		}
	}

	if err := cfg.Save(false); err != nil {
		slog.Error("g1t config save failed", slogs.Error, err)
		errs = errors.Join(errs, err)
	}

	return cfg, errs
}

func parseLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func initFlags() {
	flags = config.NewFlags()
	rootCmd.Flags().Float32VarP(
		flags.RefreshRate,
		"refresh", "r",
		config.DefaultRefreshRate,
		"Specify the default refresh rate as a float (sec)",
	)
	rootCmd.Flags().StringVarP(
		flags.LogLevel,
		"logLevel", "l",
		config.DefaultLogLevel,
		"Specify a log level (error, warn, info, debug)",
	)
	rootCmd.Flags().StringVarP(
		flags.LogFile,
		"logFile", "",
		config.AppLogFile,
		"Specify the log file",
	)
	rootCmd.Flags().BoolVar(
		flags.Headless,
		"headless",
		false,
		"Turn g1t header off",
	)
	rootCmd.Flags().BoolVar(
		flags.NoIcons,
		"no-icons",
		false,
		"Turn nerd-font icons off and draw the ASCII fallbacks",
	)
	rootCmd.Flags().BoolVar(
		flags.Logoless,
		"logoless",
		false,
		"Turn g1t logo off",
	)
	rootCmd.Flags().BoolVar(
		flags.Crumbsless,
		"crumbsless",
		false,
		"Turn g1t crumbs off",
	)
	rootCmd.Flags().BoolVar(
		flags.Splashless,
		"splashless",
		false,
		"Turn g1t splash screen off",
	)
	rootCmd.Flags().BoolVar(
		flags.Invert,
		"invert",
		false,
		"Invert skin (dark to light, light to dark), preserving colors",
	)
	rootCmd.Flags().BoolVar(
		flags.ReadOnly,
		"readonly",
		false,
		"Sets readOnly mode by overriding readOnly configuration setting",
	)
	rootCmd.Flags().BoolVar(
		flags.Write,
		"write",
		false,
		"Sets write mode by overriding the readOnly configuration setting",
	)
	rootCmd.Flags().StringVar(
		flags.ScreenDumpDir,
		"screen-dump-dir",
		"",
		"Sets a path to a dir for a screen dumps",
	)
}
