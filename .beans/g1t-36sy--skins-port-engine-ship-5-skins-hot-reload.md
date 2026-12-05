---
# g1t-36sy
title: 'Skins: port engine, ship 5 skins, hot reload'
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-05T08:41:19Z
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


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batch-07, 2026-12-05) — operative overrides
- AC 1 defined: live RELOAD of the active skin file on edit (edit skins/<active>.yaml → StyleListeners fire, screen redraws — test writes the file and asserts tview.Styles changed, no k8s mocks); `:skin <name>` live SWITCH is t3_6's command port (named there). reactive default stays false in v1; docs note it.
- AC 2 re-pointed: stock-skin compat is ALREADY green (validator_test.go walks all 45); the real gate = the 5 new g1t skins pass the dir-walk + a g1t-tuned skin sets every new git-view key (field-equality assertions). Skin filenames without underscores.
- Additive schema rule: new git-view keys (diff add/del/context, graph lane palette, chart series colors) land under k9s.views/... ADDITIVELY with matching skin.json entries; the `k9s:` skin root stays (see f5 ruling); tokyonight = port from d4s (not in this tree's 45).
- Reload test rewritten against the git-era Configurator; per-context skin tier → per-repo (g1t.yml in the worktree) or dropped — decided at t1_6.
- --invert: table test (each skin × invert → no colour equals its non-inverted value, luminance order flips). Estimate 8h → 10h.

## Summary of Changes
Three commits on feat/skins (stacked on the writeflows tip): (1) 5 g1t skins shipped — default (git-tuned stock), dracula, gruvbox-dark (tuned), nord (tuned), tokyonight (ported palette) — with ADDITIVE git-view style keys (views.graph.lanes for t5_2's coloring, views.diff add/del/context) landed in skin.json in the same commit; the `k9s:` skin root stays (compat ruling); (2) invert handling for the git-view style keys; (3) edit-reload of the active skin pinned by a test (no k8s mocks).

## Proof of Work
- Parent-side gate re-runs (this pass): go build/vet green; repo-wide 22 ok lines; golangci 0 issues.
- Dir-walk validation passes over the 5 new skins (the existing validator test pattern); field-level assertions on the new keys; invert gate = moved + crossed midpoint (measurement recorded — strict total-order reversal is NOT the invert semantics).
- Push verified: git ls-remote origin feat/skins == local HEAD (86e1fc7).
- Deferred to t5_2 (recorded): paint graph lanes from styles.Views().Graph.Lanes; diff rows from styles.Views().Diff.
- Found along the way (recorded for the parent): two latent colour typos in stock gruvbox skins (bgColor: background; #fff in the hard family) — silent terminal-default fallback; stock-skin.yaml lacks info.* keys (harmless). File as a bugs-epic draft if the stock skins matter for g1t users.
Residual: none for this bean.
