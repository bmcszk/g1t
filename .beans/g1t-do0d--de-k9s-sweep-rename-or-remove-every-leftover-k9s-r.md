---
# g1t-do0d
title: 'De-k9s sweep: rename or remove every leftover k9s reference'
status: completed
type: task
priority: normal
created_at: 2026-12-05T21:26:25Z
updated_at: 2026-12-05T22:28:16Z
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

## Summary of Changes
Three commits on chore/dek9s-sweep (stacked on fix/bare-start): d82fe71 renames every k9s identifier, env value and comment to g1t truth (K9sEnv* → G1tEnv*, K9sLogsFile → G1tLogsFile, initK9sEnvLocs → initG1tEnvLocs, the k9s.log default → g1t.log, testdata/data/k9s/ fixture dirs moved, schema desc strings, flash strings — old→new env mapping recorded in the lane log); 93de3e0 drops the k9s-era repo files and rebrands the .github issue templates + removes the dependabot kubernetes group + the dead Makefile kubectl target.

## Proof of Work (parent gates)
- go build/vet green; 24 ok packages; golangci 0 issues.
- Grep gate classified (parent, exact command in the lane log): 218 non-test .go hits → 215 are `// Copyright Authors of K9s` Apache-2.0 attribution headers (KEEP — legally required for a derivative) + 3 are the owner-ruled skin `k9s:` compat keys (styles.go G1t root json:"k9s", k9sRevColor, context yaml:"k9s"). ZERO product-string hits remain.
- Non-Go: templates/dependabot/Makefile swept by 93de3e0; skins root + NOTICE untouched.
- Push verified: git ls-remote origin chore/dek9s-sweep == local HEAD (93de3e0).
Residual: the splash/header ASCII art the owner flagged reads as k9s's banner — it carries no greppable k9s string, so it was invisible to this sweep's gate; the owner-ordered logo redesign is filed as its own bean (parent).
