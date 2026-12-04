---
# g1t-f1sm
title: Pulse view (repo health) + xray (commit DAG)
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T13:53:57Z
parent: g1t-c0ke
blocked_by:
    - g1t-mf4y
---

Part of the **g1t rewrite** program (Pulse view (repo health) + xray (commit DAG)).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local: pulse = tchart dashboard fed by model.Pulse HealthChan/MetricsChan (model/pulse.go:43, view/pulse.go:496,511); xray = model.Tree + TreeNode dependency graph (xray/tree_node.go:138) — mechanics generic, content k8s (k9s-architecture.md §5).

## Scope
- pulse: sparklines/gauges for ahead/behind, dirty files, stash count, unpushed branches, recent commit rate; drill-in to source views
- xray: commit DAG tree (branch→merge structure), file→history tree; filter + goto preserved

## Acceptance criteria
- [ ] pulse renders live on this repo and updates after a commit (test + screenshot)
- [ ] xray renders the DAG; enter drills to commits (manual check recorded)
- [ ] green gates

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why

## Libraries
- tchart

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 12h human dev
Measurement: screenshot + live-update test
Do not touch: tchart package (consume as-is)


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batch-08, 2026-12-05) — operative overrides
- Repo-summary accessor ADDED to scope (no upstream produces it): ahead/behind vs @{u} (rev-list --left-right --count), dirty count (status --porcelain), stash count, unpushed branch count (for-each-ref --no-merged), commits/7d — one dao.Accessor on the git Factory shape, refreshed by t2_4's watcher; upstream-missing = NA with legend fallback.
- Pulse model = HealthChan only (MetricsChan/HasMetrics/metrics-server path dies with the strip); series renamed {Label, Value}.
- DAG model DECIDED: first-parent chain with merge commits expandable to their second parent (TreeNode stays single-parent); file→history scoped to a flat commit-touching-path list, not hunks; consumes t2_2's %P output (one loader, two views with t3_1's graph column).
- AC 1 split: fixture-driven chart test (fake Factory, assert Graphable count + legend) + watcher-driven update test (fake watcher fires → PulseChanged → Add called); screenshots are PoW. AC 2 = enterFn(sha) test on a fixture DAG with a merge.
- Drill-in = map[series]target lookup (dirty→status, ahead/behind+unpushed→branches, stash→stashes, commit-rate→commits); not client.NewGVR(id).
- Chart series colours: additive skin keys k9s.views.charts.resourceColors.<series> via t5_1. blocked_by edges ADDED: t3_6 (:pulse/:xray dispatch), t3_1 kept. Estimate 12h → 14h.
