---
# g1t-pe7v
title: Icons + chrome beauty
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T12:06:27Z
parent: g1t-c0ke
blocked_by:
    - g1t-36sy
---

Part of the **g1t rewrite** program (Icons + chrome beauty).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Online: k9s itself vendors lipgloss v1.1.0 (stack-git-tui.md §b1 [22]) — chrome styling precedent; lazygit nerdFontsVersion knob (parity Config.md). Goal wording from owner: 'even more beautiful than k9s'.

## Scope
- nerd-font icon set (branches, commits, stashes, tags, status) behind a config toggle with ASCII fallback
- lipgloss-styled header/menu/crumbs/footer chrome
- commit graph column: colored lane rendering (gradient by branch lane)

## Acceptance criteria
- [ ] icon toggle on/off renders both variants (screenshot pair)
- [ ] graph colors distinguish lanes (screenshot); owner review passes
- [ ] green gates

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why

## Libraries
- lipgloss
- tcell

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 8h human dev
Measurement: screenshot evidence + owner review note in PoW
Do not touch: terminal compat (icons must degrade cleanly)
