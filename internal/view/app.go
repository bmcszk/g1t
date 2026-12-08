// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"os/signal"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/bmcszk/g1t/internal"
	"github.com/bmcszk/g1t/internal/config"
	cfgdata "github.com/bmcszk/g1t/internal/config/data"
	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitops"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/slogs"
	"github.com/bmcszk/g1t/internal/ui"
	"github.com/bmcszk/g1t/internal/ui/dialog"
	"github.com/bmcszk/g1t/internal/view/cmd"
)

// ExitStatus indicates UI exit conditions.
var ExitStatus = ""

const splashDelay = 1 * time.Second

// App represents an application view.
type App struct {
	version string
	*ui.App
	Content       *PageStack
	command       *Command
	cancelFn      context.CancelFunc
	cmdHistory    *model.History
	filterHistory *model.History
	showHeader    bool
	showLogo      bool
	showCrumbs    bool
	repoPath      string
	repoMx        sync.Mutex
	catalog       *git.Catalog
	catalogMx     sync.Mutex
	cherryClip    []string
	history       *gitops.History
	historyMx     sync.Mutex
	gitBinary     string
	gitMissing    bool
}

// historyStep is one undo or redo call on the session's history.
type historyStep func(*gitops.History, context.Context) (gitops.Step, error)

// reloader re-reads a view's rows; an app-level operation moves the repository under whichever view is on top.
type reloader interface {
	reloadRows()
}

// NewApp returns an app instance.
func NewApp(cfg *config.Config) *App {
	a := App{
		App:           ui.NewApp(cfg, cfg.G1t.ActiveContextName()),
		cmdHistory:    model.NewHistory(model.MaxHistory),
		filterHistory: model.NewHistory(model.MaxHistory),
		Content:       NewPageStack(),
		gitBinary:     git.DefaultBinary,
	}
	a.ReloadStyles()

	a.Views()["statusIndicator"] = ui.NewStatusIndicator(a.App, a.Styles)

	return &a
}

// CherryClip returns the commits copied for a cherry-pick. The clipboard lives on the app because every visit to a
// view builds a fresh instance, and the copy and the paste usually happen on two different branches.
func (a *App) CherryClip() []string {
	return a.cherryClip
}

// SetCherryClip replaces the cherry-pick clipboard.
func (a *App) SetCherryClip(shas []string) {
	a.cherryClip = shas
}

// UndoHistory returns the session's undo history, opening it on first use. It lives on the app, not on a view, so z can
// take back what any view recorded.
func (a *App) UndoHistory() (*gitops.History, error) {
	a.historyMx.Lock()
	defer a.historyMx.Unlock()

	if a.history != nil {
		return a.history, nil
	}
	root := a.RepoPath()
	if root == "" {
		return nil, fmt.Errorf("undo history: no repository open")
	}
	a.history = gitops.NewHistory(git.Repo{Path: root})

	return a.history, nil
}

// ReloadStyles reloads skin file.
func (a *App) ReloadStyles() {
	a.RefreshStyles(a)
}

// ConfigChanged re-reads the configuration files the session holds open, so an edited alias table reaches the command
// port without a restart.
func (a *App) ConfigChanged() {
	if a.command == nil {
		return
	}
	if err := a.command.Reset(a.Config.ContextAliasesPath(), true); err != nil {
		slog.Error("Alias reload failed", slogs.Error, err)
		a.Flash().Warn("Alias reload failed. Check g1t logs!")
	}
}

// Repo returns the backing store handle.
func (*App) Repo() dao.Repo {
	return dao.NullRepo{}
}

// switchContextByName activates a context by name.
func (a *App) switchContextByName(name string) error {
	return a.switchContext(cmd.NewInterpreter("ctx @"+name), true)
}

// ConOK checks the backing store is ready, returns false otherwise.
func (*App) ConOK() bool {
	return true
}

