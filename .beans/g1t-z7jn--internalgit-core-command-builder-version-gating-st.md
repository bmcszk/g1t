---
# g1t-z7jn
title: 'internal/git core: command builder, version gating, streaming runner'
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:25Z
updated_at: 2026-12-04T17:13:39Z
parent: g1t-jqse
blocked_by:
    - g1t-smzl
---

Part of the **g1t rewrite** program (internal/git core: command builder, version gating, streaming runner).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Online (stack-git-tui.md §a2): lazygit git_command_builder.go/oscommands core; version.go GetGitVersion/ParseGitVersion → Major/Minor/Patch gating; long-running output streamed line-by-line with kill-on-navigate for instant panel switches. Local: k9s has no subprocess layer — this package is new under internal/git.

## Scope
- GitCommand builder (args assembly, porcelain/NUL output modes, env injection)
- version probe: parse `git --version`, feature-gate table (min version per command)
- runner: context+timeout, incremental line streaming, kill/cancel, stderr capture, exit-code surface
- parse helpers for porcelain v2 / for-each-ref / NUL-delimited records

## Acceptance criteria
- [ ] unit tests: builder arg cases, version parse matrix, streaming (incl. cancel mid-stream kills the process — assert no orphan git)
- [ ] integration test runs real git against a temp fixture repo
- [ ] build + vet + tests green

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- os/exec (stdlib)

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 12h human dev
Measurement: test suite incl. cancel-mid-stream orphan assertion; green gates
Do not touch: dao seam interfaces; no tview imports in internal/git


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batch-02, 2026-12-05) — operative overrides
- Parse helpers STAY in this task (boundary: z7jn = record→fields; lctk = fields→row types); estimate 12h → **16h human dev**.
- Min-git floor pinned: **2.18** (stash push); the feature-gate table lists only commands whose floor exceeds 2.18.
- Load-bearing env named in scope: `GIT_PAGER=cat` (or --no-pager), `GIT_TERMINAL_PROMPT=0`, `GIT_OPTIONAL_LOCKS=0`.
- AC addition: grep gate — zero tview/tcell imports under internal/git.
- Orphan assertion is portable: `cmd.Process.Signal(syscall.Signal(0))` → `os.ErrProcessDone`, never pgrep.

## Summary of Changes
Four commits on feat/git-core, new package internal/git (headless — zero tview/tcell imports): (1) feature gating on the probed release (ParseVersion/Version.AtLeast/Has; MinVersion floor = 2.18, table lists only commands above it); (2) repo-scoped GitCommand builder (argv assembly with injection rejection, headless env set GIT_PAGER=cat + GIT_TERMINAL_PROMPT=0 + GIT_OPTIONAL_LOCKS=0, porcelain-v2/NUL format selectors); (3) parse helpers (NUL record/field splitting, porcelain v2 status → typed Branch/Change/Stage incl. the five # headers, --show-stash gated behind the 2.18+ feature); (4) runner: buffered Output/Run with typed *ExitError (%w, code+stderr) and Stream with Lines()/Errors()/Wait()/Close() — Setpgid process-group kill + reap, idempotent Close (cancel-mid-stream leaves no orphan git).

## Proof of Work
- TDD: 53 RED tests observed and dated in the lane log BEFORE any implementation (only the constant-pinning test passed initially); GREEN one component at a time.
- Parent-side gate re-runs (this pass): grep tview|tcell under internal/git = 0; go build/vet green; `go test ./internal/git/...` = 103 passed; repo-wide go test green (16 ok lines).
- Integration tests run real git against t.TempDir() fixture repos (no mocks).
- Push verified: git ls-remote origin feat/git-core == local HEAD (d46c29e).
- Known limits recorded for the next wave (lane log): Stream requires Lines()+Errors() drained (kill-on-navigate callers must Close); Repo.Version is a fresh probe per call (cache at the factory layer in t2_2); --show-stash is feature-gated and must be requested explicitly.

Residual: none for this bean. Boundary honoured: records→fields only; row types belong to t2_2.
