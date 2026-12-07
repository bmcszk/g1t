// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package data

import (
	"os"
	"sync"
)

// Context tracks the per-context configuration.
type Context struct {
	ClusterName  string       `yaml:"cluster,omitempty"`
	ReadOnly     *bool        `yaml:"readOnly,omitempty"`
	Skin         string       `yaml:"skin,omitempty"`
	Logo         string       `yaml:"logo,omitempty"`
	Namespace    *Namespace   `yaml:"namespace"`
	View         *View        `yaml:"view"`
	FeatureGates FeatureGates `yaml:"featureGates"`
	Proxy        *Proxy       `yaml:"proxy"`
	mx           sync.RWMutex
}

// NewContext creates a new cluster configuration.
func NewContext() *Context {
	return &Context{
		Namespace:    NewNamespace(),
		View:         NewView(),
		FeatureGates: NewFeatureGates(),
	}
}

func (c *Context) merge(old *Context) {
	if old == nil || old.Namespace == nil {
		return
	}
	if c.Namespace == nil {
		c.Namespace = NewNamespace()
	}
	c.Namespace.merge(old.Namespace)
}

func (c *Context) GetClusterName() string {
	c.mx.RLock()
	defer c.mx.RUnlock()

	return c.ClusterName
}

// Validate ensures a context config is tip top.
func (c *Context) Validate() {
	c.mx.Lock()
	defer c.mx.Unlock()

	if b := os.Getenv(envFGNodeShell); b != "" {
		c.FeatureGates.NodeShell = defaultFGNodeShell()
	}

	if c.Namespace == nil {
		c.Namespace = NewNamespace()
	}

	if c.View == nil {
		c.View = NewView()
	}
	c.View.Validate()
}
