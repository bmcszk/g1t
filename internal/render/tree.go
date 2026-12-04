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
	colLine = "LINE"

	treeKindDir = "tree"
	treeSizeNA  = int64(-1)
)

var defaultTreeHeader = model1.Header{
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: colType},
	model1.HeaderColumn{Name: colSize},
}

// Tree renders one tree entry; the row identity is the full path the blob drill resolves.
type Tree struct {
	Base
}

// Header returns a header row.
func (Tree) Header(string) model1.Header {
	return defaultTreeHeader
}

// Render renders one tree entry to screen.
func (Tree) Render(o resource.Object, _ string, r *model1.Row) error {
	res, ok := o.(TreeRes)
	if !ok {
		return fmt.Errorf("expected TreeRes, but got %T", o)
	}
	r.ID = res.Path
	r.Fields = append(r.Fields, treeName(res), res.Kind, treeSize(res))

	return nil
}

// treeName marks a directory with a trailing slash, the one cue that enter browses instead of opening.
func treeName(res TreeRes) string {
	if res.Kind == treeKindDir {
		return res.Name + "/"
	}

	return res.Name
}

func treeSize(res TreeRes) string {
	if res.Kind == treeKindDir {
		return ""
	}

	return strconv.FormatInt(max(res.Size, 0), 10)
}

// TreeRes is one tree entry as a renderer payload.
type TreeRes struct {
	Name string
	Path string
	Kind string
	Size int64
}
