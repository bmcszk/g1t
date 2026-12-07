// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git

import (
	"context"
	"sync"
)

// VersionCache holds one probed release per worktree path, so a refresh cycle probes `git --version` once.
// A failed probe is not cached: the next caller retries, so a transient failure cannot stick for the process.
type VersionCache struct {
	mx      sync.Mutex
	flights map[string]*versionFlight
}

type versionFlight struct {
	mx      sync.Mutex
	version Version
	ok      bool
}

// Version returns the cached release of the worktree, probing it on first use.
func (c *VersionCache) Version(ctx context.Context, r Repo) (Version, error) {
	flight := c.flight(r.Path)

	flight.mx.Lock()
	defer flight.mx.Unlock()
	if flight.ok {
		return flight.version, nil
	}

	version, err := r.Version(ctx)
	if err != nil {
		return Version{}, err
	}
	flight.version, flight.ok = version, true

	return version, nil
}

func (c *VersionCache) flight(path string) *versionFlight {
	c.mx.Lock()
	defer c.mx.Unlock()
	if c.flights == nil {
		c.flights = make(map[string]*versionFlight)
	}
	flight, ok := c.flights[path]
	if !ok {
		flight = new(versionFlight)
		c.flights[path] = flight
	}

	return flight
}
