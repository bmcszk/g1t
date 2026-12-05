---
# g1t-4zgh
title: 'Core git views: k9s grammar on git resources'
status: completed
type: feature
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-05T01:01:37Z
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


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batches 04-05, 2026-12-05) — operative overrides
- Estimate: children now sum 10+12+18+8+20+12+6 = 86h after the t1_3-family splits below + **10h feature-level E2E harness** = **96h human dev**.
- AC 3 is a GATE on t3_7 (help view), not a separate criterion — the Hints() mechanism is automatic.
- E2E uses a deterministic fixture repo (never "this repo" — history grows); each E2E step names its owning child.
- Transitive chain written: t1_3 → t2_1 → {t2_2, t2_3, t2_5} → view tasks; no view task promotes before the strip lands.
- Path-prefix defect (batch-04 B1, generator-wide): all Research anchors carry the internal/ prefix (internal/view/browser.go etc.); the app.go:195-228 anchor is internal/view/app.go (suggestCommand), not ui/app.go.

## Summary of Changes
All eight children completed: mf4y (commits home view: cap 300, z stop, graph lanes, enter seam), 2yaw (status: stage/discard/commit/amend/stash-push, per-section discard, dirty flag), 7jza (branches/remotes/tags: CRUD + upstream picker + confirm tiers), b9a9 (diff view: row-per-line, hunk walk, knobs, chunked streaming, goldens), jq8l (stashes/reflog/tree/blob/blame + drill chains via enterFn instance encoding), 0ogr (command port: static alias table, SHA-jump, per-repo catalog suggestions, shipped hotkey defaults 1-5, context remap), mg86 (help + menu hints: key-set gate over 11 views, MenuHint.Dangerous, HOTKEYS from bound actions), gdjy (the recorded key-script E2E harness, 90-run stability, 2 findings filed).

## Proof of Work
- E2E (the feature gate): the recorded script drives the real app on a fixture repo — green ×3 consecutive (parent-run) after 90-run stability in the worker's log; repo-wide suite 20 ok lines after every child.
- Branches: feat/view-commits → feat/view-status → feat/view-refs → feat/view-diff → feat/view-secondary → feat/command-port → feat/help-views → feat/views-e2e (stacked chain, all pushed + ls-remote verified per child).
- Estimate reconciliation: children 10+12+18+8+20+12+6+10 = 96h vs declared 96h (70h children + 10h E2E reserve became 86h children + 10h harness after the splits — arithmetic in each child's PoW).
- Two findings filed to the bugs epic from the harness (command-buffer arming bug; n-next-match gap).
Residual: none. The Core git views feature is complete.
