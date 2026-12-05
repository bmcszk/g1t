---
# g1t-smzl
title: 'Seam abstraction: de-k8s the keep-list signatures'
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:25Z
updated_at: 2026-12-04T15:44:39Z
parent: g1t-gosw
blocked_by:
    - g1t-pn06
---

Part of the **g1t rewrite** program (Seam abstraction: de-k8s the keep-list signatures).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local (k9s-architecture.md §3-4, file:line leaks): model1/table_data.go:253 `Render(... []runtime.Object)` + metav1.Table hydrate (model1/helpers.go:69); ui/table.go:64 `NewTable(gvr *client.GVR)`; ui/types.go:46 Tabular; model/table.go:75,146 labels.Selector + metav1.DeletionPropagation; ui/app.go:140 `Conn() client.Connection`; ui/table_helper.go:62 ExtractLabelSelector; browser.go:39-40 meta/dao.Accessor fields. Plan (same report §6): GVR-as-string kept as THE resource address (git/commits, git/branches, ...), runtime.Object→any row type, labels.Selector→generic matcher interface, Connection→Repo handle interface.

## Scope
- define the domain-neutral row/object type replacing runtime.Object at the model1.Render boundary
- replace labels.Selector uses with a generic matcher interface in model plumbing
- swap ui.App Conn() for a Repo() (or Factory()) interface the git engine will implement; GVR stays a string type — no client import in ui/model1/model/view core
- update keep-list tests; no behavior change to table/browser flows

## Acceptance criteria
- [ ] grep gate: zero `runtime.Object`, `metav1.`, `labels.Selector`, `client.` references under internal/{ui,model1,model,view,config}
- [ ] build + vet + existing keep-list tests green
- [ ] a seam doc (interface list + file anchors) committed under internal/dao/ or docs/

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- stdlib

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 16h human dev
Measurement: grep gates + green suite + seam doc reviewed in PoW
Do not touch: view command grammar (Interpreter) and Browser flow logic beyond signature changes


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batch-01, 2026-12-05) — operative overrides
- internal/config de-k8s is OUT of this task — carved to sibling t1_6 (the context/cluster/ns tier is a design question). Gate narrowed to internal/{ui,model1,model,view} only.
- client.GVR false-positive resolved: MOVE the GVR type to a neutral package `internal/resource` (mechanical, whole keep-list); the gate then reads "zero `client.` references outside internal/resource".
- Handoff rule from t1_2 applies here: this task ADDS the neutral types (any row, matcher interface, Repo handle) after t1_2's delete pass.
- Seam doc location pinned: `docs/seam.md` (greenfield), listing Factory, Accessor, Renderer, the new row type, the new matcher, the new Repo handle.
- AC 3 testable rewrite: keep-list test files that compiled before the seam change still compile and pass; count parity recorded in PoW.

## Write-back amendment (fix-verification pass, 2026-12-05)
- GVR-move coverage completed: the `client.GVR` → `internal/resource` move covers `internal/config/**` importers too (alias.go, jumps.go, views.go, data/*.go — mechanical, same rewrite); t1_6 (88di) then removes the remaining `client.` USES there (Connection/KubeSettings/genericclioptions) under its own gate. Also noted: gvr.go drags three k8s.io imports with the move — the delete-only pass (t1_2) stubs those first so the zero-k8s gate can hold.

## Summary of Changes
Six commits on feat/seam-abstraction (stacked on the strip tip): (1) resource identity moved to a neutral `internal/resource` package (GVR + Object) covering every importer incl. internal/config/**; (2) the row payload named at the model1.Render boundary; (3) `model.Matcher`/`LabelQuery` behind ui.ExtractLabelSelector replacing the untyped label selector; (4) one-method `dao.Repo` handle finalized (the one method views call); (5) docs/seam.md mapping Factory/Accessor/Renderer/row/matcher/Repo seams with the ns=worktree-path mapping; (6) test-flake fix: the skin fixture moved to t.TempDir() (a real race found during gate runs — test unchanged in assertion, path isolated; 0 failures / 6 whole-suite runs post-fix).

## Proof of Work
- Parent-side gate re-runs (this pass): GATE A grep (runtime.Object|metav1.|labels.Selector|k8s.io under internal/{ui,model1,model,view}) = 0; GATE B grep (internal/client) = 0; internal/resource/resource.go present; go build/vet green; go test green (15 package ok lines).
- Keep-list test parity: counts unchanged except +4 matcher tests and +2 repo tests (worker log; parity recorded).
- Push verified: git ls-remote origin feat/seam-abstraction == local HEAD (ccf3c7e).
- RED evidence + per-move gate runs: `.hermes/lane/g1t-plan/t1_3-wave.log`.
- Worker follow-up (not filed by worker, contract forbade beans): shared literal /tmp/k9s-test path across three config test packages (RemoveAll collisions) — filed by parent as a bugs-epic draft at closure.

Residual: none for this bean; the config engine's remaining client.* USES are t1_6's (the move already covered its importers).
