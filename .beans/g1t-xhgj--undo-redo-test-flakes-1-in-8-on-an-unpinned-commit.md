---
# g1t-xhgj
title: Undo redo test flakes ~1 in 8 on an unpinned committer date
status: completed
type: bug
priority: normal
created_at: 2026-12-05T16:15:12Z
updated_at: 2026-12-05T16:23:56Z
parent: g1t-08fe
---

Found by the program E2E (feat-program-e2e, commit 1249242; repro in `.hermes/lane/g1t-plan/e2e-program-wave.log`):

`internal/view/undo_test.go` `TestStatus_ShiftZReplaysTheCommitItTookBack` fails roughly 1 run in 8 on the untouched tree: the redo replay asserts it reproduces the very same commit SHA, but the fixture never pins committer/author dates, so a replay crossing a wall-clock second produces a different SHA. Deterministically reproduced with a 1.1s gap (40-iteration probe).

## Fixing steps
- pin GIT_COMMITTER_DATE/GIT_AUTHOR_DATE in that fixture, OR assert the tree hash instead of the SHA (the recording in the same file already does the latter).

## How to validate
- the test green ×20 consecutive; repo-wide suite green.

## Related beans
- The program E2E "Program E2E: the whole loop on one fixture clone" found it.

## Summary of Changes
One commit 3e090b5 on fix/redo-flake: TestStatus_ShiftZReplaysTheCommitItTookBack's fixture commits now carry pinned GIT_COMMITTER_DATE/GIT_AUTHOR_DATE (t.Setenv before the replay), keeping the SHA assertion at full strength — the assertion was never weakened.

## Proof of Work
- Parent-side gate re-runs (this pass): the pinned test ×20 consecutive green (worker log) + parent re-run ×20: "Go test: 20 passed"; repo-wide suite 24 ok lines; golangci 0 issues (worker) — parent re-run green.
- RED reproduction: the 1.1s-gap probe (40 iterations) showed the failure pre-fix (dated in the lane log).
- Push verified: git ls-remote origin fix/redo-flake == local HEAD (3e090b5; the parent's ledger commit ac8cce4 rides the same branch).
- Notes: the probe script stays uncommitted (a shell fixture, not a unit test — worker's honest call); buildStatusRepo-wide date pinning deliberately not taken (wider change).
Residual: none for this bean.
