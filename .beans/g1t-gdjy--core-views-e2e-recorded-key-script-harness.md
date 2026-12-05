---
# g1t-gdjy
title: 'Core views E2E: recorded key-script harness'
status: completed
type: task
priority: normal
created_at: 2026-12-04T23:48:33Z
updated_at: 2026-12-05T01:01:37Z
parent: g1t-4zgh
---

Core views feature-level E2E (the declared 10h harness reserve in the Core git views feature body). A recorded key-script harness that drives the REAL tview app through its keyboard path (App.keyboard → HasAction dispatch) on a disposable fixture repo:

## Scope
- harness: tcell SimulationScreen-based app boot (the header_test.go precedent) driving *tcell.EventKey sequences into the running app
- the f3 E2E steps as one recorded script on the fixture repo: :commits browse (arrow down), enter → diff drill, back (selection preserved), :status stage a file → commit (fixed message via the Editor seam), :branches create + checkout a branch, :stashes push + apply, / search + n/N in one list view
- each step asserts post-state via git plumbing + the widget tree (SimulationScreen contents)
- the harness is reusable: a helper that takes (fixture repo, []key-events, assertions) — pulse/xray + f4's flows will reuse it

## Acceptance criteria
- [ ] the recorded script runs green ×3 consecutive
- [ ] harness helper committed under internal/view (test-only) and reusable
- [ ] repo-wide suite green

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go rules
- `~/.agents/skills/go-tests/SKILL.md` - test law
- `~/.agents/skills/coding-rules/SKILL.md` - style caps
- `~/.agents/skills/tdd/SKILL.md` - RED first

## Libraries
- tcell simulation screen, internal/view, internal/gitops seams

## Triage
brainer pass owed — inherited from the Core git views feature triage (batches 04-05 verdicts + write-back rulings; this task IS the declared feature-level E2E reserve).

Estimate: 10h human dev
Measurement: script green ×3; harness reused by at least one follow-up test
Do not touch: production behavior — test + at most a tiny exported key-injection hook (recorded)

## Summary of Changes
One commit bd2b73c on feat/views-e2e: the recorded key-script E2E harness (internal/view e2etest, tcell SimulationScreen at 200x40, no mocks — the app is real, the Editor seam is the injection point) + the recorded script: :commits browse → enter → diff drill → back with selection preserved; :status stage → commit via the Editor seam; :branches create + checkout; :stashes push + apply; `/` filter with cursor+page survival. Git-plumbing + screen-content assertions per step.

## Proof of Work
- Parent-side gate re-runs (this pass): the recorded script tests ×3 consecutive green; repo-wide suite 20 ok lines.
- 90 consecutive runs + a mutation sweep in the lane log (the harness is stable).
- Harness findings filed: (1) BUG DRAFT — commit preview arms the command buffer (g1t bugs epic); (2) product gap — `n` next-match unbound on git lists (follow-up decision).
- Push verified: git ls-remote origin feat/views-e2e == local HEAD (bd2b73c).
Residual: none for this bean.
