---
# g1t-36sy
title: 'Skins: port engine, ship 5 skins, hot reload'
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T12:06:27Z
parent: g1t-c0ke
blocked_by:
    - g1t-smzl
---

Part of the **g1t rewrite** program (Skins: port engine, ship 5 skins, hot reload).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local: config/styles.go Load:785 + listener broadcast:513-537; ui.Configurator activeSkin:248 + SkinsDirWatcher:155 + updateStyles:361 — hot reload already works via fsnotify; stock skin embedded (config/files.go:45-47); 30 k9s skins in skins/ as conversion corpus.

## Scope
- author 5 g1t skins (default/dracula/gruvbox/nord/tokyonight) in the existing schema, tuned for git views (diff colors, graph gradient, status colors)
- verify hot reload + --invert; ship embedded default
- convert script/notes for k9s skin reuse (users bring their own)

## Acceptance criteria
- [ ] all 5 skins render (screenshot each); live skin switch without restart (test/manual)
- [ ] a stock k9s skin file loads without error (compat test)
- [ ] green gates

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why

## Libraries
- yaml.v3
- fsnotify

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 8h human dev
Measurement: screenshot set + compat test
Do not touch: styles.go schema (compat surface)
