---
# g1t-88di
title: De-k8s internal/config engine
status: completed
type: task
priority: normal
created_at: 2026-12-04T13:54:28Z
updated_at: 2026-12-04T15:56:39Z
parent: g1t-gosw
blocked_by:
    - g1t-pn06
---

Carved out of t1_3 (Seam abstraction) per the brainer batch-01 ruling: the config engine's context/cluster/ns model is a design question, not a signature swap.

Deep-research base: `.hermes/lane/g1t-plan/research/` (k9s-architecture.md §5, batch-01/batch-08 verdicts).

## Research
- Local: internal/config/config.go:17,20,84 (genericclioptions.ConfigFlags in Refine); internal/config/k9s.go:20,64-65 (client.Connection, data.KubeSettings); internal/config/views.go (imports client+data); internal/ui/config.go:248-282 (activeSkin per-context tier); internal/config/files.go:26-27 (AppName = "k9s" → XDG dirs).

## Scope
- remove client.Connection / data.KubeSettings / genericclioptions.ConfigFlags from the config engine; Configurator runs on the git-era Repo handle from t1_3
- context/cluster/ns tier → repo/worktree tier decision: v1 = current repo only + dirCmd repo switcher; per-repo config tier decided here (g1t.yml in worktree or dropped)
- AppName / config-root rename handled in t5_4 (not here)
- rewrite the k8s-mock-coupled config tests against the git-era Configurator

## Acceptance criteria
- [ ] grep gate: zero `client.Connection`, `KubeSettings`, `genericclioptions` under internal/config
- [ ] build + vet + rewritten config tests green
- [ ] per-repo config tier decision recorded in this bean body

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules
- `~/.agents/skills/go-tests/SKILL.md` - test law
- `~/.agents/skills/coding-rules/SKILL.md` - style caps
- `~/.agents/skills/tdd/SKILL.md` - RED first on the rewritten config tests

## Libraries
- existing config engine packages

## Triage
brainer pass owed (carved from batch-01 t1_3 ruling at write-back 2026-12-05; inherits the batch verdicts' evidence by citation).

Estimate: 8h human dev
Measurement: grep gate + green tests
Do not touch: config-root `k9s:`→`g1t:` rename (t5_4's); skin schema

## Summary of Changes
Three commits on feat/config-dek8s (stacked on the seam tip): (1) data.KubeSettings handle dropped; (2) benchmark config scaffolding deleted (template + EnsureBenchmarksCfgFile + Configurator.BenchFile — no git meaning); (3) internal/ui config tests now drive the Configurator from a loaded config file (no MockConnection/KubeSettings/ActivateContext). Per-repo g1t.yml read DEFERRED (recorded in the lane log); per-context tier survives only while internal/view still calls it.

## Proof of Work
- Parent-side gate re-runs (this pass): grep client.Connection|KubeSettings|genericclioptions under internal/{config,ui} = 0; go build/vet green; go test green (15 package ok lines).
- Push verified: git ls-remote origin feat/config-dek8s == local HEAD (d56e03f). The worker parked the parent's uncommitted .beans/ writes in a stash to satisfy the dirty-tree pre-push guard, pushed, popped, and verified md5-identity — disclosed in the lane log; no .beans content touched by the worker.
- RED baseline + per-gate runs: `.hermes/lane/g1t-plan/t1_6-wave.log`.

Residual: per-repo config read is the deferred decision (t5_4 wires Config.Load when the context remap in t3_6 decides the path).
