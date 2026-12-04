---
# g1t-zfyf
title: README, docs rebrand, install path
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T12:06:27Z
parent: g1t-c0ke
blocked_by:
    - g1t-pn06
---

Part of the **g1t rewrite** program (README, docs rebrand, install path).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local: k9s README 67KB (rebrand target); CNAME k9scli.io (retire or park); attribution law from t1_1. Doc law: communication skill (unslop + ponytail pass required for prose docs).

## Scope
- README rewrite: what g1t is, screenshot set, install (go install + release binaries), config quickstart, keybinding table, k9s attribution section
- docs/: keybindings reference (generated from KeyActions), skins gallery, config reference
- retire CNAME + k9s-specific doc pages

## Acceptance criteria
- [ ] README renders with real screenshots (absolute raw.githubusercontent URLs in PR body per house law)
- [ ] unslop + ponytail pass applied to all prose docs (noted in PoW)
- [ ] install instructions verified on a clean path (go install works or release asset listed)

## Skills for coder
- `~/.agents/skills/communication/SKILL.md` - reply/doc shape law for user-facing docs
- `~/.agents/skills/ponytail/SKILL.md` - smallest-change discipline for config/CI edits
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why

## Libraries
- none

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 4h human dev
Measurement: rendered README check + install verification
Do not touch: attribution section content (legal surface)
