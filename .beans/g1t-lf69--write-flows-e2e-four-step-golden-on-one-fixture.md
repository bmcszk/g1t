---
# g1t-lf69
title: 'Write-flows E2E: four-step golden on one fixture'
status: completed
type: task
priority: normal
created_at: 2026-12-05T07:41:22Z
updated_at: 2026-12-05T08:27:25Z
parent: g1t-62st
---

Write-flows feature-level E2E (the declared 8h harness reserve in the Write flows feature body). ONE fixture repo, ONE test, the full four-step sequence through the real APIs (handler-level like the children, or through the E2E harness — your call, record it):

## Scope
1. split a file's hunks across two commits via line staging (gitops.StagePatch over gitpipe.PatchFor selections)
2. reorder + squash via the rebase ops (t4_2's gitops entry with a stub sequence editor)
3. plant + resolve a conflict via the resolver (t4_3)
4. undo a reset via the journal (t4_4)
5. final state: `git log --format=%H,%s` + `git status --porcelain` match a committed golden

## Acceptance criteria
- [ ] the four-step E2E test green ×3 consecutive on the shared fixture
- [ ] repo-wide suite green

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go rules
- `~/.agents/skills/go-tests/SKILL.md` - test law
- `~/.agents/skills/coding-rules/SKILL.md` - style caps

## Libraries
- internal/gitops, internal/gitpipe, internal/dao

## Triage
brainer pass owed — inherited from the Write flows feature triage (batch-06 verdicts + write-back rulings; this task IS the declared feature-level E2E reserve).

Estimate: 4h human dev (harness exists from t3_8/t4_1/t4_2/t4_3/t4_4 — assembly + golden)
Measurement: E2E green ×3
Do not touch: production packages — test file(s) only

## Summary of Changes
One commit c419d10 on feat/writeflows-e2e: test/e2e — the four write flows on ONE fixture repo: (1) a 3-hunk file split across two commits via line staging (gitpipe.PatchFor + gitops.StagePatch); (2) reorder + squash via the rebase ops (stub sequence editor); (3) planted conflict resolved via the marker-block resolver; (4) reset --hard undone via the journal; final `git log --format=%H,%s` + `git status --porcelain` matched against a COMMITTED SHA-exact golden (fixture pins identities, both dates, file content; the empty status section documented in the header). Design notes recorded: goldens assert %-subjects not SHAs where history shape matters (a golden SHA is not a contract across git upgrades; a pick keeps history linear, removing the same-date parent-order tie).

## Proof of Work
- Parent-side gate re-runs (this pass): the E2E suite green ×3 consecutive; repo-wide 22 ok lines; golangci 0 issues; vet green.
- RED dated pre-golden (lane log); no production edits.
- Push verified: git ls-remote origin feat/writeflows-e2e == local HEAD (c419d10).
Residual: none for this bean.
