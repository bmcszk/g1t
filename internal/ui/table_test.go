// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui_test

import (
	"context"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal"
	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
)

func TestTableNew(t *testing.T) {
	v := ui.NewTable("fred")
	v.Init(makeContext())

	assert.Equal(t, resource.GVR("fred"), v.GVR())
}

func TestTableUpdate(t *testing.T) {
	v := ui.NewTable("fred")
	v.Init(makeContext())

	data := makeTableData()
	cdata := v.Update(data, false)
	v.UpdateUI(cdata, data)

	assert.Equal(t, data.RowCount()+1, v.GetRowCount())
	assert.Equal(t, data.HeaderCount(), v.GetColumnCount())
}

func TestTableSelection(t *testing.T) {
	v := ui.NewTable("fred")
	v.Init(makeContext())
	m := new(mockModel)
	v.SetModel(m)
	data := m.Peek()
	cdata := v.Update(data, false)
	v.UpdateUI(cdata, data)
	v.SelectRow(1, 0, true)

	r := v.GetSelectedRow("r1")
	if r != nil {
		assert.Equal(t, model1.Row{ID: "r1", Fields: model1.Fields{"blee", "duh", "fred"}}, *r)
	}
	assert.Equal(t, "r1", v.GetSelectedItem())
	assert.Equal(t, "blee", v.GetSelectedCell(0))
	assert.Equal(t, 1, v.GetSelectedRowIndex())
	assert.Equal(t, []string{"r1"}, v.GetSelectedItems())

	v.ClearSelection()
	v.SelectFirstRow()
	assert.Equal(t, 1, v.GetSelectedRowIndex())
}

// ----------------------------------------------------------------------------
// Helpers...

type mockModel struct{}

var _ ui.Tabular = &mockModel{}

func (*mockModel) SetViewSetting(context.Context, *config.ViewSetting) {}
func (*mockModel) SetInstance(string)                                  {}
func (*mockModel) SetLabelSelector(model.Matcher)                      {}
func (*mockModel) GetLabelSelector() model.Matcher                     { return nil }
func (*mockModel) Empty() bool                                         { return false }
func (*mockModel) RowCount() int                                       { return 1 }
func (*mockModel) HasMetrics() bool                                    { return true }
func (*mockModel) Peek() *model1.TableData                             { return makeTableData() }
func (*mockModel) Refresh(context.Context) error                       { return nil }
func (*mockModel) ClusterWide() bool                                   { return false }
func (*mockModel) GetNamespace() string                                { return "blee" }
func (*mockModel) SetNamespace(string)                                 {}
func (*mockModel) ToggleToast()                                        {}
func (*mockModel) AddListener(model.TableListener)                     {}
func (*mockModel) RemoveListener(model.TableListener)                  {}
func (*mockModel) Watch(context.Context) error                         { return nil }
func (*mockModel) Get(context.Context, string) (any, error)            { return nil, nil }
func (*mockModel) InNamespace(string) bool                             { return true }
func (*mockModel) SetRefreshRate(time.Duration)                        {}

func (*mockModel) Delete(context.Context, string, any, dao.Grace) error {
	return nil
}

func (*mockModel) Describe(context.Context, string) (string, error) {
	return "", nil
}

func (*mockModel) ToYAML(context.Context, string) (string, error) {
	return "", nil
}

func makeTableData() *model1.TableData {
	return model1.NewTableDataWithRows(
		"test",
		model1.Header{
			model1.HeaderColumn{Name: "A"},
			model1.HeaderColumn{Name: "B"},
			model1.HeaderColumn{Name: "C"},
		},
		model1.NewRowEventsWithEvts(
			model1.RowEvent{
				Row: model1.Row{
					ID:     "r1",
					Fields: model1.Fields{"blee", "duh", "fred"},
				},
			},
			model1.RowEvent{
				Row: model1.Row{
					ID:     "r2",
					Fields: model1.Fields{"blee", "duh", "zorg"},
				},
			},
		),
	)
}

func makeContext() context.Context {
	ctx := context.WithValue(context.Background(), internal.KeyStyles, config.NewStyles())
	ctx = context.WithValue(ctx, internal.KeyViewConfig, config.NewCustomView())

	return ctx
}

func TestROIndicator_FollowsTheNoIconsToggle(t *testing.T) {
	uu := map[string]struct {
		ro, noIC bool
		e        string
	}{
		"read-only-nerd":   {ro: true, e: "\uea75"},
		"read-only-ascii":  {ro: true, noIC: true, e: "[R]"},
		"read-write-nerd":  {e: "\ueb74"},
		"read-write-ascii": {noIC: true, e: "[RW]"},
	}

	for name, u := range uu {
		t.Run(name, func(t *testing.T) {
			// when
			got := ui.ROIndicator(u.ro, u.noIC)

			// then
			assert.Equal(t, u.e, got)
		})
	}
}

func TestTable_FieldColorerPaintsOnlyTheColumnItNames(t *testing.T) {
	// given a table whose field colorer paints column 0
	tv := ui.NewTable("git/commits")
	tv.SetFieldColorer(func(_ model1.Row, col int) tcell.Color {
		if col == 0 {
			return tcell.ColorRed
		}

		return tcell.ColorDefault
	})

	// when
	field := tv.FieldColor(model1.Row{Fields: model1.Fields{"*", "ae3f1c9"}}, 0)
	other := tv.FieldColor(model1.Row{Fields: model1.Fields{"*", "ae3f1c9"}}, 1)

	// then
	assert.Equal(t, tcell.ColorRed, field)
	assert.Equal(t, tcell.ColorDefault, other)
}

func TestTable_NoFieldColorerLeavesEveryColumnOnTheRowColor(t *testing.T) {
	// given a table without a field colorer

	// when
	tv := ui.NewTable("git/commits")
	color := tv.FieldColor(model1.Row{Fields: model1.Fields{"*"}}, 0)

	// then
	assert.Equal(t, tcell.ColorDefault, color)
}
