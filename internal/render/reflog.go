// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"time"

	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/resource"
)

var defaultReflogHeader = model1.Header{
	model1.HeaderColumn{Name: colRef},
	model1.HeaderColumn{Name: colCommit},
	model1.HeaderColumn{Name: colDate, Attrs: model1.Attrs{Time: true}},
	model1.HeaderColumn{Name: colSubject},
}

// Reflog renders one HEAD reflog entry; the row identity is its ref, which the entry keys resolve.
type Reflog struct {
	Base
}

// Header returns a header row.
func (Reflog) Header(string) model1.Header {
	return defaultReflogHeader
}

// Render renders one reflog entry to screen.
func (Reflog) Render(o resource.Object, _ string, r *model1.Row) error {
	res, ok := o.(ReflogRes)
	if !ok {
		return fmt.Errorf("expected ReflogRes, but got %T", o)
	}
	r.ID = res.Ref
	r.Age = res.Date
	r.Fields = append(r.Fields, res.Ref, shortenSHA(res.OID), res.Date.Format(commitDateFormat), res.Subject)

	return nil
}

// ReflogRes is one reflog entry as a renderer payload.
type ReflogRes struct {
	Ref     string
	OID     string
	Date    time.Time
	Subject string
}
