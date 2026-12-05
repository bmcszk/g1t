---
# g1t-pe7v
title: Icons + chrome beauty
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-05T09:26:08Z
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


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batch-07, 2026-12-05) — operative overrides
- lipgloss premise corrected: ZERO imports in the tree (indirect dep riding on the anchore stack the strip removes) — chrome styling: (a) string-drawn chrome (crumbs, logo status line, help/footer) via tview colour tags (already supported, no new dep); (b) lipgloss ONLY if t1_4's dep audit admits it as direct (strings only — it cannot style tview.Table cells/borders); (c) table/border colours via the skin schema (t5_1).
- Icon toggle DECIDED: reuse `ui.noIcons` (7 call-sites are the migration list) + add `--no-icons` CLI flag; ASCII fallback = table-driven icon map (every name has both nerd and ascii entries — tested); icons default OFF in v1 (README note in t5_5).
- Graph lanes: consumer of t3_1's graph column (LaneIndex per row) + NEW additive skin key k9s.views.graph.lanes owned by t5_1; lane colourer via model.Registry. blocked_by edge ADDED: t3_1. lazygit commitGraphStyle remains unverifiable offline — not cited as spec.
- AC 2 test: fixture DAG with 4 lanes → colourer returns 4 distinct stable palette entries (same SHA → same colour across refresh). Estimate 8h → 10h.

## Summary of Changes
Six commits on feat/icons-chrome (stacked on the skins tip): (1) the icon map — every name → nerd-font glyph + ASCII fallback, both entries asserted; (2) ui.noIcons gates ALL icon call-sites + a new --no-icons CLI flag (the bean's "7 call-sites" was stale — the strip removed 4, the dirty marker ● was recovered as a new site); (3) every icon drawn through the map behind the toggle; (4) the commit graph column painted from the skin's lane palette (styles.Views().Graph.Lanes from t5_1); (5) lane colors tagged per glyph; (6) help title + splash revision colors from the skin. lipgloss: no string-chrome need found → the dep stays OUT (recorded per ruling). Icons default OFF in v1.

## Proof of Work
- Parent-side gate re-runs (this pass): go build/vet green; repo-wide 23 ok lines; golangci 0 issues.
- TDD: RED dated (icon map table; lane stability — same SHA → same colour across refresh; 4-lane fixture distinctness).
- Push verified: git ls-remote origin feat/icons-chrome == local HEAD (5f7d3f1).
Residual: none for this bean.