// Init initializes the application.
func (a *App) Init(version string, _ int) error {
	a.version = model.NormalizeVersion(version)
	a.resolveGitBinary()

	ctx := context.WithValue(context.Background(), internal.KeyApp, a)
	if err := a.Content.Init(ctx); err != nil {
		return err
	}
	a.Content.AddListener(a.Crumbs())
	a.Content.AddListener(a.Menu())

	a.App.Init()
	a.SetInputCapture(a.keyboard)
	a.bindKeys()

	a.command = NewCommand(a)
	if err := a.command.Init(a.Config.ContextAliasesPath()); err != nil {
		return err
	}
	a.CmdBuff().SetSuggestionFn(a.suggestCommand())

	a.layout(ctx)
	a.initSignals()
	a.ReloadStyles()

	return nil
}

func (a *App) layout(ctx context.Context) {
	flash := ui.NewFlash(a.App)
	go flash.Watch(ctx, a.Flash().Channel())

	main := ui.NewFlex()
	main.SetDirection(tview.FlexRow)
	main.AddItem(a.statusIndicator(), 1, 1, false)
	main.AddItem(a.Content, 0, 10, true)
	if !a.Config.G1t.IsCrumbsless() {
		main.AddItem(a.Crumbs(), 1, 1, false)
	}
	main.AddItem(flash, 1, 1, false)

	a.Main.AddPage("main", main, true, false)
	a.toggleHeader(!a.Config.G1t.IsHeadless(), !a.Config.G1t.IsLogoless())
	if !a.Config.G1t.IsSplashless() {
		a.Main.AddPage("splash", ui.NewSplash(a.Styles, a.version), true, true)
	}
}

func (*App) initSignals() {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGHUP)

	go func(sig chan os.Signal) {
		<-sig
		os.Exit(0)
	}(sig)
}

func (a *App) suggestCommand() model.SuggestionFunc {
	return func(s string) (entries sort.StringSlice) {
		if s == "" {
			if a.cmdHistory.Empty() {
				return
			}
			return a.cmdHistory.List()
		}

		ls := strings.ToLower(s)
		for alias := range maps.Keys(a.command.alias.Alias) {
			if suggest, ok := cmd.ShouldAddSuggest(ls, alias); ok {
				entries = append(entries, suggest)
			}
		}
		entries = append(entries, a.suggestInstance(s)...)
		if len(entries) == 0 {
			return nil
		}
		entries.Sort()
		return
	}
}

// suggestInstance completes the argument slot of a git command from the repository's own names: the revisions a view
// opens at, and the `<rev>:<path>` instances the file views take. k8s completed namespaces and contexts here; a git
// address has neither. The catalog is read once per repository, so a keystroke never shells out.
func (a *App) suggestInstance(line string) []string {
	p := cmd.NewInterpreter(line)
	if p.IsDirCmd() {
		return suggestRepo(a.RepoPath(), line)
	}
	target, ok := a.command.alias.Resolve(p.Cmd())
	if !ok || !resource.GVR(target).IsGit() {
		return nil
	}
	catalog, err := a.instanceCatalog()
	if err != nil {
		return nil
	}
	arg := p.Args()
	if i := strings.IndexRune(arg, ' '); i >= 0 {
		arg = strings.TrimSpace(arg[i:])
	}

	suggests := make([]string, 0, len(catalog.Instances(target)))
	for _, instance := range catalog.Instances(target) {
		if suggest, ok := cmd.ShouldAddSuggest(arg, instance); ok && suggest != "" {
			suggests = append(suggests, suggest)
		}
	}

	return suggests
}

// suggestRepo completes the repo switcher; v1 serves the session's repository only, so that is the one candidate.
func suggestRepo(root, line string) []string {
	p := cmd.NewInterpreter(line)
	arg, ok := p.DirArg()
	if !ok || root == "" {
		return nil
	}
	if suggest, ok := cmd.ShouldAddSuggest(arg, root); ok {
		return []string{suggest}
	}

	return nil
}

