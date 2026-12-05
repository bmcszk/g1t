// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"log/slog"
	"regexp"
	"strings"

	"github.com/rivo/tview"

	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/slogs"
)

var fullRX = regexp.MustCompile(`^([\w\s%/-]+):?([\w\W]*?)(?:\|([NTWSLRH]{0,3}))?$`)

type colAttr byte

const (
	jqMarker = "|"

	number     colAttr = 'N'
	age        colAttr = 'T'
	wide       colAttr = 'W'
	show       colAttr = 'S'
	alignLeft  colAttr = 'L'
	alignRight colAttr = 'R'
	hide       colAttr = 'H'
)

type colAttrs struct {
	align    int
	mx       bool
	mxc      bool
	mxm      bool
	time     bool
	wide     bool
	show     bool
	hide     bool
	capacity bool
}

func newColFlags(flags string) colAttrs {
	c := colAttrs{
		align: tview.AlignLeft,
		wide:  false,
	}
	for _, b := range []byte(flags) {
		switch colAttr(b) {
		case hide:
			c.hide = true
		case wide:
			c.wide, c.show = true, false
		case show:
			c.show, c.wide = true, false
		case alignLeft:
			c.align = tview.AlignLeft
		case alignRight:
			c.align = tview.AlignRight
		case age:
			c.time = true
		case number:
			c.capacity, c.align = true, tview.AlignRight
		default:
			slog.Warn("Unknown column attribute", slogs.Attr, b)
		}
	}

	return c
}

type colDef struct {
	colAttrs

	name string
	idx  int
	spec string
	jq   bool
}

func parse(s string) (colDef, error) {
	mm := fullRX.FindStringSubmatch(s)
	if len(mm) != 4 {
		return colDef{idx: -1}, fmt.Errorf("invalid column definition %q", s)
	}

	return colDef{
		name:     mm[1],
		idx:      -1,
		spec:     strings.TrimSuffix(mm[2], jqMarker),
		jq:       isJQSpec(s),
		colAttrs: newColFlags(mm[3]),
	}, nil
}

// isJQSpec reports whether a column definition carries the two-pipe jq marker, the way a jq expression is told apart
// from a bare column name: the expression may itself use `|`, so one more pipe closes it.
func isJQSpec(def string) bool {
	return len(strings.Split(def, "|")) > 2
}

func (c colDef) toHeaderCol() model1.HeaderColumn {
	return model1.HeaderColumn{
		Name: c.name,
		Attrs: model1.Attrs{
			Align:    c.align,
			Wide:     c.wide,
			Show:     c.show,
			Time:     c.time,
			MX:       c.mx,
			MXC:      c.mxc,
			MXM:      c.mxm,
			Hide:     c.hide,
			Capacity: c.capacity,
		},
	}
}
