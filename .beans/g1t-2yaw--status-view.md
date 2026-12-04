---
# g1t-2yaw
title: Status view
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T12:06:27Z
parent: g1t-4zgh
blocked_by:
    - g1t-p69m
---

Part of the **g1t rewrite** program (Status view).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Online: lazygit files panel keys — space stage/toggle, a stage-all, c commit, C editor commit, A amend, d discard options, s stash (parity §1.3); convention ruling: space primary stage key, u alias (parity §4). Local: k9s Dangerous+confirm for discard (ui/action.go).

## Scope
- git/status view: three sections (staged/unstaged/untracked), per-file actions: space/u stage toggle, a stage-all, d discard menu (confirm), c commit via editor, A amend
- commit message flow: editor integration ($EDITOR/GIT_EDITOR), message preview in prompt buffer
- section-level counters + dirty indicator in the header

## Acceptance criteria
- [ ] E2E on fixture repo: modify file → stage → commit → amend, all inside the view
- [ ] discard requires confirm and is a no-op when declined (test)
- [ ] header reflects dirty state; green gates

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
Measurement: E2E interaction test + green gates
Do not touch: commit editor contract ($EDITOR semantics identical to git CLI)
