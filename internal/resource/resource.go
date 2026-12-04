// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package resource

import "strings"

// GVR addresses a resource, for example "git/commits" or "git/branches".
type GVR string

// IsGit reports whether the address names a repository resource rather than a directory listing or the alias table.
func (g GVR) IsGit() bool {
	return strings.HasPrefix(string(g), "git/")
}

// Object is a row payload; a renderer type-switches on the concrete type it expects.
type Object = any
