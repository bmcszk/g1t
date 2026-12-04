// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"errors"
	"path"
	"strings"
)

var _ Accessor = (*Resource)(nil)

// Resource represents an informer based resource.
type Resource struct {
	Generic
}

// List returns a collection of resources.
func (r *Resource) List(ctx context.Context, ns string) ([]any, error) {
	return r.getFactory().List(r.GVR(), ns, false, nil)
}

// Get returns a resource instance if found, else an error.
func (r *Resource) Get(_ context.Context, path string) (any, error) {
	return r.getFactory().Get(r.GVR(), path, true, nil)
}

// Repo represents the backing resource store.
// TODO(t1_3): seam — the neutral repo handle lands in t1_3; views talk to the store through this.
type Repo interface {
	// Get returns the rendered fields of a resource row.
	Get(ctx context.Context, path string) (map[string]any, error)

	// List returns the row ids in the given namespace.
	List(ctx context.Context, ns string) ([]string, error)
}

// NullRepo is a Repo with no data behind it.
type NullRepo struct{}

// Get returns an error: nothing backs this store yet.
func (NullRepo) Get(context.Context, string) (map[string]any, error) {
	return nil, errors.New("no resource store available")
}

// List returns an error: nothing backs this store yet.
func (NullRepo) List(context.Context, string) ([]string, error) {
	return nil, errors.New("no resource store available")
}

// ContinuousRanges turns a sorted index list into continuous index ranges.
func ContinuousRanges(indexes []int) [][]int {
	var ranges [][]int
	for i, p := 1, 0; i <= len(indexes); i++ {
		if i == len(indexes) || indexes[i]-indexes[p] != i-p {
			ranges = append(ranges, []int{indexes[p], indexes[i-1] + 1})
			p = i
		}
	}

	return ranges
}

// Namespaced splits a resource path into namespace and name.
func Namespaced(p string) (ns, name string) {
	ns, name = path.Split(p)

	return strings.Trim(ns, "/"), name
}
