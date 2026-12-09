// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"runtime/debug"
	"strings"
	"sync"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/slogs"
	"github.com/bmcszk/g1t/internal/view/cmd"
)

const (
	podCmd = "v1/pods"

	commitShortCmd = "commits"

	statusShortCmd = "status"

	branchesShortCmd = "branches"

	remotesShortCmd = "remotes"

	remoteBranchesShortCmd = "remote-branches"

	tagsShortCmd = "tags"

	diffShortCmd = "diff"

	stashesShortCmd = "stashes"

	reflogShortCmd = "reflog"

	treeShortCmd = "tree"

	blobShortCmd = "blob"

	blameShortCmd = "blame"

	worktreesShortCmd = "worktrees"

	aliasCmd resource.GVR = "aliases"

	// outsideRepoHome is where a bare start lands outside a repository: no git view can read anything there, and the
	// help screen still renders.
	outsideRepoHome = string(helpCmdName)

	friendlyNoRepoMsg = "not a git repository, showing help"

	// friendlyNoGitMsg names the more fundamental reason a session cannot read a repo: git itself is absent.
	friendlyNoGitMsg = "git binary not found in PATH, g1t needs git"
)

// gitCommand is one line of the static command table: an address and the words that reach it.
type gitCommand struct {
	gvr   resource.GVR
	names []string
}

var (
	customViewers MetaViewers
	contextRX     = regexp.MustCompile(`\s+@([\w-]+)`)
)

// Command represents a user command.
type Command struct {
	app   *App
	alias *dao.Alias
	mx    sync.Mutex
}

// NewCommand returns a new command.
func NewCommand(app *App) *Command {
	return &Command{
		app: app,
	}
}

// AliasesFor gather all known aliases for a given resource.
func (c *Command) AliasesFor(gvr resource.GVR) []string {
	if c.alias == nil {
		return nil
	}
	return c.alias.AliasesFor(string(gvr))
}

// gitCommands is the static command table: every git address with the words that reach it. The short forms stay clear
// of the aliases still shipped in aliases.yaml (dp, sec, jo, cr, crb, ro, np) and of the interpreter words. `rb` left
// that shipped list by the owner's order, so the remote-branches view answers to it here.
func gitCommands() []gitCommand {
	return []gitCommand{
		{gvr: commitCmd, names: []string{commitShortCmd, "c", "log"}},
		{gvr: statusCmd, names: []string{statusShortCmd, "st"}},
		{gvr: branchesCmd, names: []string{branchesShortCmd, "b"}},
		{gvr: remotesCmd, names: []string{remotesShortCmd}},
		{gvr: remoteBranchesCmd, names: []string{remoteBranchesShortCmd, "rb"}},
		{gvr: tagsCmd, names: []string{tagsShortCmd, "t"}},
		{gvr: stashesCmd, names: []string{stashesShortCmd, "s", "stash"}},
		{gvr: reflogCmd, names: []string{reflogShortCmd, "rl"}},
		{gvr: blameCmd, names: []string{blameShortCmd, "bm"}},
		{gvr: treeCmd, names: []string{treeShortCmd, "tr"}},
		{gvr: blobCmd, names: []string{blobShortCmd, "bl"}},
		{gvr: worktreesCmd, names: []string{worktreesShortCmd, "wt"}},
		{gvr: diffCmd, names: []string{diffShortCmd}},
		{gvr: pulseCmd, names: []string{"pulse", "pu"}},
	}
}

// Init initializes the command.
func (c *Command) Init(path string) error {
	c.alias = dao.NewAlias(nil)
	if err := c.alias.Load(path); err != nil {
		slog.Error("Load aliases failed", slogs.Error, err)
		return err
	}
	customViewers = loadCustomViewers()
	defineGitCommands(c.alias)
	c.mx.Lock()
	defer c.mx.Unlock()

	return c.alias.LoadFile(path)
}

// Reset resets Command and reload aliases.
func (c *Command) Reset(path string, nuke bool) error {
	c.mx.Lock()
	defer c.mx.Unlock()

	if c.alias == nil {
		return nil
	}

	if nuke {
		c.alias.Clear()
	}
	if err := c.alias.Load(path); err != nil {
		return err
	}
	defineGitCommands(c.alias)

	return nil
}

// defineGitCommands declares the static table, so a reload or a nuke brings it back with the files it reads.
func defineGitCommands(a *dao.Alias) {
	for _, c := range gitCommands() {
		a.Define(string(c.gvr), append([]string{string(c.gvr)}, c.names...)...)
	}
}

func (c *Command) contextCmd(p *cmd.Interpreter, pushCmd bool) error {
	ct, ok := p.ContextArg()
	if !ok {
		return fmt.Errorf("invalid command use `context xxx`")
	}

	if ct != "" {
		return c.app.switchContextByName(ct)
	}

	gvr, v, comd, err := c.viewMetaFor(p)
	if err != nil {
		return err
	}
	if comd != nil {
		p = comd
	}

	return c.exec(p, gvr, c.componentFor(gvr, ct, v), true, pushCmd)
}

