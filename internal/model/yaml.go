// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model

// ManagedFieldsOpts toggles managed fields in a rendered document.
const ManagedFieldsOpts = "managedFields"

// NewYAML returns a text model standing in for a rendered document.
// TODO(t1_3): seam — the k8s yaml/describe renderers are gone; the repo handle will feed this.
func NewYAML(_, _ string) *Text {
	return NewText()
}
