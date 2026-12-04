---
# g1t-mg86
title: Help view + header hints for git views
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T12:06:27Z
parent: g1t-4zgh
blocked_by:
    - g1t-0ogr
---

Part of the **g1t rewrite** program (Help view + header hints for git views).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local: help view + ui/menu.HydrateMenu(Hints()) (browser.go:709, ui/menu.go:79) — mechanism generic; only content changes. Online: lazygit '?' menu + tig help view as UX canon (parity §1.1/§1.3).

## Scope
- help view reflects git views' KeyActions (bindings, descriptions, dangerous markers)
- header hint bar shows the visible bindings per view

## Acceptance criteria
- [ ] every open git view's ? help lists all visible bindings (snapshot test)
- [ ] header hints update on view switch (manual check recorded)

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why

## Libraries
- tview

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 4h human dev
Measurement: snapshot test + manual check in PoW
Do not touch: KeyActions machinery
