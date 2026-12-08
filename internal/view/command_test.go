package view

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/config/data"
	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/view/cmd"
)

func Test_viewMetaFor(t *testing.T) {
	uu := map[string]struct {
		cmd string
		gvr string
		err string
	}{
		"empty": {
			err: "`` command not found",
		},

		"toast": {
			cmd: "v1/pd",
			err: "`v1/pd` command not found",
		},

		"gvr": {
			cmd: "v1/pods",
			gvr: "v1/pods",
		},

		"short-name": {
			cmd: "po",
			gvr: "v1/pods",
		},

		"custom-alias": {
			cmd: "pdl",
			gvr: "pod @fred 'app=blee' default",
		},
	}

	c := &Command{
		alias: &dao.Alias{
			Aliases: config.NewAliases(),
		},
	}
	c.alias.Define("v1/pods", "po", "pod", "pods", "v1/pods")
	c.alias.Define("pod default", "pd")
	c.alias.Define("pod @fred 'app=blee' default", "pdl")

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			// when
			gvr, _, _, err := c.viewMetaFor(cmd.NewInterpreter(u.cmd))

			// then
			if u.err != "" {
				assert.EqualError(t, err, u.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, resource.GVR(u.gvr), gvr)
		})
	}
}

func TestCommandAliases_ResolveEveryGitForm(t *testing.T) {
	// given
	a := newViewApp(t)

	// when/then every address reaches its view by its full address and by its short forms
	uu := map[string]string{
		"git/commits":     "git/commits",
		"commits":         "git/commits",
		"c":               "git/commits",
		"log":             "git/commits",
		"git/status":      "git/status",
		"status":          "git/status",
		"st":              "git/status",
		"git/branches":    "git/branches",
		"branches":        "git/branches",
		"b":               "git/branches",
		"remotes":         "git/remotes",
		"remote-branches": "git/remote-branches",
		"tags":            "git/tags",
		"t":               "git/tags",
		"stashes":         "git/stashes",
		"s":               "git/stashes",
		"stash":           "git/stashes",
		"reflog":          "git/reflog",
		"rl":              "git/reflog",
		"blame":           "git/blame",
		"bm":              "git/blame",
		"tree":            "git/tree",
		"tr":              "git/tree",
		"blob":            "git/blob",
		"bl":              "git/blob",
		"diff":            "git/diff",
		"git/worktrees":   "git/worktrees",
		"worktrees":       "git/worktrees",
		"wt":              "git/worktrees",
	}
	for name, want := range uu {
		got, ok := a.command.alias.Resolve(name)

		require.Truef(t, ok, "%s does not resolve", name)
		assert.Equal(t, want, got, name)
	}
}

// TestCommandAliases_RbNamesTheRemoteBranchesView pins the owner's order of 2026-12-07: `:rb` opens the
// upstream drill-in, not the k8s leftover that used to claim the key.
func TestCommandAliases_RbNamesTheRemoteBranchesView(t *testing.T) {
	// given a session that loaded the shipped alias file and the git command table
	a := newViewApp(t)

	// when
	target, ok := a.command.alias.Resolve("rb")

	// then
	require.True(t, ok, "rb does not resolve")
	assert.Equal(t, string(remoteBranchesCmd), target)
}

func TestCommandInit_SucceedsWithTheGitPathFactory(t *testing.T) {
	// given a session in a repository; the git path hands the DAO alias no cluster factory (nil)
	t.Chdir(buildCommitRepo(t, 1))
	a := newViewApp(t)

	// when
	err := a.command.Init(a.Config.ContextAliasesPath())

	// then
	require.NoError(t, err)
	target, ok := a.command.alias.Resolve(commitShortCmd)
	require.True(t, ok)
	assert.Equal(t, string(commitCmd), target)
}

func TestCommandRun_IgnoresAContextArgOnAGitAddress(t *testing.T) {
	// given
	t.Chdir(buildCommitRepo(t, 1))
	a := newViewApp(t)

	// when the command names a context the k8s engine would have switched to
	err := a.command.run(cmd.NewInterpreter(commitShortCmd+" @elsewhere"), "", true, true)

	// then the context slot is untouched and the view still opens
	require.NoError(t, err)
	assert.Empty(t, a.Config.ActiveContextName())
	require.NotNil(t, a.Content.Current())
	assert.Equal(t, string(commitCmd), a.Content.Current().Name())
}

func TestCommandRun_OpensAGitViewAtTheRequestedInstance(t *testing.T) {
	// given a repository whose second commit adds src/, so the first commit's tree differs from HEAD
	dir := buildTreeRepo(t)
	base := commitSHA(t, dir, "HEAD~1")
	t.Chdir(dir)
	a := newViewApp(t)

	// when the command carries the revision in the namespace slot
	require.NoError(t, a.command.run(cmd.NewInterpreter(treeShortCmd+" "+base), "", true, true))
	tree, ok := a.Content.Current().(*Tree)
	require.True(t, ok)

	// then the view opened at that revision, and the revision never reached the namespace slot
	assert.Equal(t, base, tree.GetTable().Extras)
	assert.Equal(t, []string{"README.md"}, treeColumn(tree, 0))
	assert.Equal(t, data.DefaultNamespace, a.Config.ActiveNamespace())
}
