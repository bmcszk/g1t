---
# g1t-r5l4
title: Interactive rebase suite
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T12:06:27Z
parent: g1t-62st
blocked_by:
    - g1t-om2c
---

Part of the **g1t rewrite** program (Interactive rebase suite).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Online: lazygit interactive rebase — e/i start, s squash, f fixup, S autosquash, r reword, d drop, ctrl+j/k reorder, B mark base for --onto (parity §1.3). Mechanism: g1t owns GIT_SEQUENCE_EDITOR and renders the todo list as an editable view; abort/continue/skip menu.

## Scope
- rebase todo view over `git rebase -i` with owned GIT_SEQUENCE_EDITOR; actions per line: pick/reword/edit/squash/fixup/drop + reorder
- autosquash: mark fixup targets (ctrl+f find-base from lazygit), S apply-fixups
- conflict path: pause UI → resolve in status view → continue/abort/skip menu

## Acceptance criteria
- [ ] fixture scenarios: reorder 3 commits, squash 2, fixup with autosquash, reword — final trees asserted vs expected
- [ ] conflict during rebase → resolve via status view → continue completes (test)
- [ ] abort restores pre-rebase state exactly (test)

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- git rebase -i + GIT_SEQUENCE_EDITOR

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 16h human dev
Measurement: scenario suite + green gates
Do not touch: git's rebase state machine (.git/rebase-merge) — never hand-edit
