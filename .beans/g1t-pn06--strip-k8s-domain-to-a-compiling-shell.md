---
# g1t-pn06
title: Strip k8s domain to a compiling shell
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:25Z
updated_at: 2026-12-04T13:53:57Z
parent: g1t-gosw
blocked_by:
    - g1t-5l8m
---

Part of the **g1t rewrite** program (Strip k8s domain to a compiling shell).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local (k9s-architecture.md §4, file:line): strip internal/client (2,089 LOC), internal/watch informers (547), internal/vul grype/syft (694), internal/perf hey (491), internal/port (491), internal/health, ~5.6k LOC resource views, ~5.5k resource DAOs (KEEP dao/types.go Factory/Accessor + accessor registry shape), ~5.5k resource renderers (KEEP generic fallbacks pattern), helm imports, k8s flags in cmd/. go.mod: k8s.io/* v0.37.2, helm.sh/helm/v3, anchore/clio+grype+syft, rakyll/hey, k8s.io/klog. Known hotspots: main.go:11 client-go blank import; cmd/root.go loadConfiguration client.NewConfig/InitConnection/CheckConnectivity; view/app.go:113 watch.NewFactory.

## Scope
- remove k8s-bound packages and their references; stub view/app boot to a generic shell (empty Browser on a placeholder resource set)
- prune go.mod to the remaining true deps; run go mod tidy; record binary size before/after
- keep: internal/ui, model1, tchart, color, slogs, config engine, view core (app/browser/table/command/actions/page_stack/help), dao type plumbing

## Acceptance criteria
- [ ] grep gate: zero `k8s.io`, `helm.sh`, `anchore`, `rakyll/hey` occurrences under cmd/ internal/ main.go
- [ ] `go build ./...`, `go vet ./...`, `go test ./...` green on the stripped tree
- [ ] `g1t --version` runs and prints a g1t version string
- [ ] binary size before/after recorded in PoW

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- stdlib (removal)

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 16h human dev
Measurement: grep gates + full gate suite green + size table in PoW
Do not touch: dao/types.go Factory+Accessor seam shape (T-seam builds on it); internal/ui, internal/model1, internal/config sources


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batch-01, 2026-12-05) — operative overrides (gate contradiction resolved, option A)
- This task DOES touch keep-list files where they import strip-list packages — **delete-only**: remove k8s-typed members/imports until the tree compiles; leave interface shapes intact with any-typed or TODO-marked seams; designing replacement types is t1_3's. Do-not-touch reworded: "do not design the replacement types; delete-only".
- Handoff rule (write identically into t1_3): t1_2 = DELETE k8s packages and k8s-typed members until compile-green; t1_3 = ADD the neutral types (any row, matcher interface, Repo handle) and rewire callers.
- Deleted-tests criterion added to AC: every deleted test file is listed in PoW; no test deleted from a keep-list package without a replacement note.
- Module rename is IN this task (sed module path + import rewrite + go build), before the strip lands green — it unblocks the g1t --version AC and all downstream rebrand ordering.
- Record binary size BEFORE the strip first (one `make build` on the untouched tree) — the worker cannot reconstruct it afterwards.
- tdd stays only if the worker ships the compile/grep gate as a test; otherwise drop it from the dispatch.
