---
# g1t-do0d
title: 'De-k9s sweep: rename or remove every leftover k9s reference'
status: draft
type: task
priority: normal
created_at: 2026-12-05T21:26:25Z
updated_at: 2026-12-05T21:26:25Z
parent: g1t-c0ke
---

Owner order: sweep and replace/remove every k9s code reference. Inventory (parent grep, 2026-12-05, non-test *.go): ~471 k9s-flavored lines, 4 derailed, 1 kubectl; hottest dirs: internal/view (40 files), internal/ui (23), internal/render (22), internal/dao (20), internal/config (17), internal/model (16), internal/gitops (15). Non-Go: .github ISSUE_TEMPLATEs + dependabot.yml (kubernetes group — the PR it opened is obsolete), internal/config/data/testdata/data/k9s/ fixture dirs, json schemas (hotkeys.json, skin.json desc strings), Makefile kubectl-stable-version target.

## Fixing steps
1. Inventory pass: full grep matrix (k9s|K9s|K9S|derailed|kubectl|kubernetes) over *.go (+_test), yml/yaml/json/md, Makefile, scripts; classify each hit: RENAME / DELETE / KEEP (record why).
2. Keep-list (HARD, do not touch): skins' `k9s:` config root + its schema `k9s` property + compat test (owner compat ruling), NOTICE/README Attribution, docs/seam.md + docs/fork-deltas.md, .hermes/ + .beans/, CHANGELOG/.
3. Rename identifiers/values: K9sEnv* (and their string VALUES if k9s-flavored — record old→new env mapping), K9sLogsFile, initK9sEnvLocs, k9sFlags/k9sCfg-style locals, "k9s.log" default log name, testdata data/k9s/ dirs, schema desc strings, cmd descriptions, Makefile kubectl target (delete — dead post-strip), .github templates rebrand, dependabot kubernetes group removal.
4. Comments: stale k9s comments rewritten to g1t truth or deleted (no new comment text).

## How to validate
- Post-sweep grep gate (record exact command): `grep -rni "k9s\|derailed\|kubectl\|kubernetes" --include="*.go" . | grep -v _test.go` → only KEEP-list hits (expect 0 product hits; skin-root/schema lines are the allowed residue, counted and listed).
- Non-test string audit: `go run` / boot smoke (`g1t --version|info|help`) shows no k9s text on the first-contact surface.
- Full suite green; build/vet/golangci green; launch-smoke matrix (g1t-wave-gates skill) green.
- A compat test proves skins still load via the k9s: root.
