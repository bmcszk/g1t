---
# g1t-f1ax
title: Reflog undo/redo (z/Z)
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T12:06:27Z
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
