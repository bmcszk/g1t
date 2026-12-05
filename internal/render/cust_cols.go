// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/itchyny/gojq"

	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/slogs"
)

// ColsSpecs represents a collection of column specification ie NAME:spec|flags.
type ColsSpecs []string

// NewColsSpecs returns a new instance.
func NewColsSpecs(cols ...string) ColsSpecs {
	return ColsSpecs(cols)
}

func (cc ColsSpecs) parseSpecs() (ColumnSpecs, error) {
	specs := make(ColumnSpecs, 0, len(cc))

	for _, c := range cc {
		def, err := parse(c)
		if err != nil {
			return nil, err
		}
		specs = append(specs, ColumnSpec{
			Header: def.toHeaderCol(),
			Spec:   def.spec,
			JQ:     def.jq,
		})
	}

	return specs, nil
}

// RenderedCols tracks a collection of column header and cust column parse expression.
type RenderedCols []RenderedCol

// HasHeader checks if a given header is present in the collection.
func (rr RenderedCols) HasHeader(n string) bool {
	for _, r := range rr {
		if r.has(n) {
			return true
		}
	}

	return false
}

// RenderedCol represents a column header and a column spec.
type RenderedCol struct {
	Header model1.HeaderColumn
	Value  string
}

// Has checks if the header column match the given name.
func (r RenderedCol) has(n string) bool {
	return r.Header.Name == n
}

// ColumnSpec tracks a header column and an options cust column spec.
type ColumnSpec struct {
	Header model1.HeaderColumn
	Spec   string
	JQ     bool
}

// ColumnSpecs tracks a collection of column specs.
type ColumnSpecs []ColumnSpec

func (c ColumnSpecs) isEmpty() bool {
	return len(c) == 0
}

// Header builds a new header that is a super set of custom and/or default header.
func (cc ColumnSpecs) Header(rh model1.Header) model1.Header {
	hh := make(model1.Header, 0, len(cc))
	for _, h := range cc {
		hh = append(hh, h.Header)
	}

	for _, h := range rh {
		if idx, ok := hh.IndexOf(h.Name, true); ok {
			hh[idx].Attrs = hh[idx].Merge(h.Attrs)
			continue
		}
		hh = append(hh, h)
	}

	return hh
}

// values resolves the custom columns of one row against its cell map, in spec order.
func (cc ColumnSpecs) values(o map[string]any) []string {
	vv := make([]string, 0, len(cc))
	for _, c := range cc {
		vv = append(vv, c.value(o))
	}

	return vv
}

// value resolves one custom column: a bare name copies that cell, a two-pipe spec runs jq over the row map.
func (c ColumnSpec) value(o map[string]any) string {
	if c.Spec == "" {
		v, ok := o[strings.ToLower(c.Header.Name)]
		if !ok {
			return NAValue
		}

		return fmt.Sprintf("%v", v)
	}
	if !c.JQ {
		slog.Warn("Custom column needs the two-pipe jq spec; left empty", slogs.Name, c.Header.Name)

		return NAValue
	}
	v, ok := jqValue(c.Spec, o)
	if !ok {
		return NAValue
	}

	return v
}

// jqValue runs one jq expression over the row map; the flag reports whether it produced a value.
func jqValue(spec string, o map[string]any) (string, bool) {
	q, err := gojq.Parse(spec)
	if err != nil {
		slog.Warn("Unable to parse jq expression", slogs.Name, spec, slogs.Error, err)

		return "", false
	}
	vv := make([]string, 0, 4)
	iter := q.Run(o)
	for v, ok := iter.Next(); ok; v, ok = iter.Next() {
		if err, isErr := v.(error); isErr {
			if errors.Is(err, new(gojq.HaltError)) {
				break
			}
			slog.Error("jq expression evaluation failed", slogs.Error, err)

			continue
		}
		vv = append(vv, fmt.Sprintf("%v", v))
	}
	if len(vv) == 0 {
		return "", false
	}

	return strings.Join(vv, ","), true
}
