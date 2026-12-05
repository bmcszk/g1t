---
# g1t-p69m
title: 'Write ops: stage/unstage/discard, commit/amend, branch, stash, checkout, push/pull/fetch'
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:25Z
updated_at: 2026-12-04T18:24:01Z
parent: g1t-jqse
blocked_by:
    - g1t-z7jn
---

Part of the **g1t rewrite** program (Write ops: stage/unstage/discard, commit/amend, branch, stash, checkout, push/pull/fetch).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Online: lazygit ops surface (parity-full-report.txt §1.3 + matrix): add/restore for stage/discard; commit/amend; branch create/delete/rename/checkout; stash push/pop/apply/drop; push/pull/fetch. k9s analog: Nuker/Dangerous action classes (dao/types.go:134, ui/action.go Opts.Dangerous) — reuse the Dangerous+confirm pattern (k9s-architecture.md §3).

## Scope
- ops layer over internal/git: stage/unstage (add/restore), discard (checkout/clean variants behind confirm), commit/amend (editor integration), branch create/delete/rename/checkout, stash push/pop/apply/drop, push/pull/fetch (incl. force variants behind explicit confirm)
- every destructive op carries a confirm dialog + dry-run hook for tests
- error paths surface to the Flash model (k9s pattern)

## Acceptance criteria
- [ ] integration tests on a temp fixture repo: stage→status reflects; commit→log shows; amend rewrites message; branch create/checkout/delete; stash push/pop; push/pull against a local bare remote
- [ ] each destructive op requires confirm (test asserts no-op when declined)
- [ ] build + vet + tests green

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- internal/git (t2_1)

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 16h human dev
Measurement: integration suite on fixture repos; green gates
Do not touch: user's real repos in tests — fixtures only


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Triage (brainer batch-03, 2026-12-05)
brainer verdict NEEDS-WORK — headline fixes (operative at wave-2 promotion pass): inject Confirmer/Editor behind interfaces (tview adapters move to the view tasks); define the GIT_EDITOR resolution contract (GIT_EDITOR, core.editor, VISUAL, EDITOR — g1t supplies suspend-and-resume only; exec.go exports KUBE_EDITOR today, no GIT_EDITOR); HEAD-safety + read-only refusals live here (ErrDeleteHead/ErrAlreadyOnBranch pattern); ShowConfirmAck for the sharp edges; --force-with-lease for force pushes; destructive confirm = no-op when declined (tested); Nuker signature aligned with t1_3's output. Report: `.hermes/lane/g1t-plan/triage/batch-03.md`.

## Summary of Changes
One commit d69d8af on feat/git-writeops (15 files, +2432): new package internal/gitops (type Ops) — the write layer over internal/git. Injected seams (Deps): Confirm/Ack/Editor — nil seam = declined (a caller that forgets to wire dialogs can never run a destructive op). 19 ops each returning OpRecord{Kind, Before{Head,Tree}, After{Head,Tree}, Undoable, Inverse}: stage/unstage/discard(unstaged)/discard-untracked/commit/amend/branch CRUD/checkout/stash push-pop-apply-drop/push/push-force/pull/fetch. Journal = in-memory ring of 32 (t4_4 binds z/Z). Sentinels %w-wrapped: ErrReadOnly, ErrDeclined, ErrOpInProgress, ErrDeleteHead, ErrAlreadyOnBranch, ErrHeadMoved, ErrNoEditor, ErrGitTooOld, ErrStashMoved... Editor contract defined (batch-03 risk 2): GIT_EDITOR → core.editor → VISUAL → EDITOR. Force pushes only --force-with-lease behind the Acker; no bare --force in the API.

## Proof of Work
- Parent-side gate re-runs (this pass): go build/vet green; gitops suite 63 tests pass; repo-wide go test green (17 ok lines).
- TDD: RED per op family dated in the lane log; integration tests on real-git fixture repos incl. a local bare remote (push/pull/fetch); declined-confirm = no-op asserted.
- Push verified: git ls-remote origin feat/git-writeops == local HEAD (d69d8af); the pre-push hook ran the full suite green (the parent's pre-existing .beans dirt was stash-parked and restored byte-identical — disclosed).
- Lint fixups at the cause (goconst/gocritic/govet/noctx): zero suppressions.
- Deferred to consumers: tview dialog adapters + Suspend editor wrapper (view tasks), z/Z bindings (t4_4), SetReadOnly caller (config task).
Residual: none for this bean.
