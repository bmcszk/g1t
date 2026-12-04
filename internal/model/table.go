// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/config/data"
	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/resource"
)

// TableListener represents a table model listener.
type TableListener interface {
	// TableNoData notifies listener no data was found.
	TableNoData(*model1.TableData)

	// TableDataChanged notifies the model data changed.
	TableDataChanged(*model1.TableData)

	// TableLoadFailed notifies the load failed.
	TableLoadFailed(error)
}

// Table represents a table model.
type Table struct {
	gvr         resource.GVR
	data        *model1.TableData
	listeners   []TableListener
	refreshRate time.Duration
	instance    string
	// TODO(t1_3): seam — was labels.Selector.
	labelSelector any
	mx            sync.RWMutex
	vs            *config.ViewSetting
}

// NewTable returns a new table model.
func NewTable(gvr resource.GVR) *Table {
	return &Table{
		gvr:         gvr,
		data:        model1.NewTableData(gvr),
		refreshRate: 2 * time.Second,
	}
}

// SetViewSetting injects custom column settings.
func (t *Table) SetViewSetting(_ context.Context, vs *config.ViewSetting) {
	t.mx.Lock()
	defer t.mx.Unlock()

	t.vs = vs
}

// SetLabelSelector sets the labels selector.
func (t *Table) SetLabelSelector(sel any) {
	t.mx.Lock()
	defer t.mx.Unlock()

	t.labelSelector = sel
}

// GetLabelSelector returns the labels selector.
func (t *Table) GetLabelSelector() any {
	t.mx.Lock()
	defer t.mx.Unlock()

	return t.labelSelector
}

// SetInstance sets a single entry table.
func (t *Table) SetInstance(path string) {
	t.instance = path
}

// AddListener adds a new model listener.
func (t *Table) AddListener(l TableListener) {
	t.mx.Lock()
	defer t.mx.Unlock()

	t.listeners = append(t.listeners, l)
}

// RemoveListener delete a listener from the list.
func (t *Table) RemoveListener(l TableListener) {
	victim := -1
	for i, lis := range t.listeners {
		if lis == l {
			victim = i
			break
		}
	}

	if victim >= 0 {
		t.mx.Lock()
		t.listeners = append(t.listeners[:victim], t.listeners[victim+1:]...)
		t.mx.Unlock()
	}
}

// Watch initiates model updates.
// TODO(t1_3): seam — the informer watch loop is gone; the repo matcher drives updates.
func (*Table) Watch(context.Context) error {
	return nil
}

// Refresh updates the table content.
// TODO(t1_3): seam — see Watch.
func (*Table) Refresh(context.Context) error {
	return nil
}

// GetNamespace returns the model namespace.
func (t *Table) GetNamespace() string {
	return t.data.GetNamespace()
}

// SetNamespace sets up model namespace.
func (t *Table) SetNamespace(ns string) {
	t.data.Reset(ns)
}

// InNamespace checks if current namespace matches desired namespace.
func (t *Table) InNamespace(ns string) bool {
	return t.data.GetNamespace() == ns && !t.data.Empty()
}

// SetRefreshRate sets model refresh duration.
func (t *Table) SetRefreshRate(d time.Duration) {
	t.refreshRate = d
}

// ClusterWide checks if resource is scope for all namespaces.
func (t *Table) ClusterWide() bool {
	ns := t.data.GetNamespace()

	return ns == data.NamespaceAll || ns == data.BlankNamespace || ns == data.ClusterScope
}

// Empty returns true if no model data.
func (t *Table) Empty() bool {
	return t.data.Empty()
}

// RowCount returns the row count.
func (t *Table) RowCount() int {
	return t.data.RowCount()
}

// Peek returns model data.
func (t *Table) Peek() *model1.TableData {
	t.mx.RLock()
	defer t.mx.RUnlock()

	return t.data.Clone()
}

// Get returns a resource instance if found, else an error.
// TODO(t1_3): seam — the row source arrives with the neutral repo handle.
func (*Table) Get(context.Context, string) (any, error) {
	return nil, errors.New("nyi")
}

// Delete deletes a resource.
// TODO(t1_3): seam — deletion needs the neutral repo handle.
func (*Table) Delete(context.Context, string, any, dao.Grace) error {
	return errors.New("nyi")
}

// Update replaces the model data.
func (t *Table) Update(d *model1.TableData) {
	t.mx.Lock()
	defer t.mx.Unlock()

	t.data = d
}
