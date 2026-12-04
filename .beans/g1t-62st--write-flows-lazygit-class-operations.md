---
# g1t-62st
title: 'Write flows: lazygit-class operations'
status: draft
type: feature
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T13:53:57Z
parent: g1t-j8ne
---

Part of the **g1t rewrite** program (Write flows).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Online (parity-full-report.txt §3 must-have core): lazygit's operation surface is THE 2026 parity bar — hunk/line staging (transformed patch + git apply --cached), interactive rebase via owned sequence editor, cherry-pick clipboard, revert, reset menu, merge + hunk-level conflict resolution, reflog undo/redo (z/Z). k9s has NO analog (Browser is read-mostly; only delete/edit-shell) — new action classes + editor integration required (k9s-architecture.md risk 3).

## Scope
- hunk/line-level staging in the diff view
- interactive rebase suite with owned GIT_SEQUENCE_EDITOR
- cherry-pick/revert/reset/merge flows + conflict resolution UI
- reflog-driven undo/redo

## Acceptance criteria
- [ ] all child tasks completed with gates
- [ ] E2E: fixture repo — split a file's hunks across two commits via line staging; reorder/squash via rebase UI; resolve a planted conflict; undo a reset via reflog

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- git plumbing (apply --cached, rebase -i, rerere)
- internal/git write ops

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 54h human dev
Measurement: children's gates + E2E above
Do not touch: git CLI semantics — g1t orchestrates, never reimplements merge/rebase logic


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batch-06, 2026-12-05) — operative overrides
- Estimate: children 16+16+16+6 = 54h + **8h write-flow E2E harness** (handler-level driver over one shared deterministic fixture) = **62h human dev**.
- AC 2 rewritten as ONE CLI-asserted golden gate over the children: after the four-step sequence (split hunks across two commits, reorder/squash, resolve planted conflict, undo a reset), the fixture's `git log --format=%H,%s` + `git status --porcelain` match a golden.
- Edge fixes: t4_4 blocked_by t4_3 (reset/checkout undo needs those ops) + t3_3 (checkout); t4_3 blocked_by t3_1 (commits rows) + t3_4 (diff selection) added.
- t4_2's edge onto t4_1 is deliberate SERIALISATION, not a data dependency (rebase needs no staging machinery).
- Editor/sequence-editor env contract is t2_3's (exec.go exports KUBE_EDITOR today; no GIT_EDITOR) — this feature consumes Runner injection.
- rerere: zero g1t work (git honors it on continue) — dropped from Libraries.
- Key-convention ruling (batch-06 B1): space = stage is adopted PER VIEW by overriding the Shared Mark binding via bindKeysFn (last-writer-wins); the commits view KEEPS Mark as multi-select for cherry-pick; alias.go:50 is the precedent for deleting inherited bindings.
