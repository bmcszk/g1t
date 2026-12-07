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
	colUpstream = "UPSTREAM"
	colAhead    = "AHEAD"
	colBehind   = "BEHIND"

	branchHeadMarker = "* "
)

var defaultBranchHeader = model1.Header{
	model1.HeaderColumn{Name: colSection},
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: colUpstream},
	model1.HeaderColumn{Name: colAhead},
	model1.HeaderColumn{Name: colBehind},
	model1.HeaderColumn{Name: colSubject},
}

// Branch renders one branch row; the checked-out row carries the head marker in its name cell.
type Branch struct {
	Base
}

// Header returns a header row.
func (Branch) Header(string) model1.Header {
	return defaultBranchHeader
}

// Render renders one branch to screen.
func (Branch) Render(o resource.Object, _ string, r *model1.Row) error {
	res, ok := o.(BranchRes)
	if !ok {
		return fmt.Errorf("expected BranchRes, but got %T", o)
	}
	r.ID = res.Name
	r.Fields = append(r.Fields,
		res.Section,
		branchName(&res),
		res.Upstream,
		strconv.Itoa(res.Ahead),
		strconv.Itoa(res.Behind),
		res.Subject,
	)

	return nil
}

func branchName(res *BranchRes) string {
	if res.Head {
		return branchHeadMarker + res.Name
	}

	return res.Name
}

// BranchRes is one branch row as a renderer payload.
type BranchRes struct {
	Section  string
	Name     string
	Upstream string
	Ahead    int
	Behind   int
	Head     bool
	Subject  string
}
