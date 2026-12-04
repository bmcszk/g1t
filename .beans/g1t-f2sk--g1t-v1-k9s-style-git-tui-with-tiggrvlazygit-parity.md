---
# g1t-f2sk
title: g1t v1 — k9s-style git TUI with tig/grv/lazygit parity
status: draft
type: milestone
priority: normal
created_at: 2026-12-04T12:06:25Z
updated_at: 2026-12-04T12:06:25Z
---

## Program goal
Transform the k9s v0.50.9 drop (this repo, Apache-2.0) into **g1t**: a k9s-like terminal UI for git with functionality parity to tig, grv and lazygit — lazygit-class write operations, tig-class browse/search, grv-class composable views — driven by the k9s grammar (`:view` command bar, resource tables, drill-down, aliases, hotkeys, skins, plugins).

## DECIDED (2026-12-04; evidence in `.hermes/lane/g1t-plan/research/`)
- **Base**: fork the k9s drop in place (custody commit b936a63), strip the k8s domain, keep the generic shell. d4s (jr-k/d4s) = reference read only, not a fork base (zero tests, no alias/hotkey/plugin YAML systems, concrete GetDocker() seam).
- **Git engine**: shell out to the git CLI, lazygit-style (porcelain/NUL formats, `--version` gating, streaming with kill-on-navigate). go-git only for test fixtures; git2go rejected (unmaintained binding + CGO).
- **UI**: stay tview/tcell; converge derailed forks onto upstream rivo/tview + gdamore/tcell/v2; extend the k9s skin engine for the beauty bar; tview TableContent for virtualized tables.
- **Parity core**: lazygit's operation surface + tig's browse/search discipline + grv's tabs/query-language ambitions; k9s command grammar on git resources.
- **Wave order**: bootstrap → git data layer → core views → write flows → polish/beauty.
- **Session law**: exactly one epic in progress (the goal epic); bugs/tooling parked as drafts.

## Baseline numbers (2026-12-04)
- Drop: 315 non-test .go files, 51,355 LOC + 25,200 test LOC; module `github.com/derailed/k9s`; go 1.26.10; k9s v0.50.9 fork point (change_logs).
- Generic shell ≈19-20k LOC transplantable; k8s-bound ≈24-25k LOC stripped (k9s-architecture.md §4).
- Parity targets: tig 2.6.1 (2026-06-13), grv 0.3.2 (dormant since 2019-03), lazygit 0.67.0 (2026-12-02).

## Triage
brainer pass owed (milestone verdict lands last, after child scopes verify).
