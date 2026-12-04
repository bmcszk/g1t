---
# g1t-jq8l
title: Stash, reflog, blame, tree/blob views
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T23:04:07Z
parent: g1t-4zgh
blocked_by:
    - g1t-lctk
---

Part of the **g1t rewrite** program (Stash, reflog, blame, tree/blob views).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Online: tig tree/blob/blame/stash/reflog views (parity §1.1); lazygit stash panel (space apply, g pop, d drop) + reflog panel; grv absent views = gap we fill. Local: jumps rule pattern (config/jumps.go:21-96, browser.go:469) maps commit→tree navigation.

## Scope
- git/stashes: list + apply/pop/drop (confirm) + branch-from-stash
- git/reflog: list with selector; entry→checkout/reset actions (used by undo later)
- blame view: file lines + commit annotations; enter→commit
- tree/blob views: directory browser from any commit; blob view with line numbers; drill chain commit→tree→blob→blame

## Acceptance criteria
- [ ] each view opens via command port and drills per chain (E2E on this repo)
- [ ] stash apply/pop/drop confirm-gated; reflog entry actions gated
- [ ] green gates

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why

## Libraries
- internal/git loaders + pipelines

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 16h human dev
Measurement: E2E drill-chain test + green gates
Do not touch: jumps config mechanics (reuse as-is)


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batches 05-07, 2026-12-05) — operative overrides
- Estimate 16h → **20h** (four unrelated view shapes; two tables, one tree view, one text view + drill chain). DECISION: keep one task; revisit at wave-3 dispatch.
- Drill-chain mechanism is enterFn + SetInstance encoding — the jumps rule mechanism is k8s-typed end to end (custom_jump.go requires *unstructured.Unstructured + namespace + selector) and CANNOT express commit→tree; instance encoding pinned: `<rev>` for tree, `<rev>:<path>` for blob and blame. No jumps rules ship for git/* in v1.
- Unowned loaders assigned: reflog (git reflog --format), tree (git ls-tree), blob (git cat-file) loaders are THIS task's deliverables with golden tests (t2_2's scope stays as filed).
- "Selector" dropped: reflog is a plain table with checkout/reset keys.
- blocked_by edge ADDED: t2_3 (stash/reflog ops). AC 2 scoped to handler-level Confirmer tests + ShowConfirmAck for reset --hard; E2E uses the deterministic fixture.

## Summary of Changes
Four commits on feat/view-secondary (stacked on the diff tip): dao loaders for reflog/tree/blob (+goldens); gitops reset --hard + stash-branch ops; five renderers; five views (git/stashes: space apply, g pop, d drop confirm-gated through the shared seam, n branch-from-stash; git/reflog: plain table, space checkout, R reset --hard behind ShowConfirmAck; git/tree; git/blob; git/blame with lineno row IDs + bare-open path prompt); drill.go — the single instance encoder (commit→tree at <rev>, tree→blob at <rev>:<path>, blob→blame; NO jumps rules for git/* per ruling); gitrows.go shared table-paint path; five GVRs + short names registered; commits view gained `t` = view tree (Enter stays on the diff seam per t3_4).

## Proof of Work
- Parent-side gate re-runs (this pass): go build/vet green; repo-wide 19 ok lines; golangci 0 issues.
- RED dated per view/loader; goldens for the three loaders; handler Confirmer tests (declined = no-op; Ack for reset --hard); drill-chain exercised commit→tree→blob→blame on a fixture repo.
- Push verified: git ls-remote origin feat/view-secondary == local HEAD (e9413b4).
- Known limits (lane log): tree lists one directory per instance (no in-place expansion); blame bare-open is a one-line prompt (no file picker); the five views refresh on Start + write ops (watcher wiring follow-up).
Residual: none for this bean.
