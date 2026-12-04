// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

type Grace int64

const (
	// DefaultGrace uses delete default termination policy.
	DefaultGrace Grace = -1

	// ForceGrace sets delete grace-period to 0.
	ForceGrace Grace = 0

	// NowGrace set delete grace-period to 1,
	NowGrace Grace = 1
)

// Generic represents a generic resource.
// TODO(t1_3): seam — the dynamic client plumbing is gone; rows arrive with the neutral repo handle.
type Generic struct {
	NonResource
}
