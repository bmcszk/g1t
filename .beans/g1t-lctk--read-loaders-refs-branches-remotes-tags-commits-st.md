---
# g1t-lctk
title: 'Read loaders: refs, branches, remotes, tags, commits, status, stash'
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:25Z
updated_at: 2026-12-04T18:02:58Z
parent: g1t-jqse
blocked_by:
    - g1t-z7jn
---

Part of the **g1t rewrite** program (Read loaders: refs, branches, remotes, tags, commits, status, stash).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Online: lazygit loader set (stack-git-tui.md §a2): branch_loader, commit_loader, tag_loader, worktree_loader, stash via `git stash list`. Git plumbing: `for-each-ref --format`, `log --format` + `--graph`, `status --porcelain=v2` (NUL), `stash list --format` (git ≥2.18 for stash push; gate it). Local: accessor registry shape (dao/accessor.go:10-47 pattern, k9s-architecture.md §3).

## Scope
- row types + loaders: branches (local/remote/head), remotes, tags, commits (log with refs/graph markers), status (staged/unstaged/untracked), stashes
- register accessors under resource addresses: git/branches, git/remotes, git/tags, git/commits, git/status, git/stashes
- golden-file tests against this repo + a crafted fixture repo

## Acceptance criteria
- [ ] each loader returns parsed rows on a fixture repo (golden tests committed)
- [ ] accessor lookup resolves every git/* address (test mirrors dao accessor registry)
- [ ] build + vet + tests green

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- internal/git (t2_1)

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 12h human dev
Measurement: golden tests + registry lookup test; green gates
Do not touch: loader output shape stability (views bind to it)


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Triage (brainer batch-03, 2026-12-05)
brainer verdict NEEDS-WORK — headline fixes (operative edits land at this task's wave-2 promotion pass): AC 2 must cover three registries + the IsK8sRes classification ruling; six renderers added to scope or the task splits (16h); goldens use a pinned fixture repo, never "this repo"; z7jn/lctk parser boundary stated (fields→rows); stash-push version note moves to t2_3. Report: `.hermes/lane/g1t-plan/triage/batch-03.md`.

## Summary of Changes
Two commits on feat/git-loaders (stacked on the git-core tip): (1) worktree-scoped version cache (one --version probe per worktree, shared across loaders, failures not cached); (2) read loaders + row types + dao accessors for the six addresses git/{branches,remotes,tags,commits,status,stashes} — registry now resolves all six. Row contracts views bind to: BranchRow{Ref,Name,Section,Head,Upstream,Ahead,Behind,OID,Subject}, RemoteRow, TagRow, CommitRow{SHA full,Parents,Refs,Author,Date,Subject}, StatusRow, StashRow. Goldens under internal/dao/testdata/git/ built from a real-git fixture (fixed dates, pinned user.*).

## Proof of Work
- Parent-side gate re-runs (this pass): go build/vet green; go test green (16 ok lines); golangci-lint whole repo: 0 issues.
- RED-first per loader (dated in the lane log); accessor-registry lookup test mirrors the dao registry.
- Push verified: git ls-remote origin feat/git-loaders == local HEAD (6615d89). The dirty-tree pre-push hook refused the first push (parent's 10 pre-existing .beans/ files) — worker stashed exactly those, pushed (full suite green), popped, verified count-10 restoration. Disclosed; no hook bypass.
- Lint fixups done at the cause (goconst, gocritic hugeParam by pointer, gosec 0600+chmod): no suppressions.
- Deferred to consumers (lane log): renderers/headers, commit diff drill Get, reflog/tree/blob loaders (t3_5 owns), commit load cap knob.

Residual: none for this bean; loaders buffer Output (bounded by nature) — t2_1 streaming is for the diff/log pipelines (t2_5).
