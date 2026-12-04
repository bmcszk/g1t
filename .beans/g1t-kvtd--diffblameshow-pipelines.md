---
# g1t-kvtd
title: Diff/blame/show pipelines
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T13:53:57Z
parent: g1t-jqse
blocked_by:
    - g1t-z7jn
---

Part of the **g1t rewrite** program (Diff/blame/show pipelines).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Online: lazygit diff.go builds every diff via subprocess (config conformity: external diff tools, rename detection, whitespace knobs — stack-git-tui.md §a2); tig diff context toggles ([/]) and whitespace toggle (W) (parity-full-report.txt §1.1). k9s render rows: model1.TableData + Renderer interface (model1/types.go:40).

## Scope
- diff pipeline: commit diff, file diff, staged/unstaged, with --context, --word-diff, ignore-whitespace knobs
- blame pipeline: line-annotated rows aligned with `git blame` output
- show pipeline: commit metadata + message + diffstat rows
- parse into render rows; color-aware parsing behind a config flag (default plain + own colorer)

## Acceptance criteria
- [ ] golden tests: diff/blame/show parse on fixture commits matches git CLI output semantics
- [ ] knobs (context size, word diff, whitespace) change output (test per knob)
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

Estimate: 10h human dev
Measurement: golden tests + green gates
Do not touch: renderer interface shape from the abstraction pass


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batch-03, 2026-12-05) — operative overrides
- Output shapes pinned: blame → model1.Row (ID = lineno); diff → typed []DiffLine{Kind: context|add|del|hunkhdr|filehdr, OldNo, NewNo, Text} with hunk boundaries preserved, one line per row (ID = file:lineno); show → Header key/value rows + message lines + diffstat rows.
- Word-diff: needs a []WordToken{Kind, Text} per DiffLine or the knob is dropped — DECISION: minimal token model in v1 (~2h), knob stays.
- AC 1 rewritten as parsed-struct goldens from a fixture repo with pinned user.*, diff.noprefix=false, no diff.external/textconv, color.ui=never; runner passes --no-color on every call; tests compare PARSED output, never raw text.
- Round-trip test added for t4_1: reassembled DiffLines ≡ git's emitted bytes for the fixture (hunk headers, @@ line numbers, \ No newline markers intact).
- Streaming parse named: parse from t2_1's streaming runner line-by-line; no buffer-then-parse. Estimate 10h → 12h.
