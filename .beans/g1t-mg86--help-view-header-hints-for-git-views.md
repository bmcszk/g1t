---
# g1t-mg86
title: Help view + header hints for git views
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T23:48:18Z
parent: g1t-4zgh
blocked_by:
    - g1t-0ogr
---

Part of the **g1t rewrite** program (Help view + header hints for git views).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local: help view + ui/menu.HydrateMenu(Hints()) (browser.go:709, ui/menu.go:79) — mechanism generic; only content changes. Online: lazygit '?' menu + tig help view as UX canon (parity §1.1/§1.3).

## Scope
- help view reflects git views' KeyActions (bindings, descriptions, dangerous markers)
- header hint bar shows the visible bindings per view

## Acceptance criteria
- [ ] every open git view's ? help lists all visible bindings (snapshot test)
- [ ] header hints update on view switch (manual check recorded)

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why

## Libraries
- tview

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 4h human dev
Measurement: snapshot test + manual check in PoW
Do not touch: KeyActions machinery


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batch-05, 2026-12-05) — operative overrides
- AC 1 rewritten as a table-driven gate: for each git view V, Hints() ⊇ the key set V's bean declares (one row per view) — the single place pinning every view's bindings; fails loudly when a view ships without them.
- AC 2 is already true (Menu.StackPushed/StackTop + PageStack) — made a Menu unit test (push A → assert cells; push B → assert; pop → assert A).
- Dangerous markers: new MenuHint.Dangerous field (~1h, honest) over description convention.
- GENERAL/NAVIGATION tables reviewed for git; table-only entries (Mark/Save/Select Column) routed via Visible/ExtraHints.
- HOTKEYS section sourced from bound Opts.HotKey actions, not the file (double-sourcing fixed). "Header hint bar" = the menu column. Estimate 4h → 6h.

## Summary of Changes
Two commits on feat/help-views: (1) the key-set gate over all 11 git views (blackbox test with its own GVR→constructor table + 11-row key table; require.Len keeps them in step), dangerous-key set per view, menu-column stack pins (AC 2 as a Menu unit test over StackPushed/Popped/Top), GENERAL/NAVIGATION/extras/hotkeys pins — Mark/Save/column-select surfaced via ExtraHints; (2) MenuHint.Dangerous carried through the hints chain (keyActionDanger → help view + menu column), routing through ClearDanger for read-only mode; HOTKEYS section sourced from bound Opts.HotKey actions (double-sourcing fixed); "menu column" terminology in tests + log.

## Proof of Work
- Parent-side gate re-runs (this pass): go build/vet green; repo-wide 20 ok lines; golangci 0 issues.
- RED baseline recorded pre-fix (dated); the gate pins every git view's declared keys.
- Push verified: git ls-remote origin feat/help-views == local HEAD (ea88832).
- Known limits: the gate carries its own 11-row table (a 12th git view means adding a row — require.Len enforces it); read-only ClearDanger path untested in git-view tests (k9s-era mechanism, compiles + routes).
Residual: none for this bean.
