// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"time"

	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/resource"
)

const colRef = "REF"

var defaultStashHeader = model1.Header{
	model1.HeaderColumn{Name: colRef},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
	model1.HeaderColumn{Name: colMessage},
}

// Stash renders one stash entry; the row identity is the entry ref the key handlers resolve.
type Stash struct {
	Base
}

// Header returns a header row.
func (Stash) Header(string) model1.Header {
	return defaultStashHeader
}

// Render renders one stash entry to screen.
func (Stash) Render(o resource.Object, _ string, r *model1.Row) error {
	res, ok := o.(StashRes)
	if !ok {
		return fmt.Errorf("expected StashRes, but got %T", o)
	}
	r.ID = res.Ref
	r.Age = res.Date
	r.Fields = append(r.Fields, res.Ref, res.Date.Format(commitDateFormat), res.Message)

	return nil
}

// StashRes is one stash entry as a renderer payload.
type StashRes struct {
	Ref     string
	Date    time.Time
	Message string
}
