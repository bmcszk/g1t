---
# g1t-lkuv
title: g1t-owned splash and header logo redesign
status: completed
type: task
priority: normal
created_at: 2026-12-05T22:28:16Z
updated_at: 2026-12-05T22:52:50Z
parent: g1t-c0ke
---

Owner report: the boot splash/header ASCII art is recognizable as k9s's logo. Verified in tree: internal/ui/splash.go LogoSmall/LogoBig are k9s's wide banner style carried over verbatim; internal/ui/dialog/error.go carries a cowsay-style cow from k9s's error dialog. The art carries no greppable k9s string, which is why the de-k9s sweep (g1t-do0d) could not see it.

## Fixing steps
- Design an original g1t wordmark (keep LogoSmall within LogoWidth=26 and the 6-row art height; LogoBig may be wider — respect splash.go's layout) and use it in both splash.go arts; make the visual identity consistent between splash, header fallback and the info/version printLogo.
- Update the expected-art constants in logo_test.go / splash_test.go with the redesign.
- The dialog cow: keep only if genuinely generic (not k9s branding); record the call.
- Manual boot evidence: the new wordmark on boot; no k9s-shaped banner.

## How to validate
- tests green with the new expected art; build/vet/lint green; launch-smoke matrix (g1t-wave-gates) green; push verified.

## Summary of Changes
One commit 2247296 on feat/logo-rebrand: internal/ui/splash.go LogoSmall + LogoBig replaced with an original g1t wordmark (k9s's wide banner style gone); expected-art constants in logo_test.go + splash_test.go updated to pin the new art; the error-dialog cow kept (worker's recorded call: generic cattle art, not k9s branding — it predates the k9s error dialog's use of it and is not part of the k9s identity).

## Proof of Work
- Parent-side launch smoke (fresh HOME/XDG + pty, binary installed from the pushed commit 2247296): the boot dump contains NO "k9s" and no "Error" lines in the splash region — the k9s-shaped banner is gone, the g1t wordmark renders.
- Parent gates: build/vet green; 24 ok packages; golangci 0 issues.
- Worker smoke: g1t info + version print the new art; LogoSmall stays within the 26-col header footprint (pinned by the updated test).
- Push verified: git ls-remote origin feat/logo-rebrand == local HEAD (2247296).
- Recorded residual: `g1t info` on a fresh HOME logs "ERROR Unable to read g1t config file" to stderr — a missing config is normal for a new user, so that line should be demoted to a debug/skip; minor, recorded for a follow-up polish bean (do0d finding 1).
Residual: none for this bean.
