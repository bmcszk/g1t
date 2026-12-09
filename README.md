# g1t

[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/bmcszk/g1t/badge)](https://api.scorecard.dev/projects/github.com/bmcszk/g1t)
[![g1t Test](https://github.com/bmcszk/g1t/actions/workflows/test.yml/badge.svg)](https://github.com/bmcszk/g1t/actions/workflows/test.yml)
[![g1t Lint](https://github.com/bmcszk/g1t/actions/workflows/lint.yml/badge.svg)](https://github.com/bmcszk/g1t/actions/workflows/lint.yml)
[![Go Reference](https://pkg.go.dev/badge.svg)](https://pkg.go.dev/github.com/bmcszk/g1t)
[![License: Apache 2.0](https://img.shields.io/badge/license-Apache_2.0-blue.svg)](LICENSE)

**g1t** (pronounced *"gatto"* — like the Italian for cat) is a terminal UI for
git repositories. One keyboard-driven session reads a worktree end to end:
commit history with graph lanes, a commit's file tree, blame per line, hunk
staging, rebase and revert, the repository's health, and the commit DAG.

You type commands into a bar, browse views like resources, and press `?` for the
keys of the view you are in. Skins recolour everything.

## Install

g1t needs Go 1.26+ (the version `go.mod` pins) and `git` on the PATH.

```sh
go install github.com/bmcszk/g1t@latest
```

From source:

```sh
git clone https://github.com/bmcszk/g1t
cd g1t
make build   # binary at execs/g1t
make hooks   # pre-commit runs vet and lint, pre-push runs the tests
```

## First run

```sh
cd ~/src/your-project
g1t
```

Inside a worktree g1t opens the commit history. `:dir <path>` moves the session
to another repository, or browses a plain directory. `g1t --help` lists the
flags.

## Views

Type the name after `:` in the command bar; each view also answers to its short
forms.

| View | Type | Shows |
|------|------|-------|
| Commits | `:commits` `:c` `:log` | history, one row per commit, with the graph column |
| Status | `:status` `:st` | staged and unstaged changes of the worktree |
| Branches | `:branches` `:b` | local branches with their upstream |
| Remotes | `:remotes` | remotes of the worktree |
| Tags | `:tags` `:t` | tags |
| Diff | `:diff` | the patch, staged or unstaged |
| Stashes | `:stashes` `:s` `:stash` | stash entries |
| Reflog | `:reflog` `:rl` | where HEAD has been |
| Tree | `:tree` `:tr` | a revision's file tree |
| Blob | `:blob` `:bl` | one file's content at a revision |
| Blame | `:blame` `:bm` | the commit that last touched each line |
| Pulse | `:pulse` `:pu` | repository health as six sparklines |
| Xray | `:xray` `:x` `:xr` | the commit DAG; `:xray <path>` graphs one path's history |
| Worktrees | `:worktrees` `:wt` | the repository's worktrees; switch, add, remove, prune |
| Remote branches | `:remote-branches` | one remote's branches with the local twin's ahead/behind |
| Dir | `:dir` `:d` `:ls` | the filesystem, and the repository switch |
| Aliases | `:aliases` `:a` | the alias table |
| Help | `:help` `:h` | every key of the current view |

## Keys

### Everywhere

| Key | Action |
|-----|--------|
| `:` | command bar |
| `/` | filter the current view |
| `Enter` | open the selected row |
| `[` `]` | back, forward |
| `-` | last view |
| `?` | help for the current view |
| `Ctrl-A` | aliases |
| `Ctrl-E` | header on or off |
| `Ctrl-G` | crumbs on or off |
| `Ctrl-W` | wide columns on or off |
| `Ctrl-S` | save the rows to a file |
| `z` `Shift-Z` | undo, redo the last write |
| `Ctrl-C` | quit |

`space` marks a row, `Ctrl-Space` marks a range, `Ctrl-\` clears the marks.
The views below that bind `space` to their primary action drop marking.

Every key that can destroy work needs a `Shift` modifier and asks for a
confirmation on top: the keys sit together as one `Shift-D` … `Shift-H` cluster,
the menu marks them with `!`, and the cluster is the same region in every view.
No bare letter destroys anything.

### Per view

| View | Keys |
|------|------|
| Commits | `Enter` view the commit · `t` its file tree · `Shift-D` rebase from here · `Shift-F` autosquash from here · `Shift-C` copy for cherry-pick · `Shift-V` paste cherry-pick · `Shift-G` revert · `Shift-H` reset menu |
| Status | `space` `u` stage or unstage · `a` stage all · `Shift-D` discard · `c` commit · `Shift-E` amend · `s` stash · `m` merge and rebase menu · `r` resolve conflicts · `Shift-R` undo a resolution · `Enter` view the diff |
| Diff | `Left` `Right` previous, next hunk · `space` stage or unstage · `v` range select · `a` hunk or line mode · `[` `]` less, more context · `w` word diff · `Shift-W` ignore whitespace · `t` staged or unstaged · `s` side by side · `l` wrap lines · `x` the focused line in full |
| Branches | `space` checkout (a remote row checks out its upstream twin) · `n` new branch · `Shift-D` delete · `Shift-R` rename · `u` set upstream · `Shift-M` merge into the current branch |
| Remotes | `Enter` that remote's branches · `f` fetch · `p` push · `Shift-D` prune |
| Remote branches | `space` check the branch out (creates the local twin) · `f` fetch · `Shift-D` prune (asks to type "prune") · `u` set upstream |
| Worktrees | `Enter` switch to the worktree · `a` add · `Shift-D` remove · `Shift-E` prune |
| Tags | `space` checkout · `n` new tag · `Shift-D` delete · `p` push |
| Stashes | `space` apply · `g` pop · `Shift-D` drop · `n` branch from the stash |
| Reflog | `space` checkout · `Shift-D` reset --hard |
| Tree | `Enter` open the directory or the file |
| Blob | `Enter` blame the file · `l` wrap lines · `x` the focused line in full |
| Blame | `Enter` view the commit |
| Pulse | `Tab` `Shift-Tab` next, previous series · `h` `l` `j` `k` move · `Enter` drill into the source view |
| Xray | `Enter` view the commit · `Esc` back |

The help view (`?`) lists every key bound in the view you are in, including the
ones this table leaves out.

## Configuration

g1t reads one document from the XDG config dir:

```sh
~/.config/g1t/config.yaml
```

```yaml
g1t:
  refreshRate: 2
  readOnly: false
  defaultView: commits
  ui:
    skin: dracula
    noIcons: true
```

The root key is `g1t:`. A document still rooted at the older key fails schema
validation, g1t logs the failure and runs on defaults; move the block under
`g1t:` to keep the settings. `readOnly: true` blocks every write, and the flags
in `g1t --help` override the file for one run.

### Per repository

A worktree can carry its own `g1t.yml` at its root, in the same shape:

```yaml
# ~/src/your-project/g1t.yml
g1t:
  refreshRate: 5
  ui:
    skin: gruvbox-dark
```

g1t merges it over the global document when the session switches to that
worktree, so `:dir ~/src/your-project` applies that repository's
settings. A worktree without the file changes nothing; a file the schema rejects
is logged and skipped.

### Skins

Skins ship in `skins/` in this repository. Copy the ones you want into the skins
directory and name one:

```sh
mkdir -p ~/.config/g1t/skins
cp skins/*.yaml ~/.config/g1t/skins/
```

`~/.config/g1t/skins/<name>.yaml` is what `ui.skin: <name>` loads. `stock` is
the default palette; copy a shipped skin file and keep its structure.

## Extending

- `plugins/` binds a key to a command and hands it the selected row's `GIT_SHA`,
  `GIT_FILE`, `GIT_BRANCH`, `GIT_REPO`, `GIT_WORKTREE`, and any `COL-<HEADER>`
  cell. See [plugins/README.md](plugins/README.md).
- `views.yaml` in the config dir defines custom columns for a view; cells are
  computed with `jq` over the row.
- `jumps.yaml` in the config dir maps a row of one view onto another view, for
  example a commit onto its file tree.
- `aliases.yaml` in the config dir gives a view another name.

`git` is the only dependency. [docs/seam.md](docs/seam.md) describes the seams
between the UI and the git engine, and
[docs/fork-deltas.md](docs/fork-deltas.md) records the terminal library
migration.

## Screenshots

<a id="screenshots"></a>

`go run ./hack/shots` renders the set below from a pinned fixture repository
under a tcell simulation screen (`hack/shots`), so two runs write identical
bytes. Every image lands in
[testdata/screenshots](testdata/screenshots).

### Commits

![the commits view in the default skin](testdata/screenshots/commits-default.png)

### Status

![the status view in the default skin](testdata/screenshots/status-default.png)

### Diff

![a commit's patch in the default skin](testdata/screenshots/diff-default.png)

### Skin gallery

| skin | commits | status | diff |
|------|---------|--------|------|
| default | ![commits, default](testdata/screenshots/commits-default.png) | ![status, default](testdata/screenshots/status-default.png) | ![diff, default](testdata/screenshots/diff-default.png) |
| dracula | ![commits, dracula](testdata/screenshots/commits-dracula.png) | ![status, dracula](testdata/screenshots/status-dracula.png) | ![diff, dracula](testdata/screenshots/diff-dracula.png) |
| gruvbox-dark | ![commits, gruvbox-dark](testdata/screenshots/commits-gruvbox-dark.png) | ![status, gruvbox-dark](testdata/screenshots/status-gruvbox-dark.png) | ![diff, gruvbox-dark](testdata/screenshots/diff-gruvbox-dark.png) |
| nord | ![commits, nord](testdata/screenshots/commits-nord.png) | ![status, nord](testdata/screenshots/status-nord.png) | ![diff, nord](testdata/screenshots/diff-nord.png) |
| tokyonight | ![commits, tokyonight](testdata/screenshots/commits-tokyonight.png) | ![status, tokyonight](testdata/screenshots/status-tokyonight.png) | ![diff, tokyonight](testdata/screenshots/diff-tokyonight.png) |

### Icons, lanes, pulse, xray

| icons on | icons off |
|----------|-----------|
| ![the status view with nerd-font icons](testdata/screenshots/icons-on.png) | ![the status view with ASCII glyphs](testdata/screenshots/icons-off.png) |

![the commit graph lanes](testdata/screenshots/graph-lanes.png)

![the pulse dashboard](testdata/screenshots/pulse.png)

![the xray tree on one path](testdata/screenshots/xray.png)

## Attribution

g1t is a git-domain rewrite of [k9s](https://github.com/derailed/k9s) by
[Imhotep Software LLC and contributors](https://github.com/derailed/k9s), used
under the Apache License 2.0. g1t is not affiliated with or endorsed by the k9s
project. See [NOTICE](NOTICE) for the full attribution statement.

## License

Apache-2.0. See [LICENSE](LICENSE) and [COPYING](COPYING).
