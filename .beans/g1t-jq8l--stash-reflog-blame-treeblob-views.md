---
# g1t-jq8l
title: Stash, reflog, blame, tree/blob views
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T12:06:27Z
parent: g1t-4zgh
blocked_by:
    - g1t-lctk
---

Part of the **g1t rewrite** program (Stash, reflog, blame, tree/blob views).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Online: tig tree/blob/blame/stash/reflog views (parity §1.1); lazygit stash panel (space apply, g pop, d drop) + reflog panel; grv absent views = gap we fill. Local: jumps rule pattern (config/jumps.go:21-96, browser.go:469) maps commit→tree navigation.

## Scope
- git/stashes: list + apply/pop/drop (confirm) + branch-from-stash
- git/reflog: list with selector; entry→checkout/reset actions (used by undo later)
- blame view: file lines + commit annotations; enter→commit
- tree/blob views: directory browser from any commit; blob view with line numbers; drill chain commit→tree→blob→blame

## Acceptance criteria
- [ ] each view opens via command port and drills per chain (E2E on this repo)
- [ ] stash apply/pop/drop confirm-gated; reflog entry actions gated
- [ ] green gates

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why

## Libraries
- internal/git loaders + pipelines

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 16h human dev
Measurement: E2E drill-chain test + green gates
Do not touch: jumps config mechanics (reuse as-is)
