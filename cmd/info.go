// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package cmd

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/bmcszk/g1t/internal/color"
	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/slogs"
	"github.com/bmcszk/g1t/internal/ui"
)

func infoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "info",
		Short: "List g1t configurations info",
		RunE:  printInfo,
	}
}

func printInfo(*cobra.Command, []string) error {
	if err := config.InitLocs(); err != nil {
		return err
	}

	const fmat = "%-27s %s\n"
	printLogo(color.Cyan)
	printTuple(fmat, "Version", version, color.Cyan)
	printTuple(fmat, "Config", config.AppConfigFile, color.Cyan)
	printTuple(fmat, "Custom Views", config.AppViewsFile, color.Cyan)
	printTuple(fmat, "Custom Jumps", config.AppJumpsFile, color.Cyan)
	printTuple(fmat, "Plugins", config.AppPluginsFile, color.Cyan)
	printTuple(fmat, "Hotkeys", config.AppHotKeysFile, color.Cyan)
	printTuple(fmat, "Aliases", config.AppAliasesFile, color.Cyan)
	printTuple(fmat, "Skins", config.AppSkinsDir, color.Cyan)
	printTuple(fmat, "Context Configs", config.AppContextsDir, color.Cyan)
	printTuple(fmat, "Logs", config.AppLogFile, color.Cyan)
	printTuple(fmat, "Benchmarks", config.AppBenchmarksDir, color.Cyan)
	printTuple(fmat, "ScreenDumps", getScreenDumpDirForInfo(), color.Cyan)

	return nil
}

func printLogo(c color.Paint) {
	for _, l := range ui.LogoSmall {
		_, _ = fmt.Fprintln(out, color.Colorize(l, c))
	}
	_, _ = fmt.Fprintln(out)
}

// getScreenDumpDirForInfo returns the screen dump dir named by the config file, or the default when it names none.
func getScreenDumpDirForInfo() string {
	if config.AppConfigFile == "" {
		return config.AppDumpsDir
	}

	f, err := os.ReadFile(config.AppConfigFile)
	if err != nil {
		slog.Error("Unable to read g1t config file", slogs.Error, err)
		return config.AppDumpsDir
	}

	var cfg config.Config
	if err := yaml.Unmarshal(f, &cfg); err != nil {
		slog.Error("Unable to unmarshal g1t config file", slogs.Error, err)
		return config.AppDumpsDir
	}
	if cfg.G1t == nil {
		return config.AppDumpsDir
	}

	return cfg.G1t.AppScreenDumpDir()
}
