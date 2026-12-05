---
# g1t-mi1u
title: Bare g1t start crashes on an empty log-file default
status: todo
type: bug
priority: normal
created_at: 2026-12-05T21:13:03Z
updated_at: 2026-12-05T21:14:35Z
parent: g1t-08fe
---

Bare `g1t` start crashes for every user: `Error: log file "" init failed: open : no such file or directory` + usage dump (reported by the owner from a real run in a worktree; reproduced on the dev box with and without an existing ~/.config/g1t — exit=1 both).

## Root cause (verified in the tree)
- `cmd/root.go:174-177` builds the `--logFile` flag with default `config.AppLogFile` — evaluated at `init()` time.
- `config.AppLogFile` is only set by `config.InitLogLoc()` (`internal/config/files.go:86`), and NOTHING in the boot path calls it: `InitLocs()`/`initXDGLocs()` (files.go:163-199) set every other location but skip the log file; the only production call sites of InitLogLoc are none (tests + cmd/info.go's InitLocs only).
- So the default is frozen as "" before cobra builds the flags; `run()` opens "" → hard crash. The TUI never launches.

## Fixing steps
1. Fold the log location into `InitLocs()` (both the XDG and env branches must produce a non-empty, creatable AppLogFile) so the invariant "after InitLocs, AppLogFile is set" holds.
2. In `cmd/root.go` init(), initialize the locations BEFORE `initK9sFlags()` so the flag default is real (help text and `g1t info` too).
3. Sweep the first-contact copy the owner saw: `cmd/info.go` "List K9s configurations info" → g1t wording; `files.go` comments/consts K9sLogsFile/K9sEnv* → G1t names (record the env VALUES if they are literally K9S_*-flavored and rename those too — v1 owns its env names).

## How to validate
- RED dated: a fresh-XDG test proving AppLogFile == "" today through InitLocs, then GREEN with the invariant.
- Boot evidence: fresh HOME/XDG_CONFIG_HOME, `timeout 5 g1t` in a git repo → no error line, TUI alive (exit 124 from timeout).
- Full suite green; build/vet/lint green.

## Related beans
- Same first-contact surface as the "po" fallback (non-repo start) noted in t5_5's honest findings.

## Owner smoke matrix (parent, 2026-12-05, fresh XDG + pty, on the feat-program-e2e build)
- in-repo bare start: CRASH (this bug)
- non-repo bare start: same crash; behind it lurks the k8s `po` default-view fallback (t5_5's honest finding) — added to scope: non-repo start must flash 'not a git repository' and land in a rendering view
- `g1t info`: works but shows the k9s banner + "List K9s configurations info" (scope item 3)
- `g1t --version`, `g1t completion bash`: OK
