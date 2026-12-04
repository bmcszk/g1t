---
# g1t-8a68
title: Cherry-pick, revert, reset, merge + conflict resolution
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T12:06:27Z
parent: g1t-62st
blocked_by:
    - g1t-7jza
---

Part of the **g1t rewrite** program (Cherry-pick, revert, reset, merge + conflict resolution).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Online: lazygit — C/V cherry-pick clipboard (multi-commit), t revert, g reset soft/mixed/hard, M merge + conflict options (pick hunk/both, undo resolution, abort/continue/skip) (parity §1.3). grv merge/rebase exist but no conflict UI (parity §1.2) — g1t goes further.

## Scope
- cherry-pick: multi-commit selection → sequential picks; conflict path to the resolver
- revert single/multi; reset menu soft/mixed/hard (+ upstream reset gated)
- merge regular/squash/no-ff menu; conflict resolver: per-file hunk picker (take ours/theirs/both), undo resolution, abort/continue

## Acceptance criteria
- [ ] fixture tests: cherry-pick 2 commits across branches; revert; reset --soft/mixed/hard each verified against expected index/tree
- [ ] planted conflict resolved via hunk picker → merge completes; abort path clean
- [ ] green gates

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- git merge/revert/reset plumbing

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 16h human dev
Measurement: fixture scenario suite
Do not touch: MERGE state files — operate only via git commands
