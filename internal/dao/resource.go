// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"path"
	"strings"
)

// Resource represents an informer based resource.
type Resource struct {
	Generic
}

// List returns a collection of resources.
func (r *Resource) List(_ context.Context, ns string) ([]any, error) {
	return r.getFactory().List(r.GVR(), ns, false, nil)
}

// Get returns a resource instance if found, else an error.
func (r *Resource) Get(_ context.Context, p string) (any, error) {
	return r.getFactory().Get(r.GVR(), p, true, nil)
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
