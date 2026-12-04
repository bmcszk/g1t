---
# g1t-smzl
title: 'Seam abstraction: de-k8s the keep-list signatures'
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:25Z
updated_at: 2026-12-04T12:06:26Z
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
