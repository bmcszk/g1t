// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"fmt"
	"sync"
)

// NonResource represents a non k8s resource.
type NonResource struct {
	Factory

	// TODO(t1_3): seam — was *client.GVR.
	gvr        string
	mx         sync.RWMutex
	includeObj bool
}

// Init initializes the resource.
func (n *NonResource) Init(f Factory, gvr string) {
	n.mx.Lock()
	n.Factory, n.gvr = f, gvr
	n.mx.Unlock()
}

// SetIncludeObject sets if resource object should be included in the api server response.
func (n *NonResource) SetIncludeObject(f bool) {
	n.includeObj = f
}

func (n *NonResource) gvrStr() string {
	n.mx.RLock()
	defer n.mx.RUnlock()

	return n.gvr
}

func (n *NonResource) getFactory() Factory {
	n.mx.RLock()
	defer n.mx.RUnlock()

	return n.Factory
}

// GVR returns a gvr.
func (n *NonResource) GVR() string {
	n.mx.RLock()
	defer n.mx.RUnlock()

	return n.gvrStr()
}

// Get returns the given resource.
func (*NonResource) Get(context.Context, string) (any, error) {
	return nil, fmt.Errorf("nyi")
}
