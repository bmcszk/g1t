// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"runtime/debug"
	"strings"
	"sync"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/git"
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

	tagsShortCmd = "tags"

	diffShortCmd = "diff"

	stashesShortCmd = "stashes"

	reflogShortCmd = "reflog"

	treeShortCmd = "tree"

	blobShortCmd = "blob"

	blameShortCmd = "blame"

	aliasCmd resource.GVR = "aliases"
)

var defaultView = podCmd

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

// Init initializes the command.
func (c *Command) Init(path string) error {
	c.alias = dao.NewAlias(nil)
	if err := c.alias.Load(path); err != nil {
		slog.Error("Load aliases failed", slogs.Error, err)
		return err
	}
	customViewers = loadCustomViewers()
	c.alias.Define(string(commitCmd), commitShortCmd)
	c.alias.Define(string(statusCmd), statusShortCmd)
	c.alias.Define(string(branchesCmd), branchesShortCmd)
	c.alias.Define(string(remotesCmd), remotesShortCmd)
	c.alias.Define(string(tagsCmd), tagsShortCmd)
	c.alias.Define(string(diffCmd), diffShortCmd)
	c.alias.Define(string(stashesCmd), stashesShortCmd)
	c.alias.Define(string(reflogCmd), reflogShortCmd)
	c.alias.Define(string(treeCmd), treeShortCmd)
	c.alias.Define(string(blobCmd), blobShortCmd)
	c.alias.Define(string(blameCmd), blameShortCmd)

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

	return nil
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

func (*Command) xrayCmd(*cmd.Interpreter, bool) error {
	return errors.New("xray is not available yet")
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

	if ctxName, ok := p.HasContext(); ok {
		if ctxName != c.app.Config.ActiveContextName() {
			if err := c.app.Config.Save(true); err != nil {
				slog.Error("Config save failed during command exec", slogs.Error, err)
			} else {
				slog.Debug("Successfully saved config", slogs.Context, ctxName)
			}
		}
		if err := c.app.switchContext(p, false); err != nil {
			return err
		}
	}

	ns := c.app.Config.ActiveNamespace()
	if cns, ok := p.NSArg(); ok {
		ns = cns
	}
	if dao.MetaAccess.MetaFor(gvr).Namespaced {
		if err := c.app.switchNS(ns); err != nil {
			return err
		}
		p.SwitchNS(ns)
	} else {
		p.ClearNS()
	}

	co := c.componentFor(gvr, fqn, v)
	co.SetFilter("", true)
	co.SetLabelSelector(nil, true)
	if f, ok := p.FilterArg(); ok {
		co.SetFilter(f, true)
	}
	if f, ok := p.FuzzyArg(); ok {
		co.SetFilter("-f "+f, true)
	}
	if sel, ok := p.LabelsSelector(); ok {
		co.SetLabelSelector(model.LabelQuery(sel), false)
	}

	return c.exec(p, gvr, co, clearStack, pushCmd)
}

// homeCmd picks the view a bare start lands on: the repository history when the session sits in a repo, the
// configured context view otherwise.
func (*Command) homeCmd() string {
	wd, err := os.Getwd()
	if err != nil {
		return defaultView
	}
	if _, err := git.OpenWorktree(context.Background(), wd); err != nil {
		return defaultView
	}

	return commitShortCmd
}

// defaultCmd opens the session home view; being inside a repository is the one thing that outranks the
// configured view, so a bare start lands on the history rather than on a command this build cannot serve.
func (c *Command) defaultCmd(bool) error {
	defCmd := c.homeCmd()
	p := cmd.NewInterpreter(c.app.Config.ActiveView())
	if p.IsBlank() {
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
		if msg, ok := p.CowArg(); !ok {
			c.app.Flash().Errf("Invalid command. Use `cow xxx`")
		} else {
			c.app.cowCmd(msg)
		}
	case p.IsBailCmd():
		c.app.BailOut(0)
	case p.IsHelpCmd():
		_ = c.app.helpCmd(nil)
	case p.IsAliasCmd():
		if err := c.aliasCmd(p, pushCmd); err != nil {
			c.app.Flash().Err(err)
		}
	case p.IsXrayCmd():
		if err := c.xrayCmd(p, pushCmd); err != nil {
			c.app.Flash().Err(err)
		}
	case p.IsContextCmd():
		if err := c.contextCmd(p, pushCmd); err != nil {
			c.app.Flash().Err(err)
		}
	case p.IsNamespaceCmd():
		return c.namespaceCmd(p)
	case p.IsDirCmd():
		if a, ok := p.DirArg(); !ok {
			c.app.Flash().Errf("Invalid command. Use `dir xxx`")
		} else if err := c.app.dirCmd(a, pushCmd); err != nil {
			c.app.Flash().Err(err)
		}
	default:
		return false
	}

	return true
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
