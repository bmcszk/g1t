---
# g1t-dufu
title: Converge TUI forks onto upstream rivo/tview + gdamore/tcell
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:25Z
updated_at: 2026-12-04T12:06:26Z
parent: g1t-gosw
blocked_by:
    - g1t-smzl
---

Part of the **g1t rewrite** program (Converge TUI forks onto upstream rivo/tview + gdamore/tcell).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local: go.mod pins github.com/derailed/tcell/v2 v2.3.1-rc.4 + github.com/derailed/tview v0.8.5. Online (stack-git-tui.md §b1): upstream rivo/tview v0.42.0 (2025-08-27, tcell/v2 v2.8.1), gdamore/tcell v2 maintained + v3.6.0 (2026-10-11); derailed fork pushes stalled 2024-08/2025-03; tview TableContent virtual-table interface in upstream table.go; PRECEDENT: d4s runs k9s ergonomics on upstream tview v0.42.0 + tcell v2.13.7 (d4s-evaluation.md §2).

## Scope
- diff the derailed forks vs upstream at the pinned versions; list every k9s-needed patch (prompt/dialog/tchart widget behaviors)
- bump to upstream libs; re-land required patches in-tree (internal/ ui wrappers) instead of forks
- screenshot-verify core chrome renders identically (header/menu/crumbs/prompt)

## Acceptance criteria
- [ ] go.mod lists rivo/tview + gdamore/tcell/v2 only; zero derailed/* TUI imports
- [ ] build + vet + tests green; app boots and renders all chrome (screenshot in PoW)
- [ ] fork-delta notes committed under `.hermes/lane/g1t-plan/` (what was re-landed vs dropped)

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why

## Libraries
- github.com/rivo/tview (upstream)
- github.com/gdamore/tcell/v2 (upstream)

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 8h human dev
Measurement: grep gate + screenshot evidence + green suite
Do not touch: tview/tcell vendored behavior patches beyond what k9s widgets need
