package dao

import (
	"log/slog"

	"github.com/bmcszk/g1t/internal/slogs"
)

// accessors maps a resource id to its accessor.
// TODO(t1_3): seam — the k8s resource DAOs are gone; the registry starts empty.
var accessors = Accessors{}

// Accessors represents a collection of dao accessors.
type Accessors map[string]Accessor

// AccessorFor returns a client accessor for a resource if registered.
// Otherwise it returns a generic accessor.
// Customize here for non resource types or types with metrics or logs.
func AccessorFor(f Factory, gvr string) (Accessor, error) {
	r, ok := accessors[gvr]
	if !ok {
		r = new(Resource)
		slog.Debug("No DAO registry entry. Using generics!", slogs.GVR, gvr)
	}
	r.Init(f, gvr)

	return r, nil
}
