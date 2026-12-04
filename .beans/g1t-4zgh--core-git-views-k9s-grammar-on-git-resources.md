---
# g1t-4zgh
title: 'Core git views: k9s grammar on git resources'
status: draft
type: feature
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T12:06:27Z
parent: g1t-j8ne
---

Part of the **g1t rewrite** program (Core git views).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local: Browser is THE generic table view (browser.go:35; Init 74-122: meta/colorer/bindKeys/accessor/refresh); enter drill (enterCmd 462-484); command port (ui/app.go:41 prompt → CmdBuff → Command.run; aliases config/alias.go; hotkeys config/hotkey.go; Interpreter view/cmd/interpreter.go:16-315); help view regenerates from KeyActions. Online parity: views list per tool — lazygit panels (status/files/branches/commits/reflog/stash + tags/remotes sub-views), tig main/diff/tree/blob/blame/refs/status/stash/grep, grv CommitView/RefView/GitStatusView (parity-full-report.txt §1-2).

## Scope
- views: commits (default), status, branches, remotes, tags, stash, reflog, blame, tree/blob, diff drill-downs
- command port rewiring: aliases.yaml defaults + hotkeys.yaml defaults for git addresses; Interpreter args (pathspec/author filters)
- help view + header hints regeneration for all git views

## Acceptance criteria
- [ ] all child tasks completed with gates
- [ ] E2E on this repo: `:commits` → enter → diff → back; `:status` stage/commit; `:branches` checkout; `:stashes` apply; search and filter in every list view
- [ ] every view registers in aliases + shows header hints + help entries

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- tview/tcell
- internal/git loaders

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 70h human dev
Measurement: children's gates + E2E above
Do not touch: k9s Browser/command skeleton behaviors (extend, don't fork the logic)
