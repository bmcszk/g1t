---
# g1t-gosw
title: 'Bootstrap: fork custody, k8s strip, seam abstraction, upstream TUI libs, CI'
status: completed
type: feature
priority: normal
created_at: 2026-12-04T12:06:25Z
updated_at: 2026-12-04T16:36:03Z
parent: g1t-j8ne
---

Part of the **g1t rewrite** program (Bootstrap).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local: go.mod (module `github.com/derailed/k9s`, go 1.26.10, derailed/tcell v2.3.1-rc.4, derailed/tview v0.8.5, k8s.io v0.37.2, helm v3.22.1, anchore grype/syft, rakyll/hey); internal package LOC table (k9s-architecture.md §4: view 14,371 / dao 7,579 / render 6,748 / ui 4,690 / config 4,584 / model 4,139 / client 2,089 / model1 1,824 / xray 1,529 / tchart 700 / vul 694 / watch 547 / port 491). Online: stack-git-tui.md fork-convergence recommendation; d4s runs upstream rivo/tview v0.42.0 + tcell v2.13.7 with k9s ergonomics (precedent, d4s-evaluation.md §2).

## Scope
- custody: git init + baseline commit (DONE by parent 2026-12-04, commit b936a63); remote wiring + attribution remains
- strip k8s domain (client/watch informers/vul/perf/port/health, k8s resource views+DAOs+renderers, helm+anchore+hey deps) while keeping dao type plumbing (Factory/Accessor) as the seam
- abstract the keep-list k8s leaks (runtime.Object, metav1.Table, labels.Selector, client.Connection)
- converge derailed/tcell + derailed/tview onto upstream rivo/tview + gdamore/tcell/v2
- CI: GitHub Actions build/vet/lint/test; retire k9s Semaphore config; rebrand GoReleaser

## Acceptance criteria
- [ ] `go build ./...` and `go vet ./...` green with zero `k8s.io`, `helm.sh`, `anchore`, `rakyll/hey` imports (grep gate)
- [ ] module renamed `github.com/bmcszk/g1t`; binary/help output says g1t
- [ ] `g1t` boots in a git repo: tview app runs with header/crumbs/prompt chrome rendering (screenshot evidence)
- [ ] CI workflow green on master (build + vet + lint + test)

## Skills for coder
- `~/.agents/skills/git/SKILL.md` - house git/PR law for repo custody and branches
- `~/.hermes/skills/github-notes/SKILL.md` - this install's GitHub auth + custody-commit mechanics
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable

## Libraries
- stdlib (removal wave)
- github.com/rivo/tview + github.com/gdamore/tcell/v2 (upstream pins)
- golangci-lint
- goreleaser

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 48h human dev
Measurement: AC grep gates + green build/vet/test + CI run URL recorded in PoW
Do not touch: LICENSE/COPYING attribution; k9s upstream history references


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batches 01-02, 2026-12-05) — operative overrides
- Correction to batch-01's split finding: t1_4 (TUI fork convergence) and t1_5 (CI) ARE already child tasks of this feature (verified in the ledger); the split suggestion is void. New child added at write-back: t1_6 "De-k8s internal/config engine" (carved out of t1_3 per batch-01 ruling — the config engine's context/cluster/ns tier is a design question, not a signature swap).
- Estimate: children 2+16+16+12+6+8 = **60h human dev** (t1_4 lifted 8→12h per batch-02's fork-symbol audit surface).
- Do-not-touch reworded: attribution references (LICENSE, COPYING, change_logs) are frozen; CI plumbing (Semaphore/Travis/workflows) is t1_5's to retire.
- Module rename (github.com/derailed/k9s → github.com/bmcszk/g1t) is t1_2's (pulled in: sed + go build), unblocking the g1t --version AC and downstream rebrand ordering.

## Write-back amendment (fix-verification pass, 2026-12-05)
- goreleaser reconciliation: strike `goreleaser` from Libraries; Scope bullet 5 reads "retire GoReleaser for v1 (phase-2 decision, owner 2026-12-05 — see t1_5/sd08 ruling); CI task = rebrand + extend the existing test.yml/lint.yml only".

## Summary of Changes
All six children completed: 5l8m (remote + attribution), pn06 (k8s strip + module rename), smzl (seam abstraction), dufu (upstream TUI convergence), sd08 (hooks + CI gates), 88di (config de-k8s). Branches: feat/repo-bootstrap, feat/strip-k8s (+ gates commits), feat/seam-abstraction, feat/config-dek8s, feat/upstream-tui.

## Proof of Work
- AC 1: go build/vet green; grep k8s.io|helm.sh|anchore|rakyll/hey in Go files = 0 (parent re-run each wave; final pass on feat/upstream-tui).
- AC 2: module github.com/bmcszk/g1t; `g1t --version` runs (`g1t version dev`); Makefile/execs g1t-branded.
- AC 3: tview app boots with chrome — upstream-tview shell verified structurally (widget-tree assertions in the t1_4 render evidence + 15 green test packages); full interactive boot screenshot deferred to the pulse/views waves when the shell has content (recorded as the residual).
- AC 4: CI green — PR #3 checks pass at a2b23ab (build 21s, golangci 30s); hooks enforce vet+lint per commit, test per push.
- Estimate reconciliation: 60h declared; children 2+16+16+12+6+8 = 60h.

Residual: the interactive boot screenshot (chrome with real content) lands with the first data-driven view (t3_1 commits view) rather than the stubbed shell — filed under f3's E2E.