func (*Command) namespaceCmd(p *cmd.Interpreter) bool {
	ns, ok := p.NSArg()
	if !ok {
		return false
	}

	if ns != "" {
		_ = p.Reset(podCmd, "")
		p.SwitchNS(ns)
	}

	return false
}

func (c *Command) aliasCmd(p *cmd.Interpreter, pushCmd bool) error {
	filter, _ := p.FilterArg()

	v := NewAlias(aliasCmd)
	v.SetFilter(filter, true)

	return c.exec(p, aliasCmd, v, false, pushCmd)
}

// xrayCmd opens the commit DAG, or one path's commit history when the argument names a tracked path.
func (c *Command) xrayCmd(p *cmd.Interpreter, pushCmd bool) error {
	if c.app.GitMissing() || c.app.RepoPath() == "" {
		return c.landOutsideARepo()
	}
	arg, ok := p.TopicArg()
	if !ok {
		arg = ""
	}
	v := NewXray(commitCmd)
	if arg != "" {
		v.SetInstance(arg)
	}

	return c.exec(p, commitCmd, v, false, pushCmd)
}

// Run execs the command by showing associated display.
func (c *Command) run(p *cmd.Interpreter, fqn string, clearStack, pushCmd bool) error {
	if c.specialCmd(p, pushCmd) {
		return nil
	}
	gvr, v, comd, err := c.viewMetaFor(p)
	if err != nil {
		return err
	}
	if comd != nil {
		p.Merge(comd)
	}

	if gvr.IsGit() {
		if c.app.GitMissing() || c.app.RepoPath() == "" {
			return c.landOutsideARepo()
		}
		fqn = gitInstance(p, fqn)
	} else if err := c.applyScope(p, gvr); err != nil {
		return err
	}

	co := c.componentFor(gvr, fqn, v)
	co.SetFilter("", true)
	co.SetLabelSelector(nil, true)
	applyArguments(p, co)

	return c.exec(p, gvr, co, clearStack, pushCmd)
}

// applyScope honors the context and namespace a k8s command names.
func (c *Command) applyScope(p *cmd.Interpreter, gvr resource.GVR) error {
	if err := c.switchContext(p); err != nil {
		return err
	}

	return c.switchNamespace(p, gvr)
}

// applyArguments ports the command line's filter, fuzzy filter and label selector onto the component.
func applyArguments(p *cmd.Interpreter, co ResourceViewer) {
	if f, ok := p.FilterArg(); ok {
		co.SetFilter(f, true)
	}
	if f, ok := p.FuzzyArg(); ok {
		co.SetFilter("-f "+f, true)
	}
	if sel, ok := p.LabelsSelector(); ok {
		co.SetLabelSelector(model.LabelQuery(sel), false)
	}
}

// gitInstance answers the instance a git command names in its one argument slot: a revision, or `<rev>:<path>`. A git
// address has no context and no namespace, so that slot is the only place an instance can arrive from.
func gitInstance(p *cmd.Interpreter, fqn string) string {
	if inst, ok := p.NSArg(); ok {
		return inst
	}

	return fqn
}

// switchContext honors the `@context` argument of a k8s command.
func (c *Command) switchContext(p *cmd.Interpreter) error {
	ctxName, ok := p.HasContext()
	if !ok {
		return nil
	}
	if ctxName != c.app.Config.ActiveContextName() {
		if err := c.app.Config.Save(true); err != nil {
			slog.Error("Config save failed during command exec", slogs.Error, err)
		} else {
			slog.Debug("Successfully saved config", slogs.Context, ctxName)
		}
	}

	return c.app.switchContext(p, false)
}

// switchNamespace honors the namespace argument of a k8s command and drops it for a cluster-scoped address.
func (c *Command) switchNamespace(p *cmd.Interpreter, gvr resource.GVR) error {
	ns := c.app.Config.ActiveNamespace()
	if cns, ok := p.NSArg(); ok {
		ns = cns
	}
	if !dao.MetaAccess.MetaFor(gvr).Namespaced {
		p.ClearNS()
		return nil
	}
	if err := c.app.switchNS(ns); err != nil {
		return err
	}
	p.SwitchNS(ns)

	return nil
}

// homeCmd picks the view a bare start lands on: the repository history when the session reads a repo, the help screen
// otherwise. A session that cannot read a repo never builds a git view.
func (c *Command) homeCmd() string {
	if c.app.GitMissing() || c.app.RepoPath() == "" {
		c.warnNoGitView()

		return outsideRepoHome
	}

	return commitShortCmd
}

// warnNoGitView flashes the one message a session that cannot read a repo gets. A missing git binary outranks a missing
// repository: no repo can be read without it, so the same landing names the more fundamental reason.
func (c *Command) warnNoGitView() {
	if c.app.GitMissing() {
		c.app.Flash().Warn(friendlyNoGitMsg)

		return
	}
	c.app.Flash().Warn(friendlyNoRepoMsg)
}

