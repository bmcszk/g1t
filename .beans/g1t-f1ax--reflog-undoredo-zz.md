---
# g1t-f1ax
title: Reflog undo/redo (z/Z)
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T13:53:57Z
parent: g1t-62st
blocked_by:
    - g1t-jq8l
---

Part of the **g1t rewrite** program (Reflog undo/redo (z/Z)).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Online: lazygit z undo / Z redo via reflog (parity §1.3): rewind to pre-op reflog entry and re-apply forward. Depends on reflog view (t3_5).

## Scope
- op journal: g1t records its own write ops (t2_3/t4_x) + watches HEAD reflog; z rewinds to the prior entry, Z re-applies
- undo across commit/amend/reset/checkout; blocked with explanation when op is not undoable (e.g. push landed)

## Acceptance criteria
- [ ] fixture: commit → undo → redo → tree identical to pre-undo (test)
- [ ] reset --hard → undo restores working tree (test)
- [ ] non-undoable op surfaces clear message (test)

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- git reflog plumbing

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 6h human dev
Measurement: undo/redo scenario tests
Do not touch: reflog expiry settings


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batch-07, 2026-12-05) — operative overrides
- Op journal model DECIDED: model (b) inverse-command journal — t2_3's ops layer gains `OpRecord{Kind, Before, After, Undoable, Inverse}` on every write op (cheapest; the table lives where the ops are defined); this task keeps the ring + binds z/Z.
- AC 2 corrected: reset --hard undo restores HEAD and tree to pre-reset SHAs ONLY when it was the last op on a clean tree (rev-parse HEAD + write-tree equality); dirty-tree --hard is REFUSED by t4_3's precondition — undo is never the safety net for destroyed work.
- Non-undoable set named: push, fetch, gc, stash drop, branch delete, tag delete → z flashes `cannot undo: <op>`.
- z/Z bind as app-level Shared actions (z and Z are free on the keep-list; Ctrl-Z is taken — Toggle Faults).
- Estimate: 6h holds under model (b) with t2_3 owning OpRecord.
