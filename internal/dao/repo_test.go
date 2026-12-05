// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
)

type stubRepo struct {
	rows map[string]map[string]any
}

func (s stubRepo) Get(_ context.Context, path string) (map[string]any, error) {
	row, ok := s.rows[path]
	if !ok {
		return nil, fmt.Errorf("no row for %q", path)
	}

	return row, nil
}

func TestRepo_GetOnly(t *testing.T) {
	// given
	var repo dao.Repo = stubRepo{rows: map[string]map[string]any{
		"git/commits@9f2c": {"SUBJECT": "bootstrap the seam"},
	}}

	// when
	row, err := repo.Get(context.Background(), "git/commits@9f2c")

	// then
	require.NoError(t, err)
	assert.Equal(t, "bootstrap the seam", row["SUBJECT"])
}

func TestNullRepo_Get(t *testing.T) {
	// given
	var repo dao.Repo = dao.NullRepo{}

	// when
	_, err := repo.Get(context.Background(), "git/commits@9f2c")

	// then
	assert.EqualError(t, err, "no resource store available")
}
