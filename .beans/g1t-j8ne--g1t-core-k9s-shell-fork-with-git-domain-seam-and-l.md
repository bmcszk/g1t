---
# g1t-j8ne
title: g1t core — k9s shell fork with git domain seam and lazygit-class ops
status: draft
type: epic
priority: normal
tags:
    - goal
created_at: 2026-12-04T12:06:25Z
updated_at: 2026-12-04T12:06:26Z
parent: g1t-f2sk
---

## Goal statement
g1t v1: the k9s shell (ui / config / view core) running on a git domain — an internal/git CLI engine behind the dao.Factory/Accessor seam — with the parity core feature set, the k9s customization systems (aliases / hotkeys / plugins / views / jumps) rewired to git vocabulary, and a beauty bar above k9s (skins, nerd-font chrome, graph rendering).

## Research summary
- k9s architecture: view→model→dao→watch.Factory→client layering; Browser + ui.KeyActions + registrar + extenders are domain-agnostic after one abstraction pass. Verified k8s leaks in the keep-list: `model1/table_data.go:253` Render([]runtime.Object), metav1.Table hydrate, `labels.Selector` in model, `client.Connection` in ui.App — k9s-architecture.md §3-4 (file:line).
- Fork-base ruling: k9s fork > greenfield-reuse > d4s fork — d4s-evaluation.md §5.
- Stack ruling: git CLI subprocess engine; upstream tview/tcell — stack-git-tui.md.
- Parity set: lazygit ops (stage file/hunk/line, commit/amend/reword, interactive rebase, cherry-pick, revert, reset, merge + conflict resolution, stash, reflog undo), tig browse/search, grv tabs/query language — parity-full-report.txt.

## Top risks (from research)
1. k8s type leakage in keep-list plumbing — abstract BEFORE git code lands (T-seam task first).
2. git watch semantics vs informer deltas — naive full refresh flickers and breaks delta coloring/sort stability.
3. k9s Browser is read-mostly; write flows need a new action class + editor integration.
4. context/namespace UX has no git analog — remap to repo/worktree/branch.
5. derailed fork drag + vestigial deps (grype/syft/hey/helm, 187KB go.sum).

## Acceptance criteria
- [ ] g1t builds from this repo as module `github.com/bmcszk/g1t` with zero `k8s.io` / `helm.sh` / `anchore` imports
- [ ] all five child features completed with their gates
- [ ] E2E on this repo itself: browse commits, stage a hunk, commit, amend, interactive rebase, stash, push/pull, reflog undo — no leaving g1t
- [ ] ships ≥5 skins + nerd-font chrome; README carries screenshots

Estimate: 274h human dev (sum of features)
Measurement: each feature's own AC gate; final E2E above
Do not touch: upstream attribution (LICENSE, COPYING)
