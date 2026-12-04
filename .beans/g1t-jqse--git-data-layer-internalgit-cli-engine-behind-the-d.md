---
# g1t-jqse
title: 'Git data layer: internal/git CLI engine behind the dao seam'
status: draft
type: feature
priority: normal
created_at: 2026-12-04T12:06:25Z
updated_at: 2026-12-04T12:06:26Z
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
