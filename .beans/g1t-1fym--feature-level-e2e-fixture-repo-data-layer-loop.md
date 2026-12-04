---
# g1t-1fym
title: 'Feature-level E2E: fixture repo data-layer loop'
status: completed
type: task
priority: normal
created_at: 2026-12-04T18:57:49Z
updated_at: 2026-12-04T19:17:38Z
parent: g1t-jqse
---

Feature-level E2E for the git data layer (the 10h reserve declared in the Git data layer feature body). One integration test that exercises the whole loop on ONE fixture repo:

## Scope
- fixture repo (t.TempDir, real git, fixed dates) + local bare remote
- loaders list real rows (branches/commits/status/stashes)
- write loop via internal/gitops Ops: stage → commit → branch create/checkout → stash push/pop → push/pull against the bare remote
- watcher: a ref write during the loop fires exactly one Coalescer tick (integration wiring)
- assert final state via git plumbing (rev-parse HEAD, write-tree, status --porcelain) at each step

## Acceptance criteria
- [ ] one `go test` run exercises loaders + write loop + watcher tick in sequence and passes
- [ ] repeated runs green (no cross-test coupling; t.TempDir isolation)

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go rules
- `~/.agents/skills/go-tests/SKILL.md` - test law
- `~/.agents/skills/coding-rules/SKILL.md` - style caps

## Libraries
- internal/git, internal/gitops, internal/dao loaders + watcher

## Triage
brainer pass owed — inherited from the Git data layer feature triage (batch-03 verdicts + write-back rulings; this task IS the declared feature-level E2E reserve).

Estimate: 4h human dev
Measurement: the single E2E test green x3 consecutive runs
Do not touch: production packages — test file(s) only (plus at most a tiny exported hook if the watcher tick needs observability; record any such change in the lane log)

## Summary of Changes
One commit 0b19a33 on feat/git-e2e: test/integration/gitloop_test.go + gitloop_stage_test.go (792 lines) — the data layer end to end on one fixture repo + a real second clone over a local path: loaders list rows; write loop via gitops.Ops (stage → commit → branch create/checkout → stash push/pop → push → pull) with plumbing assertions at each step; watcher wiring proves exactly one coalesced tick per ref write.

## Proof of Work
- Parent-side gate re-runs (this pass): the integration suite green ×3 consecutive runs; repo-wide go test green (19 ok lines, zero failures).
- Known limits (honest, recorded): the tick probe uses the fixed 2s window (~10s test); ChangeKind is observed by trace (the private coalescer path has no expose hook — adding one was declined as production surface); the second clone is real git, not a fake.
- Push verified: git ls-remote origin feat/git-e2e == local HEAD (0b19a33).
- RED: the test was written against the existing API — no production hook was needed (the optional hook clause was not exercised).
Residual: none for this bean; the git data layer feature gate (loaders + write loop + watcher in one run) is now met.
