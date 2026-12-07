// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"strconv"

	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/resource"
)

const (
	colText     = "TEXT"
	binaryRowID = "binary"
)

var defaultBlobHeader = model1.Header{
	model1.HeaderColumn{Name: colLine},
	model1.HeaderColumn{Name: colText},
}

// Blob renders one blob line; the row identity is the line number, or binary for a binary blob.
type Blob struct {
	Base
}

// Header returns a header row.
func (Blob) Header(string) model1.Header {
	return defaultBlobHeader
}

// Render renders one blob line to screen.
func (Blob) Render(o resource.Object, _ string, r *model1.Row) error {
	res, ok := o.(BlobRes)
	if !ok {
		return fmt.Errorf("expected BlobRes, but got %T", o)
	}
	r.ID = blobRowID(res)
	r.Fields = append(r.Fields, blobLineCell(res), res.Text)

	return nil
}

// blobLineCell is the line number of a line's first physical row and empty on its continuations.
func blobLineCell(res BlobRes) string {
	if res.Cont {
		return ""
	}

	return lineNumber(res.LineNo)
}

func blobRowID(res BlobRes) string {
	if res.LineNo == 0 {
		return binaryRowID
	}

	return strconv.Itoa(res.LineNo)
}

// BlobRes is one blob line as a renderer payload, or one physical row of it when a wrap splits the line.
type BlobRes struct {
	LineNo int
	Text   string
	// Cont marks a wrapped continuation of LineNo's line: it carries the line's identity and leaves the gutter empty.
	Cont bool
}
