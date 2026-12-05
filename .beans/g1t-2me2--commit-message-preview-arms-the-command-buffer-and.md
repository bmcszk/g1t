---
# g1t-2me2
title: Commit-message preview arms the command buffer and swallows later :commands
status: draft
type: bug
priority: normal
created_at: 2026-12-05T01:01:37Z
updated_at: 2026-12-05T01:01:37Z
parent: g1t-08fe
---

Found by the t3_8 recorded key-script harness (feat/views-e2e, commit bd2b73c; reproduction in `.hermes/lane/g1t-plan/t3_8-wave.log`):

After the status view commits, the commit-message preview arms the app command buffer with no prompt focus, so every later `:command` typed in that session is swallowed until something clears the buffer. The E2E script works around it by running its command steps before the commit step.

## Suggested fix (worker's, unverified)
Make `previewCommit` set the text without arming the buffer — or let `activateCmd` arm the prompt when the buffer holds text but has no focus.

## How to validate
- The recorded script runs its `:command` steps AFTER the commit step and passes (currently it must run them before).

## Related beans
- Sibling finding from the same harness: `n` is bound to nothing on git lists (next-match jump gap) — product decision bean if wanted.