// instanceCatalog answers the repository's addressable names, loading them on first use.
func (a *App) instanceCatalog() (git.Catalog, error) {
	a.catalogMx.Lock()
	defer a.catalogMx.Unlock()

	if a.catalog != nil {
		return *a.catalog, nil
	}
	repo, err := a.worktree()
	if err != nil {
		return git.Catalog{}, err
	}
	catalog, err := git.LoadCatalog(context.Background(), repo)
	if err != nil {
		return git.Catalog{}, err
	}
	a.catalog = &catalog

	return catalog, nil
}

// worktree resolves the repository the session reads from: the picked directory, else the working directory.
func (a *App) worktree() (git.Repo, error) {
	a.repoMx.Lock()
	defer a.repoMx.Unlock()

	return a.worktreeLocked()
}

func (a *App) worktreeLocked() (git.Repo, error) {
	if a.repoPath != "" {
		return git.OpenWorktree(context.Background(), a.repoPath)
	}
	wd, err := os.Getwd()
	if err != nil {
		return git.Repo{}, err
	}

	return git.OpenWorktree(context.Background(), wd)
}

// RepoPath answers the repository root every git view reads from; it is the worktree path the seams take, and the
// resolver below is where the session's repo choice lands.
func (a *App) RepoPath() string {
	a.repoMx.Lock()
	defer a.repoMx.Unlock()

	repo, err := a.worktreeLocked()
	if err != nil {
		return ""
	}
	a.repoPath = repo.Path

	return repo.Path
}

// switchRepo points the session at another worktree and forgets the names cached for the old one.
func (a *App) switchRepo(path string) error {
	repo, err := git.OpenWorktree(context.Background(), path)
	if err != nil {
		return err
	}
	a.repoMx.Lock()
	a.repoPath = repo.Path
	a.repoMx.Unlock()
	a.forgetRepoFacts()
	if a.Config != nil {
		if err := a.Config.LoadRepoOverride(repo.Path); err != nil {
			slog.Warn("Repo config load failed", slogs.Path, repo.Path, slogs.Error, err)
		}
	}

	return nil
}

// forgetRepoFacts drops what was read from the previous worktree.
func (a *App) forgetRepoFacts() {
	a.catalogMx.Lock()
	a.catalog = nil
	a.catalogMx.Unlock()
	a.historyMx.Lock()
	a.history = nil
	a.historyMx.Unlock()
}

func (a *App) keyboard(evt *tcell.EventKey) *tcell.EventKey {
	k, ok := a.HasAction(ui.AsKey(evt))
	if !ok || a.Content.IsTopDialog() {
		return evt
	}
	if a.viewClaims(evt) {
		return evt
	}

	return k.Action(evt)
}

// viewClaims reports whether the active view binds the key itself: a shared app shortcut yields to a view that has a
// key of its own on the same stroke, which is how the diff view keeps `[` and `]` for its context knob.
func (a *App) viewClaims(evt *tcell.EventKey) bool {
	view, ok := a.Content.Current().(TableViewer)
	if !ok {
		return false
	}
	app, hasApp := a.HasAction(ui.AsKey(evt))
	if !hasApp || !app.Opts.Shared {
		return false
	}
	own, hasOwn := view.GetTable().Actions().Get(ui.AsKey(evt))

	return hasOwn && !own.Opts.Shared
}

func (a *App) bindKeys() {
	a.AddActions(ui.NewKeyActionsFromMap(ui.KeyMap{
		ui.KeyCtrlE:        ui.NewSharedKeyAction("ToggleHeader", a.toggleHeaderCmd, false),
		ui.KeyCtrlG:        ui.NewSharedKeyAction("ToggleCrumbs", a.toggleCrumbsCmd, false),
		ui.KeyHelp:         ui.NewSharedKeyAction("Help", a.helpCmd, false),
		ui.KeyLeftBracket:  ui.NewSharedKeyAction("Go Back", a.previousCommand, false),
		ui.KeyRightBracket: ui.NewSharedKeyAction("Go Forward", a.nextCommand, false),
		ui.KeyDash:         ui.NewSharedKeyAction("Last View", a.lastCommand, false),
		ui.KeyCtrlA:        ui.NewSharedKeyAction("Aliases", a.aliasCmd, false),
		ui.KeyZ:            ui.NewSharedKeyAction("Undo", a.undoCmd, true),
		ui.KeyShiftZ:       ui.NewSharedKeyAction("Redo", a.redoCmd, true),
		tcell.KeyEnter:     ui.NewKeyAction("Goto", a.gotoCmd, false),
		ui.KeyCtrlC:        ui.NewKeyAction("Quit", a.quitCmd, false),
	}))
}

