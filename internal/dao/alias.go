// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/bmcszk/g1t/internal"
	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/resource"
)

const aliasGVR = resource.GVR("aliases")

// Alias tracks standard and custom command aliases.
type Alias struct {
	NonResource

	*config.Aliases
}

// NewAlias returns a new set of aliases.
func NewAlias(f Factory) *Alias {
	a := Alias{
		Aliases: config.NewAliases(),
	}
	a.Init(f, aliasGVR)

	return &a
}

// AliasesFor returns a set of aliases for a given command.
func (a *Alias) AliasesFor(cmd string) []string {
	return a.Aliases.AliasesFor(cmd)
}

// List returns a collection of aliases.
func (*Alias) List(ctx context.Context, _ string) ([]any, error) {
	aa, ok := ctx.Value(internal.KeyAliases).(*Alias)
	if !ok {
		return nil, fmt.Errorf("expecting *Alias but got %T", ctx.Value(internal.KeyAliases))
	}
	m := aa.ShortNames()
	oo := make([]any, 0, len(m))
	for target, aliases := range m {
		sort.StringSlice(aliases).Sort()
		oo = append(oo, render.AliasRes{
			GVR:     resource.GVR(target),
			Aliases: aliases,
		})
	}

	return oo, nil
}

// Get fetch a resource.
func (*Alias) Get(_ context.Context, _ string) (any, error) {
	return nil, errors.New("nyi")
}
