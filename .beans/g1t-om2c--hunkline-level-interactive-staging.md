---
# g1t-om2c
title: Hunk/line-level interactive staging
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T13:53:57Z
parent: g1t-62st
blocked_by:
    - g1t-b9a9
---

Part of the **g1t rewrite** program (Hunk/line-level interactive staging).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Online: lazygit 0.66 staging lives in the main diff view — space stages hunk/line; implementation = transformed sub-patch + `git apply --cached` (stack-git-tui.md §a2, parity §1.3); range select v; E edit hunk in editor.

## Scope
- diff-view staging mode: space toggles hunk; line mode toggles selected lines; v range select
- patch transformer: selected lines → valid sub-patch → git apply --cached; unstage direction (reverse apply)
- E opens hunk in editor; refreshed diff reflects staging state

## Acceptance criteria
- [ ] E2E fixture: stage a subset of hunks + partial lines → commit → tree matches expectation (assert vs git CLI output)
- [ ] unstage direction restores index state exactly (test)
- [ ] malformed patch path surfaces a clean error (fuzz case test)

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- git apply --cached plumbing

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 16h human dev
Measurement: E2E + fuzz tests; green gates
Do not touch: user diff config conformity (respect external diff settings)


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batches 05-06, 2026-12-05) — operative overrides
- Selection contract pinned (depends on t3_4's row-per-line decision): the diff view exposes SelectedLines() []DiffLineRef{File, HunkIdx, LineIdx} (hunk mode = all lines of the selected hunk); this task adds NO selection model of its own; v maps to Ctrl-space SpanMark semantics (v as alias).
- Transformer algorithm named (the real work): rewrite @@ headers from kept lines (context + selected adds/dels); unselected + / - lines become context; non-adjacent selections in one hunk → MULTIPLE hunks in one patch; keep ≥3 context lines so --unidiff-zero is never needed; on failure surface git apply's stderr verbatim.
- Unstage = `git apply --cached -R` on the STAGED diff stream (a different stream from the unstaged one) via t3_4's toggle; whole-file unstage (git restore --staged) belongs to t3_2.
- Fuzz corpus = four named cases: selection splitting a hunk with zero context; binary file; \ No newline at end of file on a selected line; CRLF file.
- AC 2 = git write-tree hash before stage == after unstage. E edit-hunk DROPPED to v1.x (parity nice-to-have #13) — 16h holds.
- 8a68's conflict picker consumes the same PatchFor(selection) API — one transformer.
