---
# g1t-lkuv
title: g1t-owned splash and header logo redesign
status: todo
type: task
priority: normal
created_at: 2026-12-05T22:28:16Z
updated_at: 2026-12-05T22:28:16Z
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
