---
# g1t-f2sk
title: g1t v1 — k9s-style git TUI with tig/grv/lazygit parity
status: draft
type: milestone
priority: normal
created_at: 2026-12-04T12:06:25Z
updated_at: 2026-12-04T13:53:57Z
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


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## DECIDED amendment (write-back 2026-12-05)
- Base tiebreak recorded: in-place fork wins over k9s-architecture.md §6's greenfield-with-transplants because the drop is already custody (b936a63), upstream tracking and its 25.2k test LOC stay valuable, and d4s-evaluation.md §5 ranks k9s-fork first for exactly this bar; the compile-valley risk §6 names is mitigated by making the strip ONE atomic early task (t1_2, delete-only) before any git code lands.
- Baseline numbers are a research-pass snapshot, not a gate — no AC hangs on them.

## Acceptance criteria (added at write-back; mechanical child-gates)
- [ ] j8ne AC 1-4 met
- [ ] 08fe has no critical open child
- [ ] deq5 has no child promoted to a gosw blocker
- [ ] 5l8m remote decision resolved (origin pushed or dated owner-decision note)
- [ ] v1.0.0 tagged or the no-tag decision recorded, with the reviewed screenshot set (c0ke AC 2)

## Triage (update)
brainer pass DONE 2026-12-04/05 — nine batches, all 35 entries verdicted via pi_launch/_brainer RPC; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`. Roll-up: 34 NEEDS-WORK (body defects, fixed/conformed in the write-back appends), 1 TRIAGED-OK (08fe). Milestone cannot complete until the child gates above are green.
