---
# g1t-zfyf
title: README, docs rebrand, install path
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-05T14:15:27Z
parent: g1t-c0ke
blocked_by:
    - g1t-pn06
---

Part of the **g1t rewrite** program (README, docs rebrand, install path).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local: k9s README 67KB (rebrand target); CNAME k9scli.io (retire or park); attribution law from t1_1. Doc law: communication skill (unslop + ponytail pass required for prose docs).

## Scope
- README rewrite: what g1t is, screenshot set, install (go install + release binaries), config quickstart, keybinding table, k9s attribution section
- docs/: keybindings reference (generated from KeyActions), skins gallery, config reference
- retire CNAME + k9s-specific doc pages

## Acceptance criteria
- [ ] README renders with real screenshots (absolute raw.githubusercontent URLs in PR body per house law)
- [ ] unslop + ponytail pass applied to all prose docs (noted in PoW)
- [ ] install instructions verified on a clean path (go install works or release asset listed)

## Skills for coder
- `~/.agents/skills/communication/SKILL.md` - reply/doc shape law for user-facing docs
- `~/.agents/skills/ponytail/SKILL.md` - smallest-change discipline for config/CI edits
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why

## Libraries
- none

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 4h human dev
Measurement: rendered README check + install verification
Do not touch: attribution section content (legal surface)


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batch-08, 2026-12-05) — operative overrides
- Install-path ordering: lands AFTER t1_2's module rename; release-channel table (nine k9s channels) REMOVED, not rewritten — v1 ships `go install github.com/bmcszk/g1t@latest` + build-from-source; release binaries only if the owner keeps goreleaser (pending decision).
- Ordering contract: attribution section is t1_1's — moved, never edited; README text first, screenshots second (consumed from f5's reproducible set after t5_1/t5_2/t5_3); config quickstart after t5_4.
- Keybindings reference = hand-written table in v1 (the KeyActions generator needs the Repo seam — follow-up bean later).
- AC 2 = grep gate: zero `k9s|kubectl|kubernetes|k9scli.io|derailed` outside the attribution section + README ≤250 lines + no section for an unmerged feature. docs/ is greenfield (nothing to retire).
- Deletions named: k9s-only assets (shirts/, story/, popeye/, imhotep_logo.png, twitter.png, mail.png), FUNDING.yml, change_logs/ content, k9scli.io links, CNAME retire-or-park; Dockerfile/snap follow the goreleaser decision. README keeps relative asset paths; the PR body carries absolute raw URLs. Estimate 4h holds with those deferrals.

## Decision resolved (owner, 2026-12-05)
- Install section for v1: `go install github.com/bmcszk/g1t@latest` + build-from-source (`make build`) ONLY. Release-channel table removed (goreleaser dropped to phase 2 — see sd08 ruling); no release-binaries section. Dockerfile/snap sections removed with the same ruling.

## Summary of Changes
One commit 6b41cdf on feat/readme-docs: README rewritten from scratch (198 lines ≤ 250) — what g1t is, the hand-written keybinding table from the actual views, config quickstart (g1t.yml + per-repo g1t.yml + skins + the root-rename note from t5_4's lane log), install (go install + make build + make hooks), the Attribution section preserved, an honest placeholder for the screenshot set (named anchor, no faked images). Retired: k9s-only assets, FUNDING.yml, change_logs/, every k9scli.io link, CNAME, Dockerfile, snap/. Prose pass: unslop + ponytail applied (PoW-noted).

## Proof of Work
- Parent-side gate re-runs (this pass): grep gate 0 (with the recorded exact exclusion command in the lane log); wc -l = 198; go build green after the deletions.
- Push verified: git ls-remote origin feat/readme-docs == local HEAD (6b41cdf).
- Honest findings (worker, for the parent): NOTICE lives only on the unmerged feat/repo-bootstrap branch — parent recreated it on this chain (custody commit, byte-identical to cfac825's); dead Makefile docker targets (imgx/pushx) + kubectl-stable-version survive (one git rm + Makefile trim at the phase-2 call); assets/logo*.png kept; data.DefaultView "po" fallback leaves a bare non-repo start viewless (README claims nothing about it — record for the follow-up).
Residual: the screenshot set lands as the f5 reserve task; the owner review is the remaining gate.
