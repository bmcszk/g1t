// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"strconv"
	"time"

	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/resource"
)

var defaultBlameHeader = model1.Header{
	model1.HeaderColumn{Name: colLine},
	model1.HeaderColumn{Name: colCommit},
	model1.HeaderColumn{Name: colAuthor},
	model1.HeaderColumn{Name: colDate, Attrs: model1.Attrs{Time: true}},
	model1.HeaderColumn{Name: colText},
}

// Blame renders one annotated source line; the row identity is the line number the enter key resolves to a commit.
type Blame struct {
	Base
}

// Header returns a header row.
func (Blame) Header(string) model1.Header {
	return defaultBlameHeader
}

// Render renders one annotated source line to screen.
func (Blame) Render(o resource.Object, _ string, r *model1.Row) error {
	res, ok := o.(BlameRes)
	if !ok {
		return fmt.Errorf("expected BlameRes, but got %T", o)
	}
	r.ID = strconv.Itoa(res.LineNo)
	r.Age = res.Date
	r.Fields = append(r.Fields, r.ID, shortenSHA(res.SHA), res.Author, res.Date.Format(commitDateFormat), res.Text)

	return nil
}

// BlameRes is one annotated source line as a renderer payload.
type BlameRes struct {
	LineNo int
	SHA    string
	Author string
	Date   time.Time
	Text   string
}
