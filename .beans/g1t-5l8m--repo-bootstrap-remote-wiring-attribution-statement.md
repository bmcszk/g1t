---
# g1t-5l8m
title: 'Repo bootstrap: remote wiring, attribution statement, gitignore agent carve-outs'
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:25Z
updated_at: 2026-12-04T14:13:28Z
parent: g1t-gosw
---

Part of the **g1t rewrite** program (Repo bootstrap: remote wiring, attribution statement, gitignore agent carve-outs).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local: baseline commit b936a63 (1102 files, k9s v0.50.9 drop, LICENSE Apache-2.0 + COPYING already present); .gitignore already carries `.hermes/` `.worktrees/` `.pi/` `.opencode/`; GitHub repo bmcszk/g1t does NOT exist yet (gh repo view 2026-12-04). Online: Apache-2.0 §4 attribution obligations (d4s-evaluation.md §1).

## Scope
- decide + record remote: create bmcszk/g1t on GitHub (owner call) or record local-only decision in this bean
- add attribution statement: g1t is a derivative of derailed/k9s (Apache-2.0, Imhotep Software LLC) — README section + NOTICE-style file
- verify .gitignore agent-dir carve-outs survive (already present; confirm)

## Acceptance criteria
- [ ] attribution statement committed (README section naming derailed/k9s + Apache-2.0)
- [ ] origin remote set and pushed, or a dated owner-decision note recorded in this bean body
- [ ] `git status --porcelain` clean after push

## Skills for coder
- `~/.agents/skills/git/SKILL.md` - house git/PR law for repo custody and branches
- `~/.hermes/skills/github-notes/SKILL.md` - this install's GitHub auth + custody-commit mechanics
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why

## Libraries
- gh CLI

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 2h human dev
Measurement: git ls-remote origin prints HEAD; README attribution greppable
Do not touch: LICENSE/COPYING text


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batch-01, 2026-12-05) — operative overrides
- Measurement line: AC 2 is an OR-gate — either `git ls-remote origin` prints HEAD (pushed), or this bean body carries the dated owner-decision note (local-only). 
- AC 3 reworded: `git status --porcelain` clean after the attribution commit (nothing to push on the local-only branch).
- Anchor added: .gitignore:33-37 already carries the agent-dir carve-outs (`.hermes/`, `.worktrees/`, `.pi/`, `.opencode/`) under the comment "agent state dirs (machine-local, never committed)" — confirm, never re-add.

## Decision resolved (owner, 2026-12-05)
- GitHub repo created: https://github.com/bmcszk/g1t (public); origin remote set and master pushed — `git ls-remote origin master` = b6093af6e4c566475d3263431e349314609cc36b == local HEAD (verified 2026-12-04 UTC). The push branch of AC 2 is SATISFIED; remaining ACs: README attribution section + NOTICE-style file, clean tree after the attribution commit.

## Summary of Changes
NOTICE created (Apache-2.0 §4 derivative statement naming derailed/k9s, Imhotep Software LLC; significant-changes notice for the git-domain rewrite); README.md gained a short Attribution section at the top (k9s body content untouched — rebrand is a later task); .gitignore agent carve-outs verified present (actual lines 29-33 — batch-01's cited 33-37 was off by four; body's ruling anchor corrected by the worker's live check).

## Proof of Work
- Branch feat/repo-bootstrap, ONE commit cfac825 (docs(license): add Apache-2.0 attribution NOTICE and README section); parent-reviewed diff: 2 files, +23/-0, nothing else touched.
- Gates (worker + parent re-run): attribution greppable in README; NOTICE non-empty; `git status --porcelain` clean; `git ls-remote origin feat/repo-bootstrap` == local HEAD (cfac825).
- PR https://github.com/bmcszk/g1t/pull/2 — CI green at check time: build pass 54s, golangci pass 3m36s (runs 47350969027 / 47350968804).
- Remote branch pushed by the coder worker (contract: g1t-w1-t11-attribution, _worker via pi_launch); sentinel TASK-DONE in the lane log; no bean/tracker writes by the worker.
- Owner decision recorded earlier in body: repo created + master pushed (AC 2 push branch satisfied).

Residual: none for this bean; the README rebrand and goreleaser retirement are separate beans (t5_5, t1_5). PR awaits the human merge.
