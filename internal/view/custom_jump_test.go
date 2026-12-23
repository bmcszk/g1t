// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal"
	"github.com/bmcszk/g1t/internal/config"
)

// TestChainContext verifies context chaining preserves existing values and adds field selector.
// Regression test for issue #4139: custom jump was overwriting context instead of chaining it.
func TestChainContext(t *testing.T) {
	tests := []struct {
		name          string
		existingCtxFn ContextFunc
		fieldSelector string
		checkContext  func(t *testing.T, ctx context.Context)
	}{
		{
			name: "existing_and_field",
			existingCtxFn: func(ctx context.Context) context.Context {
				return context.WithValue(ctx, internal.KeyPodCounting, true)
			},
			fieldSelector: "metadata.name=test",
			checkContext: func(t *testing.T, ctx context.Context) {
				assert.Equal(t, true, ctx.Value(internal.KeyPodCounting))
				assert.Equal(t, "metadata.name=test", ctx.Value(internal.KeyFields))
			},
		},
		{
			name: "existing_only",
			existingCtxFn: func(ctx context.Context) context.Context {
				return context.WithValue(ctx, internal.KeyPodCounting, false)
			},
			fieldSelector: "",
			checkContext: func(t *testing.T, ctx context.Context) {
				assert.Equal(t, false, ctx.Value(internal.KeyPodCounting))
				assert.Nil(t, ctx.Value(internal.KeyFields))
			},
		},
		{
			name:          "field_only",
			existingCtxFn: nil,
			fieldSelector: "metadata.namespace=default",
			checkContext: func(t *testing.T, ctx context.Context) {
				assert.Equal(t, "metadata.namespace=default", ctx.Value(internal.KeyFields))
			},
		},
		{
			name: "field_overriding_old",
			existingCtxFn: func(ctx context.Context) context.Context {
				return context.WithValue(ctx, internal.KeyFields, "old-selector")
			},
			fieldSelector: "new-selector",
			checkContext: func(t *testing.T, ctx context.Context) {
				assert.Equal(t, "new-selector", ctx.Value(internal.KeyFields))
			},
		},
		{
			name:          "none",
			existingCtxFn: nil,
			fieldSelector: "",
			checkContext: func(t *testing.T, ctx context.Context) {
				assert.Nil(t, ctx.Value(internal.KeyPodCounting))
				assert.Nil(t, ctx.Value(internal.KeyFields))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Call the chained function directly
			chainedFn := chainContext(tt.existingCtxFn, tt.fieldSelector)
			resultCtx := chainedFn(context.Background())
			tt.checkContext(t, resultCtx)
		})
	}
}

func TestJumpRowNamesACommitRow(t *testing.T) {
	// given a commits view on a commit row
	dir := buildCommitRepo(t, 3)
	t.Chdir(dir)
	v := launchCommits(t)

	// when
	row := jumpRow(v.GetTable())

	// then
	assert.Equal(t, commitSHA(t, dir, "HEAD"), row["id"])
	assert.True(t, strings.HasSuffix(row["date"].(string), " ago"), row["date"])
	assert.Equal(t, "G1t Test", row["author"])
	assert.Empty(t, row["path"])
	assert.Empty(t, row["branch"])
}

func TestJumpRowNamesAStatusRow(t *testing.T) {
	// given a status view on one changed path
	dir := buildStatusRepo(t)
	writeFile(t, dir, "a.txt", "two\n")
	t.Chdir(dir)
	v := launchStatus(t)

	// when
	row := jumpRow(v.GetTable())

	// then
	assert.Equal(t, "a.txt", row["path"])
}

func TestJumpRuleTemplatesACommitRowToTheSHATarget(t *testing.T) {
	// given the shipped commits jump rule and a commit row
	jumps := config.NewCustomJumps()
	require.NoError(t, jumps.Load("../../jumps/commits.yaml"))
	rule, ok := jumps.GetRule(string(commitCmd))
	require.True(t, ok)
	sha := "4f2a1c9beef4c1d5a1f0e6b3c9d8a7e6f5b4c3d2"

	// when
	got, err := applyTemplate(rule.FieldSelector, gitJumpRow(sha))

	// then
	require.NoError(t, err)
	assert.Equal(t, sha, got)
}

func TestJumpRuleTemplatesTheDocumentedRowKeys(t *testing.T) {
	// given the row shape the sample jumps.yaml documents
	row := gitJumpRow("4f2a1c9beef")

	// when
	got, err := applyTemplate("{{.branch}}:{{.path}} {{.author}} {{.date}}", row)

	// then
	require.NoError(t, err)
	assert.Equal(t, "main:internal/view/commits.go G1t Test 2026-01-02T00:00:00Z", got)
}

func gitJumpRow(sha string) map[string]any {
	return map[string]any{
		"id":     sha,
		"path":   "internal/view/commits.go",
		"branch": "main",
		"author": "G1t Test",
		"date":   "2026-01-02T00:00:00Z",
	}
}
