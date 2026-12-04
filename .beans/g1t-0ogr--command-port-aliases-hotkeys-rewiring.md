---
# g1t-0ogr
title: Command port + aliases + hotkeys rewiring
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T12:06:27Z
parent: g1t-4zgh
blocked_by:
    - g1t-z7jn
---

Part of the **g1t rewrite** program (Command port + aliases + hotkeys rewiring).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local: aliases (config/alias.go: Resolve:85, defaults seeded from dao registry:181, hot-reload via Command.Reset view/command.go:71-87); hotkeys (config/hotkey.go:19-49); Interpreter grammar (interpreter.go:16-315: grok/filter/fuzzy/selector args); fuzzy suggestions (app.go:195-228). Mechanisms are domain-agnostic (k9s-architecture.md §5) — only vocabulary changes.

## Scope
- seed aliases.yaml defaults: commits/branches/status/tags/remotes/stashes/reflog/blame/tree + short forms
- hotkeys.yaml defaults (e.g. 1-5 view jumps mapping), keepHistory semantics preserved
- Interpreter: git-flavored args (pathspec filter, author filter, SHA jump), fuzzy suggestion list from the git registry
- context remap decision: repo/worktree selector replaces k8s context/ns (record in this bean; minimal v1 = current repo only)

## Acceptance criteria
- [ ] `:branches`, `:st` (alias), `:git/commits` all resolve (test)
- [ ] hotkey from hotkeys.yaml triggers the command; alias hot-reload works without restart (test)
- [ ] green gates

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why

## Libraries
- existing config engine (yaml.v3)

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 8h human dev
Measurement: resolution + hot-reload tests
Do not touch: config file formats (k9s schema compat is a feature, not a bug)
