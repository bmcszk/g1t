// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"

	"github.com/bmcszk/g1t/internal/resource"
)

// showRowText opens the full content of one row in a wrapped popup; it is the affordance every view whose column can
// clip offers, so a row cut at the viewport edge stays readable. The popup carries no write keys.
func showRowText(app *App, gvr resource.GVR, subject string, lines []string) {
	details := NewDetails(app, string(gvr), subject, contentTXT, false).Update(strings.Join(lines, "\n"))
	if err := app.inject(details, false); err != nil {
		app.Flash().Err(err)
	}
}
