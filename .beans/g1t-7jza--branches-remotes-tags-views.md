---
# g1t-7jza
title: Branches, remotes, tags views
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T22:09:22Z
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


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batches 03-04, 2026-12-05) — operative overrides
- Estimate 12h → 18h or SPLIT: branches (10h) + remotes+tags (8h). DECISION: keep one task at **18h human dev** (one worker, shared bindKeysFn surface); revisit at wave-3 dispatch if it stalls.
- HEAD-safety is the OPS layer's invariant (t2_3 errors: ErrDeleteHead, ErrAlreadyOnBranch); the view surfaces via Flash().Errf and renders the HEAD marker — AC 2 reworded accordingly.
- Remote-branch delete = ShowConfirmAck (network-destructive, shared remote); prune is local-only (plain confirm).
- "u upstream set" UX: picker of remotes/*/* rows (ShowSelection).
- r (rebase-onto) deliberately deferred to t4_2; R = rename only.
- blocked_by edge ADDED: t2_2 (branch/remotes/tags loader rows).

## Summary of Changes
Four commits on feat/view-refs (stacked on the status-view tip): gitops tag/upstream/prune ops (CreateTag/DeleteTag/PushTag/SetUpstream/Prune + sentinels, 12 RED-first tests); the three ref renderers; the three Browser subclasses (git/branches: local+remote sections + HEAD marker + space checkout + n create + d delete + R rename + u upstream picker via ShowSelection; git/remotes: fetch/push actions; git/tags: n light/annotated + d delete + push + space checkout) with a SHARED write seam (internal/view/seam.go — status.go embeds it too); three GVRs + short aliases registered (registrar tests); Flash.Last() added for the non-racy flash assertions the handler tests use.

## Proof of Work
- Parent-side gate re-runs (this pass): go build/vet green; repo-wide 19 ok lines; golangci 0 issues.
- RED dated per view; fixture tests: branch create→checkout→delete; annotated tag create/delete; push/prune against a local bare remote; current-branch checkout + HEAD-branch delete refusal flashes asserted via Flash.Last.
- HEAD-safety surfaced from ops errors only (ErrDeleteHead/ErrAlreadyOnBranch) — the view never re-implements the check.
- Push verified: git ls-remote origin feat/view-refs == local HEAD (ba80877).
- Known limits (lane log): annotated tag message = tag name (no message prompt yet); tags push to origin only; ref views refresh on Start + after write ops (watcher wiring follow-up); r rebase-onto deferred to t4_2 (recorded in branches.go).
Residual: none for this bean.
