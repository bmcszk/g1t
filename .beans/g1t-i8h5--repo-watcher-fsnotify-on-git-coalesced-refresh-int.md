---
# g1t-i8h5
title: 'Repo watcher: fsnotify on .git + coalesced refresh into the Factory shape'
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T12:06:27Z
parent: g1t-jqse
blocked_by:
    - g1t-z7jn
---

Part of the **g1t rewrite** program (Repo watcher: fsnotify on .git + coalesced refresh into the Factory shape).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local: k9s realtime = informer cache deltas (watch/factory.go:31, model/table.go updater at :203, ui/deltas.go) — naive full-refresh ports flicker and break delta coloring/sort stability (k9s-architecture.md risk 2). Online: grv monitors the filesystem for auto-refresh (parity-full-report.txt §1.2); tig refresh-mode file-watching (tigrc). fsnotify already a k9s dep for config hot-reload (ui/config.go:63,109,155,191).

## Scope
- watch .git/HEAD, .git/refs/**, .git/index, worktree changes; debounce + coalesce bursts into one refresh tick
- implement the dao.Factory watch/listen shape the model.Table updater already consumes
- change classification (ref move vs index write vs worktree) to allow targeted reloads later

## Acceptance criteria
- [ ] simulated .git mutation triggers exactly one model refresh within one refresh cycle (test)
- [ ] 100-event burst coalesces to ≤1 update (test)
- [ ] build + vet + tests green

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- fsnotify

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 10h human dev
Measurement: coalescing tests + green gates
Do not touch: model.Table updater contract (consumers depend on it)
