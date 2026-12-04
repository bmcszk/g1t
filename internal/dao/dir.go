// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/bmcszk/g1t/internal"
	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/resource"
)

const dirGVR = resource.GVR("dir")

// Dir tracks directory entries.
type Dir struct {
	NonResource
}

// NewDir returns a new set of directory entries.
func NewDir(f Factory) *Dir {
	var a Dir
	a.Init(f, dirGVR)

	return &a
}

// List returns a collection of directory entries.
func (*Dir) List(ctx context.Context, _ string) ([]any, error) {
	dir, ok := ctx.Value(internal.KeyPath).(string)
	if !ok {
		return nil, errors.New("no dir in context")
	}

	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	oo := make([]any, 0, len(files))
	for _, f := range files {
		if strings.HasPrefix(f.Name(), ".") {
			continue
		}
		oo = append(oo, render.DirRes{
			Path:  filepath.Join(dir, f.Name()),
			Entry: f,
		})
	}

	return oo, err
}

// Get fetch a resource.
func (*Dir) Get(_ context.Context, _ string) (any, error) {
	return nil, errors.New("nyi")
}
