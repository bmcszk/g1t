---
# g1t-mi1u
title: Bare g1t start crashes on an empty log-file default
status: completed
type: bug
priority: normal
created_at: 2026-12-05T21:13:03Z
updated_at: 2026-12-05T21:42:55Z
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

## Summary of Changes
Three commits on fix/bare-start (stacked on the redo-flake tip): 1e1bf3a folds the log location into InitLocs (both XDG and env branches leave AppLogFile non-empty) and initializes locations BEFORE the flag defaults are built in cmd/root.go — the bare-start crash is dead; 3e3026e sweeps the k9s wording off the first-contact surface (info command copy, config comments, const/value renames incl. the g1t.log default); ca891b1 lands a bare start OUTSIDE a repo on the help screen with the flash "not a git repository, showing help" (the k8s "po" fallback is gone).

## Proof of Work
- Launch-smoke matrix (g1t-wave-gates law, parent-side, fresh HOME/XDG + pty + TERM, binary installed from the pushed fix commit):
  1. in-repo bare start: TUI boots — splash, then git/commits rendering real commits of the devilutionGo worktree; no error line
  2. non-repo bare start: boots to the Help screen, flash "not a git repository, showing help"; no k8s address
  3. g1t info: non-empty Logs path (~/.local/state/g1t/g1t.log), no k9s wording
  4. g1t --version + completion: clean
- Unit gates (parent re-runs): build/vet green, 24 ok packages, golangci 0 issues.
- TDD: RED dated fresh-XDG repro → GREEN invariant tests.
- Push verified: git ls-remote origin fix/bare-start == local HEAD (470497b incl. the ledger commit).
- Honest residuals (worker, parent-agreed → moved to g1t-do0d): K9S_FEATURE_GATE_NODE_SHELL / K9S_DEFAULT_PF_ADDRESS / K9S_SKIN / K9S_CLIPBOARD / K9S_OSC52_MAX / K9S_EDITOR env values, data/types.go k9s comments, plus the ~470-line k9s identifier sweep.
- Note recorded: `go install pkg@branch-with-slash` is rejected by the go tool ("disallowed version string") — installable via @<sha> until a tag lands; parent smoke used @ca891b1.
Residual: none for this bean; the k9s sweep rides g1t-do0d.
