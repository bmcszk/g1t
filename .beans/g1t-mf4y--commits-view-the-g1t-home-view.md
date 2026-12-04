---
# g1t-mf4y
title: Commits view (the g1t home view)
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T13:53:57Z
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
