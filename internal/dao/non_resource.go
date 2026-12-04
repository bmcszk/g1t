// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"fmt"
	"sync"

	"github.com/bmcszk/g1t/internal/resource"
)

// NonResource represents a non k8s resource.
type NonResource struct {
	Factory

	gvr        resource.GVR
	mx         sync.RWMutex
	includeObj bool
}

// Init initializes the resource.
func (n *NonResource) Init(f Factory, gvr resource.GVR) {
	n.mx.Lock()
	n.Factory, n.gvr = f, gvr
	n.mx.Unlock()
}

// SetIncludeObject sets if resource object should be included in the api server response.
func (n *NonResource) SetIncludeObject(f bool) {
	n.includeObj = f
}

func (n *NonResource) gvrStr() resource.GVR {
	n.mx.RLock()
	defer n.mx.RUnlock()

	return n.gvr
}

func (n *NonResource) getFactory() Factory {
	n.mx.RLock()
	defer n.mx.RUnlock()

	return n.Factory
}

// GVR returns the resource identity.
func (n *NonResource) GVR() resource.GVR {
	n.mx.RLock()
	defer n.mx.RUnlock()

	return n.gvrStr()
}

// Get returns the given resource.
func (*NonResource) Get(context.Context, string) (any, error) {
	return nil, fmt.Errorf("nyi")
}
