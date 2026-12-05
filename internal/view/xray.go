// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
	"github.com/bmcszk/g1t/internal/view/cmd"
)

const (
	xrayTitle = "Xray"

	xrayGVR = resource.GVR("xray")
)

// Xray represents an xray tree view: the commit DAG, or one path's commit history when the view carries a path.
type Xray struct {
	*ui.Tree

	app      *App
	gvr      resource.GVR
	envFn    EnvFunc
	instance string
	enterFn  EnterFunc
}

// NewXray returns a new view.
func NewXray(gvr resource.GVR) ResourceViewer {
	return &Xray{
		gvr:  gvr,
		Tree: ui.NewTree(),
	}
}

// SetCommand sets the current command.
func (*Xray) SetCommand(*cmd.Interpreter) {}

// SetFilter sets the filter text.
func (*Xray) SetFilter(string, bool) {}

// SetLabelSelector sets the row matcher.
func (*Xray) SetLabelSelector(model.Matcher, bool) {}

// Init initializes the view.
func (x *Xray) Init(ctx context.Context) error {
	x.envFn = x.k9sEnv
	x.enterFn = enterCommitDiff

	if err := x.Tree.Init(ctx); err != nil {
		return err
	}
	var err error
	if x.app, err = extractApp(ctx); err != nil {
		return err
	}

	x.bindKeys()
	x.SetBackgroundColor(x.app.Styles.Xray().BgColor.Color())
	x.SetBorderColor(x.app.Styles.Xray().FgColor.Color())
	ui.FocusBorder(x, x, x.app.Styles.Frame().Border.FocusColor.Color())
	x.SetGraphicsColor(x.app.Styles.Xray().GraphicColor.Color())
	x.SetTitle(fmt.Sprintf(" %s-%s ", xrayTitle, x.gvr))
	x.SetRoot(tview.NewTreeNode(""))

	return nil
}

// InCmdMode checks if prompt is active.
func (*Xray) InCmdMode() bool {
	return false
}

// ExtraHints returns additional hints.
func (*Xray) ExtraHints() map[string]string {
	return nil
}

// SetInstance sets the path whose commit history the view lists, or nothing for the whole DAG.
func (x *Xray) SetInstance(instance string) {
	x.instance = instance
}

func (x *Xray) bindKeys() {
	x.Actions().Bulk(ui.KeyMap{
		tcell.KeyEscape: ui.NewKeyAction("Back", x.resetCmd, true),
		tcell.KeyEnter:  ui.NewKeyAction("View Commit", x.enterCmd, true),
		ui.KeyHelp:      ui.NewKeyAction("Help", x.app.helpCmd, true),
		ui.KeyY:         ui.NewKeyAction(yamlAction, x.viewCmd, true),
		ui.KeyD:         ui.NewKeyAction("Describe", x.describeCmd, true),
	})
}

func (x *Xray) k9sEnv() Env {
	return Env{
		"RESOURCE_NAME": string(x.gvr),
	}
}

func (x *Xray) resetCmd(evt *tcell.EventKey) *tcell.EventKey {
	if x.CmdBuff().IsActive() {
		x.CmdBuff().Reset()

		return nil
	}

	return x.app.PrevCmd(evt)
}

func (x *Xray) viewCmd(evt *tcell.EventKey) *tcell.EventKey {
	if x.app.inject(NewDetails(x.app, yamlAction, string(x.gvr), contentYAML, true).Update(""), false) != nil {
		return evt
	}

	return nil
}

func (x *Xray) describeCmd(_ *tcell.EventKey) *tcell.EventKey {
	if err := x.app.inject(NewDetails(x.app, "Describe", string(x.gvr), contentYAML, true).Update(""), false); err != nil {
		x.app.Flash().Err(err)
	}

	return nil
}

func (x *Xray) enterCmd(*tcell.EventKey) *tcell.EventKey {
	x.enter()

	return nil
}

// enter hands the selected commit to the drill seam; a node without a commit keeps the key.
func (x *Xray) enter() {
	node := x.GetCurrentNode()
	if node == nil {
		return
	}
	sha, ok := node.GetReference().(string)
	if !ok || sha == "" {
		return
	}
	if x.enterFn == nil {
		x.app.Flash().Warn("No commit view is wired up yet")

		return
	}
	x.enterFn(x.app, nil, commitCmd, sha)
}

// load paints the tree: the DAG of the whole history, or one path's commits when the view carries a path.
func (x *Xray) load() {
	rows, err := x.readCommits()
	if err != nil {
		x.app.Flash().Err(err)

		return
	}
	if x.instance != "" {
		x.show(xrayHistoryTree(x.instance, rows))

		return
	}
	dag, err := model.BuildDAG(rows)
	if err != nil {
		x.app.Flash().Err(err)

		return
	}
	x.show(xrayTree(&dag))
}

