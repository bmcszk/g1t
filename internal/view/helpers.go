// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/sahilm/fuzzy"

	"github.com/bmcszk/g1t/internal"
	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
)

func isBailoutEvt(evt *tcell.EventKey) bool {
	return evt.Name() == "Ctrl+C"
}

func aliases(m dao.ResourceMeta, aa []string) []string {
	ss := append([]string{}, aa...)
	ss = append(ss, m.Kind, string(m.GVR))

	return ss
}

var bracketRX = regexp.MustCompile(`\[(.+?)\[\]`)

func sanitizeEsc(s string) string {
	return bracketRX.ReplaceAllString(s, `[$1]`)
}

func cpCmd(flash *model.Flash, v *tview.TextView) func(*tcell.EventKey) *tcell.EventKey {
	return func(evt *tcell.EventKey) *tcell.EventKey {
		if err := clipboardWrite(sanitizeEsc(v.GetText(true))); err != nil {
			flash.Err(err)
			return evt
		}
		flash.Info("Content copied to clipboard...")

		return nil
	}
}

func parsePFAnn(s string) (port, lport string, ok bool) {
	tokens := strings.Split(s, ":")
	if len(tokens) != 2 {
		return
	}

	return tokens[0], tokens[1], true
}

func defaultEnv(path string, header model1.Header, row *model1.Row) Env {
	env := Env{}
	env["NAMESPACE"], env["NAME"] = dao.Namespaced(path)
	if row == nil {
		return env
	}
	for _, col := range header.ColumnNames(true) {
		idx, ok := header.IndexOf(col, true)
		if ok && idx < len(row.Fields) {
			env["COL-"+col] = row.Fields[idx]
		}
	}

	return env
}

func describeResource(app *App, _ ui.Tabular, _ resource.GVR, _ string) {
	v := newLiveView(app, "Describe")
	if err := app.inject(v, false); err != nil {
		app.Flash().Err(err)
	}
}

func extractApp(ctx context.Context) (*App, error) {
	app, ok := ctx.Value(internal.KeyApp).(*App)
	if !ok {
		return nil, errors.New("no application found in context")
	}

	return app, nil
}

// onEventLoop runs f on the event loop while the app runs, and inline before it, which is how the tests drive the views.
func onEventLoop(app *App, f func()) {
	if !app.IsRunning() {
		f()
		return
	}
	app.QueueUpdateDraw(f)
}

// worktreeOf resolves the repository root once per view, so a session started in a subdirectory still reads the whole
// repo. A path that already left the configured namespace is the cached answer.
func worktreeOf(path *string, loadPath string) (string, error) {
	if *path != loadPath {
		return *path, nil
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("worktree: %w", err)
	}
	repo, err := git.OpenWorktree(context.Background(), wd)
	if err != nil {
		return "", fmt.Errorf("worktree: %w", err)
	}
	*path = repo.Path

	return repo.Path, nil
}

// AsKey maps a string representation of a key to a tcell key.
func asKey(key string) (tcell.Key, error) {
	for k, v := range tcell.KeyNames {
		if key == v {
			return k, nil
		}
	}

	return 0, fmt.Errorf("invalid key specified: %q", key)
}

// FwFQN returns a fully qualified ns/name:container id.
func fwFQN(po, co string) string {
	return po + "|" + co
}

func isTCPPort(p string) bool {
	return !strings.Contains(p, "UDP")
}

func ensureDir(dir string) error {
	return os.MkdirAll(dir, 0o744)
}

// ContainerID computes container ID based on ns/po/co.
func containerID(path, co string) string {
	ns, n := dao.Namespaced(path)
	po := strings.Split(n, "-")[0]

	return ns + "/" + po + ":" + co
}

// UrlFor computes fq url for a given benchmark configuration.
func urlFor(cfg *config.BenchConfig, port string) string {
	host := "localhost"
	if cfg.HTTP.Host != "" {
		host = cfg.HTTP.Host
	}

	path := "/"
	if cfg.HTTP.Path != "" {
		path = cfg.HTTP.Path
	}

	return "http://" + host + ":" + port + path
}

func fqn(ns, n string) string {
	if ns == "" {
		return n
	}
	return ns + "/" + n
}

func matchTag(i int, s string) string {
	return `<<<"search_` + strconv.Itoa(i) + `">>>` + s + `<<<"">>>`
}

func linesWithRegions(lines []string, matches fuzzy.Matches) []string {
	ll := make([]string, len(lines))
	copy(ll, lines)
	offsetForLine := make(map[int]int)
	for i, m := range matches {
		for _, loc := range dao.ContinuousRanges(m.MatchedIndexes) {
			start, end := loc[0]+offsetForLine[m.Index], loc[1]+offsetForLine[m.Index]
			line := ll[m.Index]
			if end > len(line) {
				end = len(line)
			}
			regionStr := matchTag(i, line[start:end])
			ll[m.Index] = line[:start] + regionStr + line[end:]
			offsetForLine[m.Index] += len(regionStr) - (end - start)
		}
	}
	return ll
}
