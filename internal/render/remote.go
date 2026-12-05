// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"strings"

	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/resource"
)

const (
	colFetch    = "FETCH"
	colPush     = "PUSH"
	colBranches = "BRANCHES"

	remoteBranchSeparator = ", "
)

var defaultRemoteHeader = model1.Header{
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: colFetch},
	model1.HeaderColumn{Name: colPush},
	model1.HeaderColumn{Name: colBranches},
}

// Remote renders one remote and the branches it carries.
type Remote struct {
	Base
}

// Header returns a header row.
func (Remote) Header(string) model1.Header {
	return defaultRemoteHeader
}

// Render renders one remote to screen.
func (Remote) Render(o resource.Object, _ string, r *model1.Row) error {
	res, ok := o.(RemoteRes)
	if !ok {
		return fmt.Errorf("expected RemoteRes, but got %T", o)
	}
	r.ID = res.Name
	r.Fields = append(r.Fields, res.Name, res.FetchURL, res.PushURL, strings.Join(res.Branches, remoteBranchSeparator))

	return nil
}

// RemoteRes is one remote as a renderer payload.
type RemoteRes struct {
	Name     string
	FetchURL string
	PushURL  string
	Branches []string
}
