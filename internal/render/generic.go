// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"github.com/bmcszk/g1t/internal/model1"
)

var defaultGENHeader = model1.Header{
	model1.HeaderColumn{Name: colNamespace},
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// Generic renders a generic resource to screen.
type Generic struct {
	Base
}

// Header returns a header row.
func (m Generic) Header(_ string) model1.Header {
	return m.doHeader(defaultGENHeader)
}
