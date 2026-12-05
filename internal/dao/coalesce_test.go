// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/dao"
)

const coalesceWindow = 20 * time.Millisecond

func TestCoalescer_BurstWithinWindowTicksOnce(t *testing.T) {
	// given
	c := dao.NewCoalescer(coalesceWindow)
	t.Cleanup(c.Close)

	// when
	for i := range 100 {
		c.Notify(dao.ChangeRefs, fmt.Sprintf("refs/heads/burst-%d", i))
	}

	// then
	requireTick(t, c)
	requireNoTicks(t, c, 4*coalesceWindow)
}

func TestCoalescer_QuietWindowTicksNothing(t *testing.T) {
	// given
	c := dao.NewCoalescer(coalesceWindow)
	t.Cleanup(c.Close)

	// when
	time.Sleep(2 * coalesceWindow)

	// then
	requireNoTicks(t, c, coalesceWindow)
}

func TestCoalescer_KeepsLatestChange(t *testing.T) {
	// given
	c := dao.NewCoalescer(coalesceWindow)
	t.Cleanup(c.Close)
	c.Notify(dao.ChangeRefs, "HEAD")
	c.Notify(dao.ChangeIndex, "index")

	// when
	requireTick(t, c)

	// then
	kind, path := c.Change()
	assert.Equal(t, dao.ChangeIndex, kind)
	assert.Equal(t, "index", path)
}

func TestCoalescer_RearmsWhenTickGoesUnread(t *testing.T) {
	// given
	c := dao.NewCoalescer(coalesceWindow)
	t.Cleanup(c.Close)
	c.Notify(dao.ChangeRefs, "HEAD")
	time.Sleep(4 * coalesceWindow)

	// when
	c.Notify(dao.ChangeIndex, "index")

	// then
	requireTick(t, c)
	requireTick(t, c)
}

func requireTick(t *testing.T, c *dao.Coalescer) {
	t.Helper()

	select {
	case <-c.Ticks():
	case <-time.After(time.Second):
		t.Fatal("no refresh tick")
	}
}

func requireNoTicks(t *testing.T, c *dao.Coalescer, within time.Duration) {
	t.Helper()

	select {
	case <-c.Ticks():
		t.Fatal("unexpected refresh tick")
	case <-time.After(within):
	}
}
