// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/render"
)

func TestTruncate(t *testing.T) {
	uu := map[string]struct {
		s, e string
	}{
		"empty": {},
		"max": {
			s: "/app.kubernetes.io/instance=prom,app.kubernetes.io/name=prometheus,app.kubernetes.io/component=server",
			e: "/app.kubernetes.io/instance=prom,app.kubernetes.i…",
		},
		"less": {
			s: "app=fred,env=blee",
			e: "app=fred,env=blee",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u.e, render.Truncate(u.s, 50))
		})
	}
}

func TestExtractLabelSelector(t *testing.T) {
	uu := map[string]struct {
		sel string
		e   model.LabelQuery
	}{
		"cool": {
			sel: "-l app=fred,env=blee",
			e:   "app=fred,env=blee",
		},

		"no-space": {
			sel: "-lapp=fred,env=blee",
			e:   "app=fred,env=blee",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			// when
			sel, err := ExtractLabelSelector(u.sel)

			// then
			require.NoError(t, err)
			assert.Equal(t, u.e, sel)
		})
	}
}
