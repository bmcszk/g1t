// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package data

import (
	"net/http"
	"net/url"
	"os"

	"github.com/bmcszk/g1t/internal/config/json"
)

// JSONValidator validate yaml configurations.
var JSONValidator = json.NewValidator()

const (
	// DefaultDirMod default unix perms for k9s directory.
	DefaultDirMod os.FileMode = 0o744

	// DefaultFileMod default unix perms for k9s files.
	DefaultFileMod os.FileMode = 0o600

	// MainConfigFile track main configuration file.
	MainConfigFile = "config.yaml"
)

// KubeSettings exposes kubeconfig context information.
type KubeSettings interface {
	// CurrentContextName returns the name of the current context.
	CurrentContextName() (string, error)

	// CurrentClusterName returns the name of the current cluster.
	CurrentClusterName() (string, error)

	// CurrentNamespaceName returns the name of the current namespace.
	CurrentNamespaceName() (string, error)

	// ContextNames returns all available context names.
	ContextNames() (map[string]struct{}, error)

	// SetProxy sets the proxy for the active context, if present
	SetProxy(proxy func(*http.Request) (*url.URL, error))
}