func (a *App) undoCmd(evt *tcell.EventKey) *tcell.EventKey {
	return a.rewind(evt, "undid", "cannot undo", (*gitops.History).Undo)
}

func (a *App) redoCmd(evt *tcell.EventKey) *tcell.EventKey {
	return a.rewind(evt, "redid", "cannot redo", (*gitops.History).Redo)
}

// rewind takes one step through the session's own operations, off the event loop as every write does, and reports what
// it did. A text input keeps the keystroke only while it holds the focus: the status view parks the last commit subject
// in the buffer without focusing it, and z after a commit has to reach the history.
func (a *App) rewind(evt *tcell.EventKey, done, failed string, step historyStep) *tcell.EventKey {
	if a.Prompt().InCmdMode() && a.Prompt().HasFocus() {
		return evt
	}
	work := func() {
		result, err := a.applyStep(step)
		onEventLoop(a, func() {
			a.flashStep(done, failed, result, err)
			a.reloadTop()
		})
	}
	if a.IsRunning() {
		go work()

		return nil
	}
	work()

	return nil
}

func (a *App) applyStep(step historyStep) (gitops.Step, error) {
	history, err := a.UndoHistory()
	if err != nil {
		return gitops.Step{}, err
	}

	return step(history, context.Background())
}

// flashStep names the operation the step moved or the reason the repository stayed where it was. A step that did not
// happen is an error, not a warning: the user pressed the undo key and it was refused.
func (a *App) flashStep(done, failed string, step gitops.Step, err error) {
	switch {
	case errors.Is(err, gitops.ErrHeadMoved):
		a.Flash().Errf("%s: the state has moved since", failed)
	case err != nil:
		a.Flash().Err(err)
	default:
		a.Flash().Infof("%s %s, HEAD now %q", done, step.Kind, step.Subject)
	}
}

// reloadTop re-reads the rows of the view on top, which a history step leaves stale.
func (a *App) reloadTop() {
	if top, ok := a.Content.Top().(reloader); ok {
		top.reloadRows()
	}
}

// ActiveView returns the currently active view.
func (a *App) ActiveView() model.Component {
	return a.Content.GetPage("main").(model.Component)
}

func (a *App) toggleHeader(header, logo bool) {
	a.showHeader, a.showLogo = header, logo
	flex, ok := a.Main.GetPage("main").(*ui.Flex)
	if !ok {
		slog.Error("Expecting flex view main panel. Exiting!")
		os.Exit(1)
	}
	if a.showHeader {
		flex.RemoveItemAtIndex(0)
		flex.AddItemAtIndex(0, a.buildHeader(), ui.LogoBandHeight, 1, false)
	} else {
		flex.RemoveItemAtIndex(0)
		flex.AddItemAtIndex(0, a.statusIndicator(), 1, 1, false)
	}
}

func (a *App) toggleCrumbs(flag bool) {
	a.showCrumbs = flag
	flex, ok := a.Main.GetPage("main").(*ui.Flex)
	if !ok {
		slog.Error("Expecting valid flex view main panel. Exiting!")
		os.Exit(1)
	}
	if a.showCrumbs {
		if _, ok := flex.ItemAt(2).(*ui.Crumbs); !ok {
			flex.AddItemAtIndex(2, a.Crumbs(), 1, 1, false)
		}
	} else {
		flex.RemoveItemAtIndex(2)
	}
}

