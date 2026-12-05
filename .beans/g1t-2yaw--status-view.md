---
# g1t-2yaw
title: Status view
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T21:40:16Z
parent: g1t-4zgh
blocked_by:
    - g1t-p69m
---

Part of the **g1t rewrite** program (Status view).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Online: lazygit files panel keys — space stage/toggle, a stage-all, c commit, C editor commit, A amend, d discard options, s stash (parity §1.3); convention ruling: space primary stage key, u alias (parity §4). Local: k9s Dangerous+confirm for discard (ui/action.go).

## Scope
- git/status view: three sections (staged/unstaged/untracked), per-file actions: space/u stage toggle, a stage-all, d discard menu (confirm), c commit via editor, A amend
- commit message flow: editor integration ($EDITOR/GIT_EDITOR), message preview in prompt buffer
- section-level counters + dirty indicator in the header

## Acceptance criteria
- [ ] E2E on fixture repo: modify file → stage → commit → amend, all inside the view
- [ ] discard requires confirm and is a no-op when declined (test)
- [ ] header reflects dirty state; green gates

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- internal/git write ops

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 12h human dev
Measurement: E2E interaction test + green gates
Do not touch: commit editor contract ($EDITOR semantics identical to git CLI)


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batches 03-04, 2026-12-05) — operative overrides
- Editor integration narrowed: t2_3 owns GIT_EDITOR resolution + env; this view owns only the tview Suspend wrapper + the message preview in the prompt buffer.
- Stash key `s`: bound here as stash push (delegates to t2_3's op); list/apply/pop/drop live in t3_5.
- Discard is per-section: unstaged → git restore; staged → git restore --staged; untracked → git clean -f behind ShowConfirmAck (typed ack).
- Dirty flag lives on the git accessor (computed by the status loader), read by the header decorator — one home, three consumers (status, commits, branches).
- blocked_by edge ADDED: t2_2 (status loader rows). AC 1 scoped to handler-level tests (Confirmer-injected); UI-driven E2E stays manual PoW.

## Summary of Changes
Four commits on feat/view-status (stacked on the commits-view tip): dao DirtyCount behind a status load (the one home for the dirty flag — commits/branches reuse it); status renderer (changed path + section); shared worktreeOf helper (all git views resolve the worktree once); the status view (git/status): three sections from the status loader, space/u stage toggle (Space-override recorded in the view file like the alias.go precedent), a stage-all, per-section discard (unstaged → restore; staged → restore --staged; untracked → clean -f behind ShowConfirmAck), c commit + A amend via the gitops Editor seam with the Suspend wrapper, s stash push (delegated to t2_3's op), dirty mark in the header via Table.Extras. Handler-level tests with injected Confirmer/Editor (no tview in tests); declined confirm = no-op; clean -f requires the Ack phrase.

## Proof of Work
- Parent-side gate re-runs (this pass): go build/vet green; repo-wide 19 ok lines; golangci 0 issues.
- RED dated per key/behavior; E2E-on-fixture handler loop (modify → stage → commit → amend) green.
- Push verified: git ls-remote origin feat/view-status == local HEAD (904fa06).
- Known limits (lane log): stash push is tracked-only (t2_3 op semantics; no -u — list/apply/pop/drop are t3_5's); dirty count refreshes on load/write-op (watcher wiring to the status view is follow-up); dialogs marshal onto the tview event loop from the op goroutine.
Residual: none for this bean.
