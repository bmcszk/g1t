---
# g1t-crjq
title: 'Program E2E: the whole loop on one fixture clone'
status: completed
type: task
priority: normal
created_at: 2026-12-05T14:54:42Z
updated_at: 2026-12-05T16:15:12Z
parent: g1t-j8ne
---

The goal epic's program-level E2E (j8ne AC 3): ONE recorded key-script on a disposable fixture clone, driven from inside the TUI (never a shell), running the whole loop: browse commits → stage a hunk → commit → amend → interactive rebase (reorder via the sequence editor seam) → stash → push/pull against a local bare remote → reflog undo. Each step names its owning feature. Post-state asserted via git plumbing.

## Scope
- extend the t3_8 harness (it already drives the real app; the rebase/undo steps need the sequence-editor seam stubs from t4_2/t4_4's tests)
- the recorded script + the post-state golden (committed)
- run ×3 consecutive green

## Acceptance criteria
- [ ] the program E2E green ×3 consecutive on a disposable fixture clone
- [ ] repo-wide suite green
- [ ] the script's steps each map to an owning feature (documented in the test)

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go rules
- `~/.agents/skills/go-tests/SKILL.md` - test law
- `~/.agents/skills/coding-rules/SKILL.md` - style caps

## Libraries
- the views E2E harness, internal/gitops seams, internal/sequence --todo/--out

## Triage
brainer pass owed — inherited from the goal epic triage (batch-09 + fix-verification; this task IS j8ne AC 3's program E2E).

Estimate: 4h human dev
Measurement: ×3 green; the golden matches
Do not touch: production behavior — test file(s) only

## Summary of Changes
One commit 1249242 on feat-program-e2e: internal/view/e2e_program_test.go — the goal epic's program E2E: ONE recorded key-script on ONE fixture clone (+ a real second clone as the remote) driving the real app: browse commits → stage a hunk → commit → amend → interactive rebase (reorder via the sequence-editor --todo/--out seam stubs) → stash → push/pull → commit undo via the reflog view. Git-plumbing assertions per step + a committed golden; each step's comment names its owning feature.

## Proof of Work
- Parent-side gate re-runs (this pass): the program loop ×3 consecutive green; repo-wide 24 ok lines; build/vet green; push verified (ls-remote == local HEAD 2f894f0 after the ledger commit).
- Honest findings: (1) the loop's z after push/pull is a REFUSAL by design (the newest journal entry is fetch, undo:false — t4_4's AC 3 family; the loop's real undo is the commit taken back via the reflog view); (2) a PRE-EXISTING FLAKE found: TestStatus_ShiftZReplaysTheCommitItTookBack fails ~1 in 8 (unpinned committer date; deterministic repro with a 1.1s gap, 40-iteration probe) — filed as a bugs-epic draft by the parent.
Residual: none for this bean; the goal epic's mechanical ACs are all met.
