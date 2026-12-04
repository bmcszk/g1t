---
# g1t-7jza
title: Branches, remotes, tags views
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T12:06:27Z
parent: g1t-4zgh
blocked_by:
    - g1t-p69m
---

Part of the **g1t rewrite** program (Branches, remotes, tags views).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Online: lazygit branches panel (space checkout, n new, d delete, r rebase-onto, u upstream, R rename) + tags panel (space checkout, n, d, P push) (parity §1.3); grv RefView ops (c checkout, b/B create, t/T tag, D delete, p push) (parity §1.2).

## Scope
- git/branches view: local+remote sections, current-HEAD marker, space checkout, n create, d delete (confirm, local/remote variants), R rename, u upstream set
- git/remotes view: remotes + their branches, fetch/push/prune actions
- git/tags view: create (light/annotated), delete, push, checkout

## Acceptance criteria
- [ ] fixture-repo tests: create→checkout→delete branch; annotated tag create/delete; remote push/prune
- [ ] destructive ops confirm; current-branch checkout is refused with a clear flash message
- [ ] green gates

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- internal/git write ops

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 12h human dev
Measurement: fixture integration tests + green gates
Do not touch: checked-out worktree safety (never delete HEAD branch)
