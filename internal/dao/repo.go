// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"errors"
)

// Repo is the backing store handle the views read rows from.
type Repo interface {
	// Get returns the rendered fields of a resource row.
	Get(ctx context.Context, path string) (map[string]any, error)
}

// NullRepo is a Repo with no data behind it.
type NullRepo struct{}

// Get returns an error: nothing backs this store yet.
func (NullRepo) Get(context.Context, string) (map[string]any, error) {
	return nil, errors.New("no resource store available")
}
