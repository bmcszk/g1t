// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/resource"
)

const watcherSettle = 3 * time.Second

type countRefresher struct {
	count atomic.Int32
}

func (r *countRefresher) Refresh(context.Context) error {
	r.count.Add(1)

	return nil
}

func (r *countRefresher) refreshes() int {
	return int(r.count.Load())
}

func TestWatcher_RefWriteRefreshesOnce(t *testing.T) {
	// given
	repo := initRepo(t)
	require.NoError(t, repo.commitFile("readme.md", "# g1t\n", "add readme"))
	refresher := new(countRefresher)
	w := dao.NewWatcher(repo.dir, refresher, model.NewTable(resource.GVR("git/branches")))
	require.NoError(t, w.Start())
	t.Cleanup(w.Terminate)

	// when
	require.NoError(t, repo.run("update-ref", "refs/heads/feature/x", "HEAD"))

	// then
	require.True(t, w.HasSynced())
	awaitRefreshes(t, refresher, 1)
	assert.Equal(t, 1, refresher.refreshes())
}

func TestWatcher_RefWriteInFreshRefDirectoryRefreshes(t *testing.T) {
	// given
	repo := initRepo(t)
	require.NoError(t, repo.commitFile("readme.md", "# g1t\n", "add readme"))
	refresher := new(countRefresher)
	w := dao.NewWatcher(repo.dir, refresher)
	require.NoError(t, w.Start())
	t.Cleanup(w.Terminate)
	require.NoError(t, repo.run("update-ref", "refs/heads/topic/x", "HEAD"))
	awaitRefreshes(t, refresher, 1)

	// when
	require.NoError(t, repo.run("update-ref", "refs/heads/topic/y", "HEAD"))

	// then
	awaitRefreshes(t, refresher, 2)
}

func TestWatcher_UnrelatedGitWriteRefreshesNothing(t *testing.T) {
	// given
	repo := initRepo(t)
	refresher := new(countRefresher)
	w := dao.NewWatcher(repo.dir, refresher)
	require.NoError(t, w.Start())
	t.Cleanup(w.Terminate)

	// when
	require.NoError(t, os.WriteFile(filepath.Join(repo.dir, ".git", "description"), []byte("g1t\n"), 0o600))

	// then
	time.Sleep(watcherSettle)
	assert.Equal(t, 0, refresher.refreshes())
}

func TestWatcher_StartTerminateIsIdempotentAndOrphanFree(t *testing.T) {
	// given
	repo := initRepo(t)
	baseline := runtime.NumGoroutine()

	// when
	for range 5 {
		w := dao.NewWatcher(repo.dir, new(countRefresher))
		require.NoError(t, w.Start())
		require.NoError(t, w.Start())
		w.Terminate()
		w.Terminate()
	}

	// then
	settle := time.Now().Add(time.Second)
	for runtime.NumGoroutine() > baseline && time.Now().Before(settle) {
		time.Sleep(10 * time.Millisecond)
	}
	assert.LessOrEqual(t, runtime.NumGoroutine(), baseline)
}

func awaitRefreshes(t *testing.T, r *countRefresher, want int) {
	t.Helper()

	require.Eventually(t, func() bool {
		return r.refreshes() >= want
	}, watcherSettle, 10*time.Millisecond)
}