func (a *App) buildHeader() tview.Primitive {
	header := tview.NewFlex()
	header.SetBackgroundColor(a.Styles.BgColor())
	header.SetDirection(tview.FlexColumn)
	if !a.showHeader {
		return header
	}

	header.AddItem(a.Menu(), 0, 1, false)
	if a.showLogo {
		header.AddItem(a.Logo(), ui.LogoWidth, 0, false)
	}
	return header
}

// Halt stop the application event loop.
func (a *App) Halt() {
	if a.cancelFn != nil {
		a.cancelFn()
		a.cancelFn = nil
	}
}

// Resume restarts the app event loop.
func (a *App) Resume() {
	var ctx context.Context
	ctx, a.cancelFn = context.WithCancel(context.Background())

	if a.Config.G1t.UI.Reactive {
		if err := a.ConfigWatcher(ctx, a); err != nil {
			slog.Warn("ConfigWatcher failed", slogs.Error, err)
		}
		if err := a.SkinsDirWatcher(ctx, a); err != nil {
			slog.Warn("SkinsWatcher failed", slogs.Error, err)
		}
		if err := a.CustomViewsWatcher(ctx, a); err != nil {
			slog.Warn("CustomView watcher failed", slogs.Error, err)
		}
		if err := a.CustomJumpsWatcher(ctx, a); err != nil {
			slog.Warn("CustomJumps watcher failed", slogs.Error, err)
		}
	}
}

func (a *App) switchNS(ns string) error {
	if a.Config.ActiveNamespace() == ns {
		return nil
	}
	if ns == cfgdata.ClusterScope {
		ns = cfgdata.BlankNamespace
	}

	return a.Config.SetActiveNamespace(ns)
}

func (a *App) switchContext(ci *cmd.Interpreter, force bool) error {
	contextName, ok := ci.HasContext()
	if (!ok || a.Config.ActiveContextName() == contextName) && !force {
		return nil
	}
	a.Halt()
	defer a.Resume()
	{
		a.Config.Reset()
		ct, err := a.Config.ActivateContext(contextName)
		if err != nil {
			return err
		}
		if cns, ok := ci.NSArg(); ok {
			ct.Namespace.Active = cns
		}
		p := cmd.NewInterpreter(a.Config.ActiveView())
		p.ResetContextArg()
		ns := a.Config.ActiveNamespace()
		a.Flash().Infof("Using %q namespace", ns)

		if err := a.Config.Save(true); err != nil {
			slog.Error("Fail to save config to disk", slogs.Subsys, "config", slogs.Error, err)
		}

		if err := a.command.Reset(a.Config.ContextAliasesPath(), true); err != nil {
			return err
		}

		slog.Debug("Switching Context",
			slogs.Context, contextName,
			slogs.Namespace, ns,
			slogs.View, a.Config.ActiveView(),
		)
		a.Flash().Infof("Switching context to %q::%q", contextName, ns)
		a.ReloadStyles()
		a.gotoResource(a.Config.ActiveView(), "", true, true)
	}

	return nil
}

// BailOut exists the application.
func (a *App) BailOut(exitCode int) {
	defer func() {
		if err := recover(); err != nil {
			slog.Error("Bailout failed", slogs.Error, err)
		}
	}()

	a.App.BailOut(exitCode)
}

// Run starts the application loop.
func (a *App) Run() error {
	a.Resume()

	go func() {
		if !a.Config.G1t.IsSplashless() {
			<-time.After(splashDelay)
		}
		a.QueueUpdateDraw(func() {
			a.Main.SwitchToPage("main")
			// if command bar is already active, focus it
			if a.CmdBuff().IsActive() {
				a.SetFocus(a.Prompt())
			}
		})
	}()

	if err := a.command.defaultCmd(true); err != nil {
		return err
	}
	a.SetRunning(true)
	if err := a.Application.Run(); err != nil {
		return err
	}

	return nil
}

