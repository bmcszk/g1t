---
# g1t-c0ke
title: 'Polish and beauty: skins, icons, pulse/xray, extensibility, docs'
status: draft
type: feature
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T13:53:57Z
parent: g1t-j8ne
---

Part of the **g1t rewrite** program (Polish and beauty).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local: skins engine fully domain-agnostic (config/styles.go:481-828, fsnotify hot reload ui/config.go:155); ~30 stock skins ship in skins/; tchart sparkline/gauge (700 LOC, generic); xray TreeNode mechanics generic (k9s-architecture.md §5); views/jumps/plugins YAML systems domain-agnostic; gojq custom columns (render/cust_cols.go:288). Online: beauty bar = lazygit polish on tcell (gocui-on-tcell precedent, stack-git-tui.md §b); d4s ships 6 embedded skins incl. dracula/gruvbox/nord/tokyonight (d4s-evaluation.md §2).

## Scope
- skins: port + ship 5 g1t skins, hot reload verified
- nerd-font icons + lipgloss chrome + graph color gradient
- pulse view (repo health dashboard) + xray (commit DAG)
- views.yaml custom columns / jumps.yaml rules / plugins.yaml git env vocab / g1t.yml schema
- README + docs rebrand with screenshots

## Acceptance criteria
- [ ] all child tasks completed with gates
- [ ] screenshot set (README) reviewed by owner as 'more beautiful than k9s' or iterated

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/communication/SKILL.md` - reply/doc shape law for user-facing docs

## Libraries
- lipgloss
- tchart
- fsnotify
- yaml.v3
- gojq

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 42h human dev
Measurement: children's gates + owner review of screenshot set
Do not touch: k9s skin YAML schema compat (users' skins should keep loading)


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batches 07-08, 2026-12-05) — operative overrides
- Estimate: children 8+8+14+10+4 = 44h + **4h screenshot-set/iteration time-box** = **48h human dev**; AC 2 owner review is a gate with the time-box written in (one iteration round; further polish files a follow-up bean).
- Screenshot set = ONE reproducible artefact (`go run ./hack/shots` + testdata/screenshots/ against the deterministic fixture), consumed by both the owner review and the README (t5_5) — never re-captured twice.
- Schema compat ruling (cross-bean, applies to t5_1/t5_2/t5_4): config root `k9s:` → HARD RENAME to `g1t:` (struct + k9s.json + validator + fixtures in one commit; XDG dir moves with AppName so no transplanted file is read anyway); the SKIN root `k9s:` STAYS with new keys added ADDITIVELY (new keys land in skin.json in the same commit; existing keys never renamed) — stock k9s skins keep loading.
- 45 stock skins (not ~30); "fully domain-agnostic" corrected: style tree generic, resolution path has a k8s context tier (t1_6 handles it).
- t5_5 ordering contract: text lands first; screenshots captured in a second commit after t5_1/t5_2/t5_3.
