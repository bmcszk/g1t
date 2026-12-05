// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"context"
	"log/slog"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/slogs"
)

// DecoratorFunc decorates a string.
type DecoratorFunc func(string) string

// AgeDecorator represents a timestamped as human column.
var AgeDecorator = toAgeHuman

type Base struct {
	vs         *config.ViewSetting
	specs      ColumnSpecs
	includeObj bool
}

func (b *Base) SetIncludeObject(f bool) {
	b.includeObj = f
}

// IsGeneric identifies a generic handler.
func (*Base) IsGeneric() bool {
	return false
}

// applyCustomColumns rebuilds the row in the column order Header builds: a listed column keeps the cell the renderer
// produced for it, and a spec that adds a column takes its computed value.
func (b *Base) applyCustomColumns(dh model1.Header, r *model1.Row) {
	if b.specs.isEmpty() {
		return
	}
	o := model1.RowValues(dh, r)
	added := make(map[string]string, len(b.specs))
	for _, c := range b.specs {
		if _, ok := dh.IndexOf(c.Header.Name, true); !ok {
			added[c.Header.Name] = c.value(o)
		}
	}
	merged := b.specs.Header(dh)
	ff := make(model1.Fields, 0, len(merged))
	for _, h := range merged {
		if v, ok := added[h.Name]; ok {
			ff = append(ff, v)

			continue
		}
		if i, ok := dh.IndexOf(h.Name, true); ok && i < len(r.Fields) {
			ff = append(ff, r.Fields[i])
		}
	}
	r.Fields = ff
}

func (b *Base) doHeader(dh model1.Header) model1.Header {
	if b.specs.isEmpty() {
		return dh
	}

	return b.specs.Header(dh)
}

// SetViewSetting sets custom view settings if any.
func (b *Base) SetViewSetting(vs *config.ViewSetting) {
	var cols []string
	b.vs = vs
	if vs != nil {
		cols = vs.Columns
	}
	specs, err := NewColsSpecs(cols...).parseSpecs()
	if err != nil {
		slog.Error("Unable to grok custom columns", slogs.Error, err)
		return
	}
	b.specs = specs
}

// ColorerFunc colors a resource row.
func (*Base) ColorerFunc() model1.ColorerFunc {
	return model1.DefaultColorer
}

// Happy returns true if resource is happy, false otherwise.
func (*Base) Happy(string, *model1.Row) bool {
	return true
}

// Healthy checks if the resource is healthy.
func (*Base) Healthy(context.Context, any) error {
	return nil
}