// Status reports a new app status for display.
func (a *App) Status(l model.FlashLevel, msg string) {
	a.QueueUpdateDraw(func() {
		if a.showHeader {
			a.setLogo(l, msg)
		} else {
			a.setIndicator(l, msg)
		}
	})
}

// IsBenchmarking check if benchmarks are active.
func (a *App) IsBenchmarking() bool {
	return a.Logo().IsBenchmarking()
}

// ClearStatus reset logo back to normal.
func (a *App) ClearStatus(flash bool) {
	a.QueueUpdate(func() {
		a.Logo().Reset()
		if flash {
			a.Flash().Clear()
		}
	})
}

func (a *App) setLogo(l model.FlashLevel, msg string) {
	switch l {
	case model.FlashErr:
		a.Logo().Err(msg)
	case model.FlashWarn:
		a.Logo().Warn(msg)
	case model.FlashInfo:
		a.Logo().Info(msg)
	default:
		a.Logo().Reset()
	}
}

func (a *App) setIndicator(l model.FlashLevel, msg string) {
	switch l {
	case model.FlashErr:
		a.statusIndicator().Err(msg)
	case model.FlashWarn:
		a.statusIndicator().Warn(msg)
	case model.FlashInfo:
		a.statusIndicator().Info(msg)
	default:
		a.statusIndicator().Reset()
	}
}

// PrevCmd pops the command stack.
func (a *App) PrevCmd(*tcell.EventKey) *tcell.EventKey {
	if !a.Content.IsLast() {
		a.Content.Pop()
	}

	return nil
}

func (a *App) toggleHeaderCmd(evt *tcell.EventKey) *tcell.EventKey {
	if a.Prompt().InCmdMode() {
		return evt
	}

	a.QueueUpdateDraw(func() {
		a.showHeader = !a.showHeader
		a.toggleHeader(a.showHeader, a.showLogo)
	})

	return nil
}

func (a *App) toggleCrumbsCmd(evt *tcell.EventKey) *tcell.EventKey {
	if a.Prompt().InCmdMode() {
		return evt
	}

	a.QueueUpdateDraw(func() {
		a.showCrumbs = !a.showCrumbs
		a.toggleCrumbs(a.showCrumbs)
	})

	return nil
}

func (a *App) gotoCmd(evt *tcell.EventKey) *tcell.EventKey {
	if a.CmdBuff().IsActive() && !a.CmdBuff().Empty() {
		a.gotoResource(a.GetCmd(), "", true, true)
		a.ResetCmd()
		return nil
	}

	return evt
}

func (a *App) cowCmd(msg string) {
	d := a.Styles.Dialog()
	dialog.ShowError(&d, a.Content.Pages, msg)
}

// dirCmd is the repository switcher: a directory inside a worktree points the session at that repo and opens its
// history, anything else still browses the directory.
func (a *App) dirCmd(path string, pushCmd bool) error {
	slog.Debug("Exec Dir command", slogs.Path, path)
	_, err := os.Stat(path)
	if err != nil {
		return err
	}
	if path == "." {
		dir, err := os.Getwd()
		if err == nil {
			path = dir
		}
	}
	if pushCmd {
		a.cmdHistory.Push("dir " + path)
	}
	if _, err := a.worktreeOfDir(path); err == nil {
		if err := a.switchRepo(path); err != nil {
			return err
		}
		a.Flash().Infof("Reading repository %q", a.RepoPath())

		return a.gotoHome()
	}

	return a.inject(NewDir(path), true)
}

func (*App) worktreeOfDir(path string) (git.Repo, error) {
	return git.OpenWorktree(context.Background(), path)
}

// gotoHome opens the session home view in the repository the session now reads.
func (a *App) gotoHome() error {
	return a.command.defaultCmd(true)
}

func (a *App) quitCmd(evt *tcell.EventKey) *tcell.EventKey {
	noExit := a.Config.G1t.NoExitOnCtrlC
	if a.InCmdMode() {
		if isBailoutEvt(evt) && noExit {
			return nil
		}
		return evt
	}

	if !noExit {
		a.BailOut(0)
	}

	return nil
}

