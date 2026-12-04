// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package data

import (
	"fmt"
	"io"
	"sync"

	"gopkg.in/yaml.v3"
)

// Config tracks a context configuration.
type Config struct {
	Context *Context `yaml:"k9s"`
	mx      sync.RWMutex
}

// Logo returns a snapshot of the context's header art.
func (c *Config) Logo() string {
	c.mx.RLock()
	defer c.mx.RUnlock()
	if c.Context == nil {
		return ""
	}
	c.Context.mx.RLock()
	defer c.Context.mx.RUnlock()
	return c.Context.Logo
}

// Merge merges configs and updates receiver.
func (c *Config) Merge(c1 *Config) {
	if c1 == nil {
		return
	}
	if c.Context != nil && c1.Context != nil {
		c.Context.merge(c1.Context)
	}
}

// Validate ensures config is in norms.
func (c *Config) Validate() {
	c.mx.Lock()
	defer c.mx.Unlock()

	if c.Context == nil {
		c.Context = NewContext()
	}
	c.Context.Validate()
}

// Dump used for debugging.
func (c *Config) Dump(w io.Writer) {
	bb, _ := yaml.Marshal(&c)

	_, _ = fmt.Fprintf(w, "%s\n", string(bb))
}