// landOutsideARepo shows that message and opens the help screen, so no git view loader resolves an empty worktree.
func (c *Command) landOutsideARepo() error {
	c.warnNoGitView()

	return c.app.inject(NewHelp(c.app), true)
}

// defaultCmd opens the session home view; being inside a repository is the one thing that outranks the
// configured view, so a bare start lands on the history rather than on a command this build cannot serve.
func (c *Command) defaultCmd(bool) error {
	defCmd := c.homeCmd()
	p := cmd.NewInterpreter(c.app.Config.ActiveView())
	if p.IsBlank() || defCmd == outsideRepoHome {
		return c.run(p.Reset(defCmd, ""), "", true, true)
	}

	if err := c.run(p, "", true, true); err != nil {
		slog.Error("Command exec failed. Using default command",
			slogs.Command, p.GetLine(),
			slogs.Error, err,
		)
		p = p.Reset(defCmd, "")
		return c.run(p, "", true, true)
	}

	return nil
}

func (c *Command) specialCmd(p *cmd.Interpreter, pushCmd bool) bool {
	switch {
	case p.IsCowCmd():
		c.cowSpecial(p)
	case p.IsBailCmd():
		c.app.BailOut(0)
	case p.IsHelpCmd():
		_ = c.app.helpCmd(nil)
	case p.IsAliasCmd():
		c.flashOnErr(c.aliasCmd(p, pushCmd))
	case p.IsXrayCmd():
		c.flashOnErr(c.xrayCmd(p, pushCmd))
	case p.IsContextCmd():
		c.flashOnErr(c.contextCmd(p, pushCmd))
	case p.IsNamespaceCmd():
		return c.namespaceCmd(p)
	case p.IsDirCmd():
		c.dirSpecial(p, pushCmd)
	default:
		return false
	}

	return true
}

// cowSpecial runs the cow command, or names its missing argument.
func (c *Command) cowSpecial(p *cmd.Interpreter) {
	msg, ok := p.CowArg()
	if !ok {
		c.app.Flash().Errf("Invalid command. Use `cow xxx`")

		return
	}
	c.app.cowCmd(msg)
}

// dirSpecial opens the directory the command names, or names the missing argument.
func (c *Command) dirSpecial(p *cmd.Interpreter, pushCmd bool) {
	a, ok := p.DirArg()
	if !ok {
		c.app.Flash().Errf("Invalid command. Use `dir xxx`")

		return
	}
	c.flashOnErr(c.app.dirCmd(a, pushCmd))
}

// flashOnErr shows the command's error on the flash, if it has one.
func (c *Command) flashOnErr(err error) {
	if err != nil {
		c.app.Flash().Err(err)
	}
}

func (c *Command) viewMetaFor(p *cmd.Interpreter) (resource.GVR, *MetaViewer, *cmd.Interpreter, error) {
	if c.alias == nil {
		return "", nil, nil, errors.New("no command registry available")
	}
	target, ok := c.alias.Resolve(p.Cmd())
	if !ok {
		return "", nil, nil, fmt.Errorf("`%s` command not found", p.Cmd())
	}
	gvr := resource.GVR(target)

	v := MetaViewer{
		viewerFn: NewBrowser,
	}
	if mv, ok := customViewers[gvr]; ok {
		v = mv
	}

	return gvr, &v, p, nil
}

func (*Command) componentFor(gvr resource.GVR, fqn string, v *MetaViewer) ResourceViewer {
	var view ResourceViewer
	if v.viewerFn != nil {
		view = v.viewerFn(gvr)
	} else {
		view = NewBrowser(gvr)
	}

	view.SetInstance(fqn)
	if v.enterFn != nil {
		view.GetTable().SetEnterFn(v.enterFn)
	}

	return view
}

func (c *Command) exec(p *cmd.Interpreter, gvr resource.GVR, comp model.Component, clearStack, pushCmd bool) (err error) {
	defer func() {
		if e := recover(); e != nil {
			slog.Error("Failure detected during command exec", slogs.Error, e)
			c.app.Content.Dump()
			slog.Debug("Dumping history buffer", slogs.CmdHist, c.app.cmdHistory.List())
			slog.Error("Dumping stack", slogs.Stack, string(debug.Stack()))

			ci := cmd.NewInterpreter(podCmd)
			currentCommand, ok := c.app.cmdHistory.Top()
			if ok {
				ci = ci.Reset(currentCommand, "")
			}
			err = c.run(ci, "", true, true)
		}
	}()

	if comp == nil {
		return fmt.Errorf("no component found for %s", gvr)
	}
	comp.SetCommand(p)

	if clearStack {
		v := contextRX.ReplaceAllString(p.GetLine(), "")
		c.app.Config.SetActiveView(v)
	}
	if err := c.app.inject(comp, clearStack); err != nil {
		return err
	}
	if pushCmd {
		c.app.cmdHistory.Push(p.GetLine())
	}
	slog.Debug("History (exec)", slogs.Stack, strings.Join(c.app.cmdHistory.List(), "|"))

	return
}