func (x *Xray) readCommits() ([]dao.CommitRow, error) {
	loader := dao.NewGitCommits(nil, commitCap)
	if x.instance != "" {
		rows, err := loader.ListPath(context.Background(), x.app.RepoPath(), x.instance)
		if err != nil {
			return nil, fmt.Errorf("read %s history: %w", x.instance, err)
		}

		return rows, nil
	}
	rows, err := loader.List(context.Background(), x.app.RepoPath())
	if err != nil {
		return nil, fmt.Errorf("read commit DAG: %w", err)
	}

	return commitRowsOf(rows)
}

func (x *Xray) show(root *tview.TreeNode) {
	x.SetRoot(root)
	x.SetCurrentNode(root)
}

// xrayTree renders one DAG node and the branches under it: the first-parent chain is open, and a merge keeps its
// second-parent branch folded until the reader expands it.
func xrayTree(node *model.XrayNode) *tview.TreeNode {
	tree := xrayCommitNode(node.SHA, node.Subject, len(node.Parents) > 1)
	for i := range node.Children {
		branch := xrayTree(&node.Children[i])
		branch.SetExpanded(i == 0)
		tree.AddChild(branch)
	}

	return tree
}

// xrayHistoryTree lists the commits that touched one path, newest first, flat.
func xrayHistoryTree(path string, rows []dao.CommitRow) *tview.TreeNode {
	root := tview.NewTreeNode(path)
	for _, row := range rows {
		root.AddChild(xrayCommitNode(row.SHA, row.Subject, len(row.Parents) > 1))
	}

	return root
}

// xrayCommitNode names one commit row and carries its revision as the node reference the drill seam reads.
func xrayCommitNode(sha, subject string, merge bool) *tview.TreeNode {
	node := tview.NewTreeNode(xrayCommitLabel(sha, subject, merge))
	node.SetReference(sha)

	return node
}

// xrayCommitLabel names one commit row: the short revision, its subject, and a merge marker where it has two parents.
func xrayCommitLabel(sha, subject string, merge bool) string {
	label := shortSHA(sha) + " " + subject
	if merge {
		label += " (merge)"
	}

	return label
}

// commitRowsOf narrows the loader rows to commit rows.
func commitRowsOf(rows []any) ([]dao.CommitRow, error) {
	commits := make([]dao.CommitRow, 0, len(rows))
	for _, row := range rows {
		commit, ok := row.(dao.CommitRow)
		if !ok {
			return nil, fmt.Errorf("expected dao.CommitRow, but got %T", row)
		}
		commits = append(commits, commit)
	}

	return commits, nil
}

// TreeNodeSelected is called when a tree node is selected.
func (*Xray) TreeNodeSelected() {}

// BufferCompleted indicates input was accepted.
func (*Xray) BufferCompleted(string, string) {}

// BufferChanged indicates the buffer was changed.
func (*Xray) BufferChanged(_, _ string) {}

// BufferActive indicates the buff activity changed.
func (x *Xray) BufferActive(state bool, k model.BufferKind) {
	x.app.BufferActive(state, k)
	if !state {
		x.app.SetFocus(x)
	}
}

// Start starts the view.
func (x *Xray) Start() {
	x.CmdBuff().AddListener(x)
	x.app.Styles.AddListener(x)
	x.load()
	x.app.SetFocus(x)
}

// Stop terminates the view.
func (x *Xray) Stop() {
	x.CmdBuff().RemoveListener(x)
	x.app.Styles.RemoveListener(x)
}

// AddBindKeysFn adds menu actions.
func (*Xray) AddBindKeysFn(BindKeysFunc) {}

// SetContextFn enhances the view context.
func (*Xray) SetContextFn(ContextFunc) {}

// GetContextFn returns the context enhancer.
func (*Xray) GetContextFn() ContextFunc { return nil }

// Name returns the component name.
func (*Xray) Name() string { return xrayTitle }

// GetTable returns the view table, which a tree view does not have.
func (*Xray) GetTable() *Table { return nil }

// GVR returns the resource descriptor.
func (x *Xray) GVR() resource.GVR { return x.gvr }

// App returns the app handle.
func (x *Xray) App() *App { return x.app }

// UpdateTitle updates the view title.
func (x *Xray) UpdateTitle() {
	x.SetTitle(fmt.Sprintf(" %s-%s ", xrayTitle, x.gvr))
}

// SetEnvFn sets the environment function.
func (*Xray) SetEnvFn(EnvFunc) {}

// Refresh re-reads the tree.
func (x *Xray) Refresh() {
	x.load()
}

// StylesChanged notifies the view the skin changed.
func (x *Xray) StylesChanged(s *config.Styles) {
	x.SetBackgroundColor(s.Xray().BgColor.Color())
	x.SetBorderColor(s.Xray().FgColor.Color())
	ui.FocusBorder(x, x, s.Frame().Border.FocusColor.Color())
	x.SetGraphicsColor(s.Xray().GraphicColor.Color())
}