func (a *App) helpCmd(evt *tcell.EventKey) *tcell.EventKey {
	if evt != nil && evt.Rune() == '?' && a.Prompt().InCmdMode() {
		return evt
	}

	top := a.Content.Top()
	if top != nil && top.Name() == "help" {
		a.Content.Pop()
		return nil
	}

	if err := a.inject(NewHelp(a), false); err != nil {
		a.Flash().Err(err)
	}

	a.Prompt().Deactivate()
	return nil
}

// previousCommand returns to the command prior to the current one in the history
func (a *App) previousCommand(evt *tcell.EventKey) *tcell.EventKey {
	if evt != nil && evt.Rune() == rune(ui.KeyLeftBracket) && a.Prompt().InCmdMode() {
		return evt
	}
	c, ok := a.cmdHistory.Back()
	if !ok {
		a.App.Flash().Warn("Can't go back any further")
		return evt
	}
	a.gotoResource(c, "", true, false)
	return nil
}

// nextCommand returns to the command subsequent to the current one in the history
func (a *App) nextCommand(evt *tcell.EventKey) *tcell.EventKey {
	if evt != nil && evt.Rune() == rune(ui.KeyRightBracket) && a.Prompt().InCmdMode() {
		return evt
	}
	c, ok := a.cmdHistory.Forward()
	if !ok {
		a.App.Flash().Warn("Can't go forward any further")
		return evt
	}
	// We go to the resource before updating the history so that
	// gotoResource doesn't add this command to the history
	a.gotoResource(c, "", true, false)
	return nil
}

// lastCommand switches between the last command and the current one a la `cd -`
func (a *App) lastCommand(evt *tcell.EventKey) *tcell.EventKey {
	if evt != nil && evt.Rune() == ui.KeyDash && a.Prompt().InCmdMode() {
		return evt
	}
	c, ok := a.cmdHistory.Top()
	if !ok {
		a.App.Flash().Warn("No previous view to switch to")
		return evt
	}
	a.gotoResource(c, "", true, false)

	return nil
}

func (a *App) aliasCmd(*tcell.EventKey) *tcell.EventKey {
	if a.Content.Top() != nil && a.Content.Top().Name() == aliasTitle {
		a.Content.Pop()
		return nil
	}

	if err := a.inject(NewAlias("aliases"), false); err != nil {
		a.Flash().Err(err)
	}

	return nil
}

func (a *App) gotoResource(c, path string, clearStack, pushCmd bool) {
	err := a.command.run(cmd.NewInterpreter(c), path, clearStack, pushCmd)
	if err != nil {
		d := a.Styles.Dialog()
		dialog.ShowError(&d, a.Content.Pages, err.Error())
	}
}

func (a *App) inject(c model.Component, clearStack bool) error {
	ctx := context.WithValue(context.Background(), internal.KeyApp, a)
	if err := c.Init(ctx); err != nil {
		slog.Error("Component init failed",
			slogs.Error, err,
			slogs.CompName, c.Name(),
		)
		return err
	}
	if clearStack {
		a.Content.Clear()
	}
	a.Content.Push(c)

	return nil
}

func (a *App) statusIndicator() *ui.StatusIndicator {
	return a.Views()["statusIndicator"].(*ui.StatusIndicator)
}

// SetGitBinary names the git executable the boot resolves; a session keeps the one name it was booted with.
func (a *App) SetGitBinary(name string) {
	a.gitBinary = name
}

// GitMissing reports a boot that found no git executable: nothing git can run, so the session shows help.
func (a *App) GitMissing() bool {
	return a.gitMissing
}

// resolveGitBinary asks PATH for the session's git executable once, before any view can invoke it.
func (a *App) resolveGitBinary() {
	_, err := git.ResolveBinary(a.gitBinary)
	a.gitMissing = err != nil
	if err != nil {
		slog.Warn("No git binary to run", slogs.Error, err)
	}
}
