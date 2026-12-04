// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"github.com/bmcszk/g1t/internal/model1"
)

// Table renders a tabular resource to screen.
type Table struct {
	Base
	header model1.Header
}

func (*Table) IsGeneric() bool {
	return true
}

// ColorerFunc colors a resource row.
func (*Table) ColorerFunc() model1.ColorerFunc {
	return model1.DefaultColorer
}

// Header returns a header row.
func (t *Table) Header(string) model1.Header {
	return t.doHeader(t.header)
}
