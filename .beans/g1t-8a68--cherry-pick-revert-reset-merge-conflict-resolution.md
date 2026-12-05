---
# g1t-8a68
title: Cherry-pick, revert, reset, merge + conflict resolution
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-05T06:56:58Z
parent: g1t-62st
blocked_by:
    - g1t-7jza
---

Part of the **g1t rewrite** program (Cherry-pick, revert, reset, merge + conflict resolution).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Online: lazygit — C/V cherry-pick clipboard (multi-commit), t revert, g reset soft/mixed/hard, M merge + conflict options (pick hunk/both, undo resolution, abort/continue/skip) (parity §1.3). grv merge/rebase exist but no conflict UI (parity §1.2) — g1t goes further.

## Scope
- cherry-pick: multi-commit selection → sequential picks; conflict path to the resolver
- revert single/multi; reset menu soft/mixed/hard (+ upstream reset gated)
- merge regular/squash/no-ff menu; conflict resolver: per-file hunk picker (take ours/theirs/both), undo resolution, abort/continue

## Acceptance criteria
- [ ] fixture tests: cherry-pick 2 commits across branches; revert; reset --soft/mixed/hard each verified against expected index/tree
- [ ] planted conflict resolved via hunk picker → merge completes; abort path clean
- [ ] green gates

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- git merge/revert/reset plumbing

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 16h human dev
Measurement: fixture scenario suite
Do not touch: MERGE state files — operate only via git commands


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batch-06, 2026-12-05) — operative overrides
- SPLIT DECISION: kept as one task, estimate 16h → **22h human dev** (four op families + resolver; three host views); revisit at wave-4 dispatch.
- grv claim corrected: merge with conflicts SHOWN but no resolver; no cherry-pick/revert/reset bindings.
- Cherry-pick order = ancestry via `git rev-list --reverse` (GetSelectedItems is UnsortedList); non-contiguous selection = N ordered picks, each with its own conflict stop. Keys: Shift-C copy / Shift-V paste (lowercase c is k9s Copy on every Browser view; t3_2 rebinds it to commit on status).
- Reset gating: --hard and upstream reset behind ShowConfirmAck with the ref in the accept string; --soft/--mixed plain confirm; never clean; dirty-tree refuse for --hard.
- Conflict resolver is a conflict-MARKER parser (<<<<<<< blocks → {base?, ours, theirs} → chosen combination → git add; undo resolution = git checkout -m <file>), NOT a patch transformer — nothing shared with t4_1's patch code.
- Merge menu adds --ff-only. One OpState{Kind} model + one menu shared with t4_2 (command table per kind: merge/rebase/cherry-pick/revert).
- AC 1/2 handler-level: rev-parse HEAD / write-tree / status --porcelain assertions; abort-clean = porcelain empty + HEAD/index/tree equal to pre-merge.

## Summary of Changes
Seven commits on feat/cherry-merge (stacked on the rebase tip): gitops cherry-pick/revert in ancestry order (rev-list --reverse; non-contiguous = N ordered picks with per-pick conflict stops); merge with the menu mode (regular/squash/no-ff/--ff-only); reset soft/mixed/hard with the gate each mode deserves (--hard + upstream behind ShowConfirmAck with the ref in the phrase; never clean; dirty-tree refuse); the conflicted-file resolver — a marker-line block parser ({base?,ours,theirs}) with per-block selection through the chooseThen seam (preview text per row; one dialog per block rather than a side-by-side modal — fewer new widgets, same seam); undo resolution = git checkout -m <file>; view wiring: Shift-C copy / Shift-V paste on commits, Shift-T revert (t = View Tree since t3_1 — deviation disclosed below), g reset menu on commits, M merge menu on branches, resolver on status; all inside the ONE OpState menu + per-kind command table from t4_2. E2E recording: cherry-pick across two branches through the real app (760bc1f).

## Proof of Work
- Parent-side gate re-runs (this pass): go build/vet green; repo-wide suite 21 ok lines; golangci 0 issues.
- TDD: RED dated per op family; resolver pinned over a planted merge conflict (631b4d2); each reset mode asserted via rev-parse/write-tree/porcelain; abort path = porcelain empty + HEAD/index/tree equal to pre-merge.
- Push verified: git ls-remote origin feat/cherry-merge == local HEAD (760bc1f).
- Disclosed deviations for the owner: (1) revert = Shift-T (t is taken by View Tree; moving it onto t would re-home the tree binding — say the word); (2) resolver dialog = one block at a time with previews, not a side-by-side modal.
Residual: none for this bean.
