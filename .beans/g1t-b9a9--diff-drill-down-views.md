---
# g1t-b9a9
title: Diff drill-down views
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T22:49:00Z
parent: g1t-4zgh
blocked_by:
    - g1t-kvtd
---

Part of the **g1t rewrite** program (Diff drill-down views).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local: k9s yaml/describe drill pattern (browser refreshActions 685-688) maps to diff drill; model1 Renderer per view. Online: lazygit main diff pane with secondary staged context + tab switching; tig diff view = commit message + diffstat + diff (parity §1.1/§1.3).

## Scope
- commit diff view: message + diffstat + diff body (from t2_5 pipeline); hunk navigation left/right
- file diff view from status/files rows; staged vs unstaged context switch
- diff knobs surfaced: context size [/], word-diff, whitespace toggle

## Acceptance criteria
- [ ] open diff from commits and status views; knobs visibly change rendering (screenshot pair)
- [ ] large diff (5k+ lines) renders without blocking UI (async load test)
- [ ] green gates

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why

## Libraries
- internal/git diff pipeline

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 8h human dev
Measurement: screenshot pair + async load test
Do not touch: diff output parsing from t2_5 (consume, don't fork)


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batches 03/05-06, 2026-12-05) — operative overrides
- Widget DECIDED: row-per-line table (one DiffLine per row, ID file:lineno) so / filter works over diff lines and t4_1 gets GetSelectedItems/SpanMark for free; region-TextView is the fallback only for huge diffs — chunked append on the fork's TextView.Write is the mitigation, owned here.
- AC 2 measurable: first paint within one refresh cycle with the first ≤500 lines; the rest appended in chunks without a visible stall (assert Application.Draw called ≥k times during load); consumes t2_5's streaming DiffLine channel.
- Staged vs unstaged = ViewerToggleOpts TOGGLE (PageStack has no split panes) — not a side-by-side pane.
- DiffOpts{Context int, WordDiff bool, IgnoreWS bool} is THIS view's struct; t2_5 owns parsing each mode.
- Screenshot pair is PoW evidence, not the gate; the gate is a render golden per knob setting.

## Summary of Changes
Four commits on feat/view-diff (stacked on the refs tip): the diff view (git/diff registered viewer; enterCommitDiff as the commits enterFn; one openDiff seam for commit/worktree patches) with hunk walk (left/right over hunk-header rows), knobs (`[`/`]` context, `w` word-diff, `W` ignore-ws, `t` staged toggle) on DiffOpts; chunked patch painting keeping the newest load; a view-claims-key mechanism (a non-shared view binding wins over a shared app shortcut); the diff renderer on the shared base (OLD/NEW/TEXT header, kind-keyed coloring). Five render goldens under internal/view/testdata/diff/. Space/v/Enter left free for t4_1 (line selection/staging) with GetSelectedItems/SpanMark from the row-per-line table.

## Proof of Work
- Parent-side gate re-runs (this pass): go build/vet green; repo-wide 19 ok lines; golangci 0 issues.
- RED dated per behavior; goldens per knob setting (context3, context1, worddiff, ignorews×2).
- Push verified: git ls-remote origin feat/view-diff == local HEAD (8f8e172).
- Known limits (lane log): gitpipe returns slices (goroutine fetch + chunk paint, not a live channel); DiffStaged/DiffWorktree take no path (file diff slices the worktree block; untracked → "No diff"); ShowCommit takes no DiffOpts (diffstat line stays plain); word-diff rows carry git's plain [-…-]/{+…+} markers as t2_5 parses them.
Residual: none for this bean.
