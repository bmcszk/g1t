// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"

	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/resource"
)

const (
	colTagType = "TYPE"

	tagKindAnnotated   = "annotated"
	tagKindLightweight = "lightweight"
)

var defaultTagHeader = model1.Header{
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: colTagType},
	model1.HeaderColumn{Name: colSubject},
}

// Tag renders one tag row.
type Tag struct {
	Base
}

// Header returns a header row.
func (Tag) Header(string) model1.Header {
	return defaultTagHeader
}

// Render renders one tag to screen.
func (Tag) Render(o resource.Object, _ string, r *model1.Row) error {
	res, ok := o.(TagRes)
	if !ok {
		return fmt.Errorf("expected TagRes, but got %T", o)
	}
	r.ID = res.Name
	r.Fields = append(r.Fields, res.Name, tagKind(res), res.Subject)

	return nil
}

func tagKind(res TagRes) string {
	if res.Annotated {
		return tagKindAnnotated
	}

	return tagKindLightweight
}

// TagRes is one tag as a renderer payload.
type TagRes struct {
	Name      string
	Subject   string
	Annotated bool
}
