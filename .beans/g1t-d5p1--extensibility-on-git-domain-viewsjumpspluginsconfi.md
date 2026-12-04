---
# g1t-d5p1
title: 'Extensibility on git domain: views/jumps/plugins/config'
status: draft
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T13:53:57Z
parent: g1t-c0ke
blocked_by:
    - g1t-0ogr
---

Part of the **g1t rewrite** program (Extensibility on git domain: views/jumps/plugins/config).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local: views.yaml column/sort projection (config/views.go:35 + SetViewSetting model/table.go:62); jumps JumpRule{targetGVR, labelSelector} → commit→tree/blob and branch→commits rules (config/jumps.go:21-96); plugins env substitution (view/actions.go:210-241) needs git vocabulary ($GIT_SHA/$GIT_BRANCH/$GIT_FILE); JSON-schema validation config/json/validator.go:92-96 + embedded templates (config/templates/).

## Scope
- views.yaml: custom columns + sort on git rows incl. jq expressions via gojq
- jumps.yaml: git jump rules (commit→tree, file→blame, branch→commits) + sample files
- plugins.yaml: env vocabulary GIT_* substitution + sample plugin
- g1t.yml: rename schema keys k9s→git-applicable; JSON schemas updated; per-repo override path

## Acceptance criteria
- [ ] sample views/jumps/plugins configs load + apply (tests); bad config rejected with clear error (validation test)
- [ ] jq custom column computes on a commit row (test)
- [ ] green gates

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why

## Libraries
- gojq
- yaml.v3
- xeipuuv/gojsonschema (existing)

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 10h human dev
Measurement: config-driven tests + validation error test
Do not touch: YAML schema key compat beyond the documented renames


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batch-08, 2026-12-05) — operative overrides
- jq dispatch rewritten: cust_cols.go routes gojq ONLY for runtime.Unstructured rows today — new rule: any map[string]any-shaped row → gojq; jsonpath branch dropped with the strip; two-pipe isJQSpec rule kept and documented in the sample views.yaml (spec format `COL:.author.name||`).
- Config rename surface pinned: the main file is ALREADY config.yaml; the rename = config root tag `k9s:`→`g1t:` + k9s.json schema + K9sSchema name/embed + error text + testdata fixtures + AppName (XDG dir) — HARD rename, one commit (f5 ruling); skin root NOT touched here.
- Jump keys = git/* strings; row template shape = {"id","path","branch","author","date"} documented in the sample jumps.yaml ({{.metadata.name}} templates run against it); jump validation stays warn-not-fail in v1 (behavior recorded; fatal is a v1.x change).
- Plugins: COL-<HEADER> is already generic — add GIT_SHA/GIT_BRANCH/GIT_FILE/GIT_REPO/GIT_WORKTREE producers in the commits/status/tree views' defaultEnv; plugins/ + jumps/ pruned to ~5 git samples (the 57 k8s sample plugins retired) with a dir-walk validation test added (validator_test.go pattern).
- Per-repo override deferred to t3_6's context remap — this task only wires Config.Load to merge it once the path exists. Estimate 10h → 12h.
