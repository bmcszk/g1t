---
# g1t-r5l4
title: Interactive rebase suite
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-05T06:18:44Z
parent: g1t-62st
blocked_by:
    - g1t-om2c
---

Part of the **g1t rewrite** program (Interactive rebase suite).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Online: lazygit interactive rebase — e/i start, s squash, f fixup, S autosquash, r reword, d drop, ctrl+j/k reorder, B mark base for --onto (parity §1.3). Mechanism: g1t owns GIT_SEQUENCE_EDITOR and renders the todo list as an editable view; abort/continue/skip menu.

## Scope
- rebase todo view over `git rebase -i` with owned GIT_SEQUENCE_EDITOR; actions per line: pick/reword/edit/squash/fixup/drop + reorder
- autosquash: mark fixup targets (ctrl+f find-base from lazygit), S apply-fixups
- conflict path: pause UI → resolve in status view → continue/abort/skip menu

## Acceptance criteria
- [ ] fixture scenarios: reorder 3 commits, squash 2, fixup with autosquash, reword — final trees asserted vs expected
- [ ] conflict during rebase → resolve via status view → continue completes (test)
- [ ] abort restores pre-rebase state exactly (test)

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- git rebase -i + GIT_SEQUENCE_EDITOR

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 16h human dev
Measurement: scenario suite + green gates
Do not touch: git's rebase state machine (.git/rebase-merge) — never hand-edit


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batch-06, 2026-12-05) — operative overrides
- Sequence-editor process model DECIDED: re-entry subcommand `g1t sequence-editor <todo>` under Suspend (the in-app page is impossible — tview's Suspend is blocking); the subcommand is the testable unit (golden todo in → edited todo out; reorder/squash/fixup/drop/reword asserted as todo-text diffs); cmd/ joins the touched paths.
- "Rebase in progress" state gets a home: repo-level OpState{Kind, Step} on the git accessor (shared with t4_3's merge/cherry-pick states — ONE model, ONE ShowSelection menu, per-kind command table covering merge/rebase/cherry-pick/revert); read via git status porcelain v2 (never open .git/rebase-merge — reading status via git is allowed).
- --onto / B marking DROPPED to v1.x (parity lists it only in the keybinding table).
- Autosquash redefined: pass --autosquash and render git's pre-marked fixup! lines read-only; ctrl+f find-base moves to t3_2/v1.x.
- AC 1 = table-driven goldens over one fixture (%H %P %s + tree hash per scenario) with tests injecting a fixed-string editor, no TTY. AC 3 = HEAD + write-tree + stash-list equality before/after abort, with a dirty-tree REFUSE precondition (p69m's).
- Estimate 16h → **20h human dev**; the om2c edge stays as deliberate serialisation.

## Summary of Changes (continuation + salvage, 2026-12-05)
Two runs, one deliverable. Run 1 (wall-killed at 4h, 231 tool calls): committed internal/sequence (todo editor, 768 lines) + d78970e; left 13 uncommitted WIP files (compiling). Run 2 (salvage continuation, contract t4_2b): audited all 13 WIP files against the original contract; landed 437014c (gitops: start/finish/abort interactive rebase — rebase kind read via git rebase --show-current-patch + marker refs through rev-parse, never .git/rebase-merge; step commands run attached so --continue's message editor gets the terminal; dirty-tree refuse preconditions) and c84695d (view: rebase from the commits view + finish/abort/skip through the OpState menu on the status view landing). Goldens folded into one table over one fixture (reorder-3 / squash-2 / fixup+autosquash / reword) with a CORRECTED oracle: the reword row pins the commit's PATCH is unchanged, not its tree (a legit tree change; the prior draft's HEAD^{tree} comparison was vacuous). E2E recording race RED→GREEN (the wait, not the app). Autosquash via --autosquash with pre-marked lines read-only; ctrl+f find-base deferred to v1.x (recorded).

## Proof of Work
- Parent-side gate re-runs (this pass): go build/vet green; repo-wide suite 21 ok lines; golangci 0 issues; TestRebaseGoldens 4/4 subtests PASS.
- Salvage discipline: inherited-state audit in the lane log; nothing reset; WIP folded into honest commits; salvage patch on file.
- Push verified: git ls-remote origin feat/rebase-suite == local HEAD (c84695d).
Residual: none for this bean.
