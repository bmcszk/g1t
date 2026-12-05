// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model

// Matcher reports whether a row passes the active filter; the store owns the matching.
type Matcher interface {
	// Matches reports whether the row with the given id passes the filter.
	Matches(id string) bool
}

// LabelQuery is a label filter expression, for example "app=web,tier!=db".
type LabelQuery string

// Matches reports whether id passes. Row labels live in the store, so a set label
// query selects no row without one; an empty query filters nothing.
func (q LabelQuery) Matches(string) bool {
	return q == ""
}
