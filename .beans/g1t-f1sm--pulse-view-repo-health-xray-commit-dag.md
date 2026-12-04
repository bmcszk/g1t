---
# g1t-f1sm
title: Pulse view (repo health) + xray (commit DAG)
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T12:06:27Z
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
