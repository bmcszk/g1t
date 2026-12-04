---
# g1t-mf4y
title: Commits view (the g1t home view)
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T21:11:06Z
parent: g1t-4zgh
blocked_by:
    - g1t-lctk
---

Part of the **g1t rewrite** program (Commits view (the g1t home view)).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local: Browser generic flow (browser.go Init/enterCmd) + colorer registration via model.Registry; ui.Table.Update path (ui/table.go:425). Online: tig main view = one-line log + graph + refs (parity §1.1); lazygit commits panel with graph style knob (Config.md commitGraphStyle).

## Scope
- git/commits Browser view with columns: graph, hash, subject, refs badges, author, date
- colorers (HEAD/branches/tags highlights), enter→diff drill-down, `/` search + n/N
- virtualized table via tview TableContent for large logs (load cap + stop-loading key like tig z)

## Acceptance criteria
- [ ] opens as default view in this repo; graph + refs render (screenshot)
- [ ] enter opens the commit diff; back returns with selection preserved
- [ ] search filters; load cap honored on a 10k+ commit repo (test with generated fixture)

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- tview TableContent
- internal/git commits loader

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 10h human dev
Measurement: screenshot + interaction test + green gates
Do not touch: Browser core flow (bind via registrar/extender pattern)


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batches 03-04, 2026-12-05) — operative overrides
- "Default view = git/commits" is OWNED HERE (one line in config defaults + the first-view branch of defaultCmd) — batch-04's ownerless gap closed.
- Virtualization deferred: TableContent is upstream-tview only (dufu dependency); v1 ships the LOAD CAP (log -n cap + stop-loading key) and the cap satisfies AC 3; TableContent virtualization is a v1.x follow-up.
- Graph column: rendered from parent SHAs (t2_2's %P output), NOT parsed from log --graph output; row ID = FULL SHA (delta coloring keys on row.ID; short SHAs collide).
- AC 2 scoped to the enterFn seam (enter calls enterFn with the selected SHA; back restores selection via PageStack) — parallelizable with t3_4; no blocked_by added.

## Summary of Changes
Seven commits on feat/view-commits (stacked on the E2E tip): git.OpenWorktree root resolution (+test); internal/render/graph.go lane assignment from parent SHAs (Lane exposed for t5_2 coloring); internal/render/commit.go six-column renderer + ref-ranked colorer; internal/view/commits.go — the Commits Browser subclass (cap 300, `z` stop-loading, enter seam, hidden ORDINAL sort column, 12 behaviour tests incl. a 12000-commit page); defaultCmd opens git/commits inside a repo (homeCmd; dead ctxCmd removed); missing-diff-seam flashes instead of panicking; render-error propagation. Registrar registers git/commits.

## Proof of Work
- Parent-side gate re-runs (this pass): go build/vet green; repo-wide suite 19 ok lines; golangci 0 issues.
- RED dated per behaviour (log); expectations on real generated repos (fast-import, no mocks) incl. the 12k-commit cap page and the SimulationScreen colorer draw.
- Design finding recorded: model.Table Watch/Refresh are stubs, so the Commits view owns its load path (one git log per load; refresh = Start / z z; watcher wiring is a follow-up under f3's E2E).
- Push verified: git ls-remote origin feat/view-commits == local HEAD (d79076a).
- Known limits (lane log): cap is a view constant (config knob deferred); graph coloring = t5_2; enter flashes when no diff seam is wired (t3_4); model1 regex filter ignores space-containing queries (pre-existing generic behaviour, untouched).
Residual: none for this bean.
