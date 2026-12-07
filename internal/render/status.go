// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"context"
	"fmt"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/resource"
)

const (
	colSection = "SECTION"
	colCode    = "CODE"
	colPath    = "PATH"

	statusIDSeparator = ":"
)

var defaultStatusHeader = model1.Header{
	model1.HeaderColumn{Name: colSection},
	model1.HeaderColumn{Name: colCode},
	model1.HeaderColumn{Name: colPath},
}

// Status renders one changed path; a path that sits in two sections renders as two rows, so the section is part of
// the row identity.
type Status struct{}

// IsGeneric identifies a generic handler.
func (Status) IsGeneric() bool {
	return false
}

// Healthy checks if the resource is healthy.
func (Status) Healthy(context.Context, any) error {
	return nil
}

// ColorerFunc colors a resource row.
func (Status) ColorerFunc() model1.ColorerFunc {
	return model1.DefaultColorer
}

// SetViewSetting sets custom view settings if any.
func (Status) SetViewSetting(*config.ViewSetting) {}

// Header returns a header row.
func (Status) Header(string) model1.Header {
	return defaultStatusHeader
}

// Render renders one status row to screen.
func (Status) Render(o resource.Object, _ string, r *model1.Row) error {
	res, ok := o.(StatusRes)
	if !ok {
		return fmt.Errorf("expected StatusRes, but got %T", o)
	}
	r.ID = res.Section + statusIDSeparator + res.Path
	r.Fields = append(r.Fields, res.Section, res.Code, res.Path)

	return nil
}

// StatusRes is one changed path as a renderer payload.
type StatusRes struct {
	Path    string
	Section string
	Code    string
}
