---
# g1t-sd08
title: CI + lint gates for g1t
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:25Z
updated_at: 2026-12-04T12:06:26Z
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
