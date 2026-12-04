// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package resource

// GVR addresses a resource, for example "git/commits" or "git/branches".
type GVR string

// Object is a row payload; a renderer type-switches on the concrete type it expects.
type Object = any
