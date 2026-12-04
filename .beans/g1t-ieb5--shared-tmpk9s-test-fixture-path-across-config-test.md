---
# g1t-ieb5
title: Shared /tmp/k9s-test fixture path across config test packages
status: draft
type: bug
priority: normal
created_at: 2026-12-04T15:44:39Z
updated_at: 2026-12-04T15:44:39Z
parent: g1t-08fe
---

Worker-reported during t1_3 (g1t-w3-t13-seam contract, fix commit ccf3c7e isolated the skin fixture; this sibling class remains):

`/tmp/k9s-test` is a literal shared path used by internal/config/files_test.go, internal/config/files_test.go siblings (flags_test.go) and internal/config/data/helpers_test.go (TestEnsureDirPathNone / TestEnsureDirPathNoOpt RemoveAll + recreate with mode 0774). Parallel package runs can collide (same class as the skin-fixture race fixed in ccf3c7e).

## Fixing steps
- sweep the three test files to t.TempDir()-based paths; assert the mode on the temp dir instead of the fixed literal.

## How to validate
- `go test ./internal/config/... -count=1` green x10 consecutive runs; no shared literal remains (grep /tmp/k9s-test = 0).

## Related beans
- Sibling of the skin-fixture isolation fixed inside "Seam abstraction: de-k8s the keep-list signatures" (commit ccf3c7e).
