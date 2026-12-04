// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"time"
)

// Factory represents a resource factory.
type Factory interface {
	// Client retrieves the repo handle.
	// TODO(t1_3): seam — was client.Connection.
	Client() any

	// Get fetch a given resource.
	Get(gvr string, path string, wait bool, sel any) (any, error)

	// List fetch a collection of resources.
	List(gvr string, ns string, wait bool, sel any) ([]any, error)

	// WaitForCacheSync synchronize the cache.
	WaitForCacheSync()
}

// Getter represents a resource getter.
type Getter interface {
	// Get return a given resource.
	Get(ctx context.Context, path string) (any, error)
}

// Lister represents a resource lister.
type Lister interface {
	// List returns a resource collection.
	List(ctx context.Context, ns string) ([]any, error)
}

// Accessor represents an accessible resource.
type Accessor interface {
	Lister
	Getter

	// Init the resource with a factory object.
	// TODO(t1_3): seam — the second argument was *client.GVR.
	Init(Factory, string)

	// GVR returns a gvr a string.
	GVR() string

	// SetIncludeObject toggles object inclusion.
	SetIncludeObject(bool)
}

// DrainOptions tracks drain attributes.
type DrainOptions struct {
	GracePeriodSeconds  int
	Timeout             time.Duration
	IgnoreAllDaemonSets bool
	DeleteEmptyDirData  bool
	Force               bool
	DisableEviction     bool
}

// Describer describes a resource.
type Describer interface {
	// Describe describes a resource.
	Describe(path string) (string, error)

	// ToYAML dumps a resource to YAML.
	ToYAML(path string, showManaged bool) (string, error)
}

// Scalable represents resources that can scale.
type Scalable interface {
	// Scale scales a resource up or down.
	Scale(ctx context.Context, path string, replicas int32) error
}

// ReplicasGetter represents a resource with replicas.
type ReplicasGetter interface {
	// Replicas returns the number of replicas for the resource located at the given path.
	Replicas(ctx context.Context, path string) (int32, error)
}

// Nuker represents a resource deleter.
type Nuker interface {
	// Delete removes a resource from the api server.
	// TODO(t1_3): seam — the propagation argument was *metav1.DeletionPropagation.
	Delete(context.Context, string, any, Grace) error
}

// Switchable represents a switchable resource.
type Switchable interface {
	// Switch changes the active context.
	Switch(ctx string) error
}

// Runnable represents a runnable resource.
type Runnable interface {
	// Run triggers a run.
	Run(path string) error
}

// Sanitizer represents a resource sanitizer.
type Sanitizer interface {
	// Sanitize nukes all resources in unhappy state.
	Sanitize(context.Context, string) (int, error)
}

// Valuer represents a resource with values.
type Valuer interface {
	// GetValues returns values for a resource.
	GetValues(path string, allValues bool) ([]byte, error)
}

// ResourceMeta represents model info about a resource.
// TODO(t1_3): seam — was metav1.APIResource; only the fields the shell still reads survive.
type ResourceMeta struct {
	// GVR is the resource identifier.
	GVR string

	// Kind is the resource kind.
	Kind string

	// Namespaced reports whether the resource is namespaced.
	Namespaced bool
}

// MetaAccess resolves resource metadata.
// TODO(t1_3): seam — the discovery-backed resolver died with its client.
var MetaAccess = metaAccessor{}

type metaAccessor struct{}

// MetaFor returns the metadata for a resource id.
func (metaAccessor) MetaFor(gvr string) ResourceMeta {
	return ResourceMeta{GVR: gvr, Kind: gvr, Namespaced: true}
}
