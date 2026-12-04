// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/resource"
)

// readAccessorRows loads one registered git resource and hands back its typed rows.
func readAccessorRows[T any](ctx context.Context, gvr resource.GVR, path string) ([]T, error) {
	accessor, err := dao.AccessorFor(nil, gvr)
	if err != nil {
		return nil, fmt.Errorf("%s accessor: %w", gvr, err)
	}

	return readRows[T](ctx, accessor, path)
}

// readRows hands back the typed rows one git loader lists, or names the payload that came back instead.
func readRows[T any](ctx context.Context, lister dao.Lister, path string) ([]T, error) {
	oo, err := lister.List(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}

	var zero T
	rows := make([]T, 0, len(oo))
	for _, o := range oo {
		row, ok := o.(T)
		if !ok {
			return nil, fmt.Errorf("expected %T, but got %T", zero, o)
		}
		rows = append(rows, row)
	}

	return rows, nil
}

// indexRows remembers loaded rows under the identity the renderer printed, which is what the key handlers resolve.
func indexRows[T any](rows []T, key func(T) string) map[string]T {
	index := make(map[string]T, len(rows))
	for _, row := range rows {
		index[key(row)] = row
	}

	return index
}

// gitTableData renders payloads into the table data a git view feeds its model, in git's own row order.
func gitTableData(
	gvr resource.GVR,
	ns string,
	header model1.Header,
	payloads []resource.Object,
	renderer model1.Renderer,
) (*model1.TableData, error) {
	rendered := make(model1.Rows, len(payloads))
	if err := model1.Hydrate("", payloads, rendered, renderer); err != nil {
		return nil, fmt.Errorf("render %s: %w", gvr, err)
	}
	ee := make([]model1.RowEvent, 0, len(rendered))
	for i, row := range rendered {
		row.Fields = append(row.Fields, fmt.Sprintf("%08d", i))
		ee = append(ee, model1.NewRowEvent(model1.EventAdd, row))
	}
	data := model1.NewTableDataWithRows(gvr, header, model1.NewRowEventsWithEvts(ee...))
	data.SetHeader(ns, header)

	return data, nil
}

// ordinalHeader appends the hidden load-order column: the table sorts rows, and sorting a visible column would
// reorder a load away from the order git printed it in.
func ordinalHeader(h model1.Header) model1.Header {
	return append(h, model1.HeaderColumn{Name: colOrdinal, Attrs: model1.Attrs{Hide: true}})
}

// paint replaces the model and draws it; Start runs on the event loop, so the draw stays synchronous here.
func paint(table *Table, m *model.Table, data *model1.TableData) {
	m.Update(data)
	table.UpdateUI(table.Update(data, false), data)
}
