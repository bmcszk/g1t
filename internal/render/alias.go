// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bmcszk/g1t/internal/model1"
)

var defaultAliasHeader = model1.Header{
	model1.HeaderColumn{Name: "RESOURCE"},
	model1.HeaderColumn{Name: "GROUP"},
	model1.HeaderColumn{Name: colVersion},
	model1.HeaderColumn{Name: "COMMAND"},
}

// Alias renders an aliases to screen.
type Alias struct {
	Base
}

// Header returns a header row.
func (Alias) Header(string) model1.Header {
	return defaultAliasHeader
}

// Render renders an alias resource to screen.
func (Alias) Render(o any, _ string, r *model1.Row) error {
	a, ok := o.(AliasRes)
	if !ok {
		return fmt.Errorf("expected AliasRes, but got %T", o)
	}
	slices.Sort(a.Aliases)

	// TODO(t1_3): seam — alias targets carry no resource identity until the neutral resource type lands.
	r.ID = fmt.Sprint(a.GVR)
	r.Fields = append(r.Fields, strings.Join(a.Aliases, " "))

	return nil
}

// ----------------------------------------------------------------------------
// Helpers...

// AliasRes represents an alias resource.
type AliasRes struct {
	// TODO(t1_3): seam — was *client.GVR.
	GVR     any
	Aliases []string
}
