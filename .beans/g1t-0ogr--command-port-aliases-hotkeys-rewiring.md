---
# g1t-0ogr
title: Command port + aliases + hotkeys rewiring
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T23:33:49Z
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


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batch-05, 2026-12-05) — operative overrides
- Alias seeding is a K8S DISCOVERY WALK (dao/alias.go Ensure → MetaAccess.LoadResources) and Command.Init FAILS without it — the real deliverable: (a) static git alias table (the declare() shape), (b) remove the registry walk from the git path, (c) Command.Init succeeds with a git factory (test). 
- Suggestions are k8s-coupled at internal/view/app.go:216/220 — rewrite as SuggestInstance over a cached per-repo ref/SHA list (cheap for-each-ref/rev-parse cache), not per-keystroke table scans.
- SHA-jump is ONE deliberate change in Command.run: when NSArg() is set for a git address, call SetInstance(ns) before exec. Pathspec/author "grammar items" dropped — generic filters already cover them.
- Hotkey defaults are NEW (templates/hotkeys.yaml ships zero live hotkeys): 1-5 → commits|status|branches|stashes|reflog as a shipped embedded default; hot-reload AC rewritten to test what exists (hotkeys re-read per refreshActions; aliases hot-reload via Command.Reset called by the config watcher).
- Context remap v1 (four code sites): defaultCmd → git/commits when a repo is open; @context/ns args are no-ops for git addresses; dirCmd is the repo switcher until a repo picker exists; claim "default view = git/commits" here.
- Estimate 8h → **12h human dev**.

## Summary of Changes
Five commits on feat/command-port (stacked on the secondary-views tip): (1) the static git command table reaching every git view (aliases + short forms; SHA-jump via the run change; Command.Init succeeds with the git path — the registry walk was already gone from the strip, pinned by a test); (2) shipped embedded hotkey defaults (1-5 → commits|status|branches|stashes|reflog) with live reload of BOTH config files; (3) hotkeys also bound on view init, not only refresh (a real bind-time gap found by the pin test); (4) per-repo git catalog (refs + abbreviated commits + tracked paths) feeding instance completion; the 11 git views read App.RepoPath(); dirCmd switches the session repo (context remap sites completed); (5) hotkey binding pinned by a test.

## Proof of Work
- Parent-side gate re-runs (this pass): go build/vet green; repo-wide 20 ok lines; golangci 0 issues.
- RED dated per ruling: alias resolution (:branches, :st, :git/commits), Init-succeeds, SHA-jump, hotkey defaults + reload, suggestions.
- Push verified: git ls-remote origin feat/command-port == local HEAD (794d95a).
- Known limits (lane log): Catalog.Instances offers HEAD:<path> + revisions (not every <rev>:<path> pair); the catalog refreshes on repo switch, not yet on the fsnotify watcher (follow-up).
Residual: none for this bean.
