---
# g1t-icdf
title: g1t info logs ERROR on a fresh HOME's missing config
status: draft
type: bug
priority: normal
created_at: 2026-12-05T22:52:50Z
updated_at: 2026-12-05T22:52:50Z
parent: g1t-08fe
---

Found in the lkuv wave (worker + parent smoke): `g1t info` on a fresh HOME prints `ERROR Unable to read g1t config file ...` to stderr. A missing config file is the NORMAL state for a new user — the log level is wrong (error) and the wording is noise.

## Fixing steps
- demote to debug (or skip silently when the file does not exist); the config loader's not-exist path should not surface as an ERROR to a fresh user.

## How to validate
- `g1t info` on a fresh HOME prints the info without an ERROR line; suite green.
