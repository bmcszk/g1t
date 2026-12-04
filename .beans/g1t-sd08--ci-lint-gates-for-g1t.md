---
# g1t-sd08
title: CI + lint gates for g1t
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:25Z
updated_at: 2026-12-04T15:24:44Z
parent: g1t-gosw
blocked_by:
    - g1t-pn06
---

Part of the **g1t rewrite** program (CI + lint gates for g1t).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local: .semaphore/ + .travis.yml are k9s legacy (retire); .github/ exists; .golangci.yml 5.6KB k9s-tuned; .goreleaser.yml k9s-branded; Makefile targets k9s. House law: CI green before any push; humans merge.

## Scope
- GitHub Actions workflow: build + vet + golangci-lint + go test on PR and master
- trim .golangci.yml to the g1t tree (drop k9s-specific excludes; keep size-cap/comment style rules per coding-rules)
- Makefile + .goreleaser.yml rebrand (g1t, module path) or explicit removal decision recorded
- retire .semaphore/ + .travis.yml

## Acceptance criteria
- [ ] Actions run green on master with the four gates (run URL in PoW)
- [ ] golangci-lint passes on the full tree locally before push
- [ ] goreleaser snapshot build succeeds locally (or removal decision recorded)
- [ ] k9s Semaphore/Travis configs removed

## Skills for coder
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/ponytail/SKILL.md` - smallest-change discipline for config/CI edits
- `~/.agents/skills/git/SKILL.md` - house git/PR law for repo custody and branches

## Libraries
- golangci-lint
- GitHub Actions
- goreleaser

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 6h human dev
Measurement: CI run URL + local gate outputs in PoW
Do not touch: existing hooks; house CI law (green before push)


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batch-02, 2026-12-05) — operative overrides
- Scope bullet 1 reworded: **rebrand + extend** the EXISTING `.github/workflows/test.yml` + `lint.yml` (they run on push/PR already; deltas = rename, add `go vet`, add explicit `go build`, wire on-push lint if wanted) — do NOT write a third workflow.
- .golangci.yml correction: it is golangci-lint's OWN repo config (self-referencing excludes, own module local-prefixes) — **rewrite for g1t**, not trim.
- Retire list extended: `.semaphore/`, `.travis.yml`, PLUS `retag.yml`, `stales-issues.yml`, `stales-prs.yml` (k9s-org-gated), and the dead dependabot groups (k8s.io/anchore).
- blocked_by edge ADDED: t1_1 (5l8m) — AC 1 "Actions green on master" needs the remote.
- Module-rename ordering: rename lives in t1_2, so this task's rebrand surfaces (Makefile, .goreleaser.yml ldflags) follow it — keep the blocked_by t1_2 edge.
- goreleaser keep-vs-drop is an OWNER DECISION (pending, 2026-12-05 asked); until answered, treat the body's "or explicit removal decision recorded" branch as the default.

## Decision resolved (owner, 2026-12-05)
- GoReleaser: **DROPPED for v1, re-introduced in phase 2** (owner wording: "go releaser for second phase"). Scope consequence: do not rewrite .goreleaser.yml for g1t — DELETE it (or move it to a parked branch/note) along with the brews/nfpm/sbom release plumbing; Dockerfile and snap/ get the same ruling (drop for v1). CI task = rebrand + extend the existing test.yml/lint.yml only (build, vet, golangci, test). Phase-2 release pipeline files a follow-up bean in the tooling epic (deq5) when v1 nears.

## Summary of Changes
Git hooks per owner directive (2026-12-05): .githooks/pre-commit = go vet + golangci-lint; .githooks/pre-push = dirty-tree guard + go test -count=1; `make hooks` installer into .git/hooks/ (executable mode committed). GHA mirrors the hooks exactly: lint.yml (vet + golangci) now also fires on push to master; test.yml rebranded g1t Test. All 37 golangci findings fixed IN CODE (12 unused strip-orphan functions deleted; gocritic/revive/misspell/testifylint/gosec/govett fixed; zero nolint, zero config suppression of real findings); .golangci.yml retargeted to g1t (golangci's own-repo excludes/local-prefixes removed). Retired: .semaphore/, .travis.yml, .goreleaser.yml (phase-2 decision), retag/stales workflows, dead dependabot groups.

## Proof of Work
- Gates (worker + parent re-run): golangci run → zero issues; go vet green; go test green (14 package lines, no FAIL); hooks executable (-rwxr-xr-x after make hooks); pre-push hook exercised by the worker's own push (test ran before push).
- CI on PR #3 at headSha a2b23ab (== local HEAD): build pass 21s, golangci pass 30s, dependabot pass (runs 47364127010/47364127017) — superseded the red run 47361951505.
- Commits: 880ecbd (lint fixes + config retarget), e66a4d4 (hooks), a2b23ab (Actions mirror + retirement); push verified ls-remote == HEAD.
- Note: the ledger promotion commit 86510d5 (parent's t1_5 → todo flip) was swept into this branch's first commit — ledger custody rides the PR, disclosed here.

Residual: none. PR #3 carries strip + gates; attribution PR #2 remains open (disjoint).
