# g1t plugins

A plugin binds a shortcut to a command on one view. g1t runs the command with the view's environment substituted into
its args, so `$GIT_SHA`, `$GIT_BRANCH`, `$GIT_FILE`, `$GIT_REPO` and `$GIT_WORKTREE` name the repository and the selected
row, and `$COL-<HEADER>` carries any cell of that row.

| Plugin          | Description                                  | Available on  | Shortcut | Needs |
|-----------------|----------------------------------------------|---------------|----------|-------|
| git-log.yaml    | Show the selected commit with its stat       | git/commits   | Shift-S  | git   |
| git-blame.yaml  | Blame the file a status row names            | git/status    | Shift-B  | git   |
| git-diff.yaml   | Diff the path a status row names             | git/status    | Shift-P  | git   |
| git-branch-log.yaml | One line per commit on a branch          | git/branches  | Shift-L  | git   |
| git-filetree.yaml | List the repository's tracked files        | all           | Shift-T  | git   |

g1t keeps `Shift-D` … `Shift-H` for the built-in keys that destroy work, so a
plugin shortcut there is refused at load and the session warns that the plugin
file failed. Pick a key outside that region: `plugins/git-diff.yaml` and
`plugins/git-filetree.yaml` moved to `Shift-P` and `Shift-T` for exactly that
reason.

The environment keys g1t provides:

| Key            | Value                                                        |
|----------------|--------------------------------------------------------------|
| `GIT_REPO`     | the worktree root the session holds                          |
| `GIT_WORKTREE` | the same worktree root, named for scripts that read it       |
| `GIT_BRANCH`   | the branch HEAD points at, empty on a detached HEAD          |
| `GIT_SHA`      | the selected commit in the commits view, else HEAD's SHA      |
| `GIT_FILE`     | the selected path in the status and tree views               |
| `COL-<HEADER>` | the selected row's cell under that column header             |
