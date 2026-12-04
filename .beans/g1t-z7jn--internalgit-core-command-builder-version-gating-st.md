---
# g1t-z7jn
title: 'internal/git core: command builder, version gating, streaming runner'
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:25Z
updated_at: 2026-12-04T13:53:57Z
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
