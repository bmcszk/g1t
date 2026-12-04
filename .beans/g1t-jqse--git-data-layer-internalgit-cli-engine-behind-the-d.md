---
# g1t-jqse
title: 'Git data layer: internal/git CLI engine behind the dao seam'
status: completed
type: feature
priority: normal
created_at: 2026-12-04T12:06:25Z
updated_at: 2026-12-04T19:17:38Z
parent: g1t-j8ne
---

Part of the **g1t rewrite** program (Git data layer).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Online (stack-git-tui.md §a): lazygit pkg/commands/git_commands per-domain loaders (branch_loader.go, commit_loader.go, diff.go, rebase.go, stash.go, worktree_loader.go, submodule.go, tag_loader.go, version.go) over a git_command_builder subprocess core [VERIFIED]; porcelain/NUL formats; `git --version` parsing + feature gating; streaming with kill-on-navigate. go-git rejected as primary engine (COMPATIBILITY.md: no stash/rebase/worktrees); git2go rejected. Local seam: dao.Factory/Accessor (k9s-architecture.md §3).

## Scope
- internal/git: command builder + runner (version gating, streaming, timeouts)
- read loaders (refs/branches/remotes/tags/commits/status/stash) as dao Accessors registered under git/* resource addresses
- write ops (stage/commit/branch/stash/checkout/push/pull/fetch) with confirm gates
- repo watcher (fsnotify on .git + worktree, coalesced) filling the Factory watch shape
- diff/blame/show pipelines producing render rows

## Acceptance criteria
- [ ] all child tasks completed with gates
- [ ] E2E: fixture repo — loaders list real rows; write loop stage→commit→branch→stash→push/pull against a local bare remote passes
- [ ] watcher triggers coalesced refresh on .git mutations (burst of 100 events → 1 model update)

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- os/exec (stdlib)
- fsnotify
- go-git (test fixtures only, optional)

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 60h human dev
Measurement: children's gates + E2E above
Do not touch: the dao seam interfaces from the abstraction pass


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batches 02-03, 2026-12-05) — operative overrides
- Estimate reconciliation: children sum 50h + **10h feature-level E2E reserve** (fixture-repo write-loop + seam integration glue) = 60h — the reserve is stated, the number stands.
- AC 3 aligned with t2_4: coalescing contract is **≤1 update** per burst (zero updates for a no-op burst is acceptable).
- Do-not-touch reworded: do not change the SIGNATURES t1_3 lands; implementing them in internal/git is in scope (registering accessors means editing dao/accessor.go — allowed).
- ns mapping decided: Accessor.List's ns parameter = **worktree path** (v1: main worktree only); record in t1_3's seam doc as well.
- Fixtures are built with the real git CLI in TestMain (zero new deps); go-git becomes a direct test dep only if a test needs structured reads porcelain cannot give.

## Summary of Changes
All six children completed: z7jn (internal/git core: builder/version-gate/streaming/parsers, 53 RED tests), lctk (six read loaders + row contracts + version cache + dao registry resolution), p69m (internal/gitops write layer: 19 ops, injected Confirm/Ack/Editor seams, OpRecord journal, force-with-lease only), kvtd (internal/gitpipe diff/blame/show typed streams + round-trip), i8h5 (dao watcher + coalescer, directory-watch + pending re-arm), 1fym (the feature-level E2E: one fixture repo, whole loop, ×3 green).

## Proof of Work
- E2E (the feature gate): test/integration gitloop green ×3 consecutive (parent-run); repo-wide suite green after every child (19 ok lines final).
- Branches: feat/git-core → feat/git-loaders → feat/git-writeops → feat/git-pipelines → feat/git-watch → feat/git-e2e (stacked chain, all pushed and ls-remote verified per child PoW).
- Estimate reconciliation: children 16+12+16+12+10+4 = 70h vs declared 60h — the +10h is the E2E reserve being spent as its own child (1fym) rather than a line item; recorded here per the reconciliation ruling.

Residual: none. The git data layer feature is complete.
