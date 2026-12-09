// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"errors"
	"testing"

	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type custColCase struct {
	s     string
	name  string
	spec  string
	jq    bool
	attrs colAttrs
}

func TestCustCol_parse_ReturnsTheColumnDefinition(t *testing.T) {
	left, right := tview.AlignLeft, tview.AlignRight
	uu := map[string]custColCase{
		"plain":                       {s: "fred", name: "fred", attrs: colAttrs{align: left}},
		"plain-wide":                  {s: "fred|W", name: "fred", attrs: colAttrs{align: left, wide: true}},
		"plain-hide":                  {s: "fred|WH", name: "fred", attrs: colAttrs{align: left, wide: true, hide: true}},
		"plain-show":                  {s: "fred|S", name: "fred", attrs: colAttrs{align: left, show: true}},
		"age":                         {s: "AGE|TR", name: "AGE", attrs: colAttrs{align: right, time: true}},
		"plain-wide-right":            {s: "fred|WR", name: "fred", attrs: colAttrs{align: right, wide: true}},
		"complex":                     {s: "BLEE:.spec.addresses[?(@.type == 'CiliumInternalIP')].ip", name: "BLEE", spec: ".spec.addresses[?(@.type == 'CiliumInternalIP')].ip", attrs: colAttrs{align: left}},
		"complex-wide":                {s: "BLEE:.spec.addresses[?(@.type == 'CiliumInternalIP')].ip|WR", name: "BLEE", spec: ".spec.addresses[?(@.type == 'CiliumInternalIP')].ip", attrs: colAttrs{align: right, wide: true}},
		"full-complex-wide":           {s: "BLEE:.spec.addresses[?(@.type == 'CiliumInternalIP')].ip|WR", name: "BLEE", spec: ".spec.addresses[?(@.type == 'CiliumInternalIP')].ip", attrs: colAttrs{align: right, wide: true}},
		"full-number-wide":            {s: "fred:.metadata.name|NW", name: "fred", spec: ".metadata.name", attrs: colAttrs{align: right, capacity: true, wide: true}},
		"full-wide":                   {s: "fred:.metadata.name|RW", name: "fred", spec: ".metadata.name", attrs: colAttrs{align: right, wide: true}},
		"partial-time-no-wide":        {s: "fred:.metadata.name|T", name: "fred", spec: ".metadata.name", attrs: colAttrs{align: left, time: true}},
		"partial-no-type-no-wide":     {s: "fred:.metadata.name", name: "fred", spec: ".metadata.name", attrs: colAttrs{align: left}},
		"partial-no-type-wide":        {s: "fred:.metadata.name|W", name: "fred", spec: ".metadata.name", attrs: colAttrs{align: left, wide: true}},
		"toast":                       {s: "fred||.metadata.name|W", name: "fred", spec: "||.metadata.name", jq: true, attrs: colAttrs{align: left, wide: true}},
		"spec-column-typed":           {s: `fred:.metadata.name.k8s:fred\.blee|TW`, name: "fred", spec: `.metadata.name.k8s:fred\.blee`, attrs: colAttrs{align: left, time: true, wide: true}},
		"spec-ending-in-attr-letters": {s: "HOST:.metadata.labels.HOST", name: "HOST", spec: ".metadata.labels.HOST", attrs: colAttrs{align: left}},
		"jq":                          {s: "UP:.subject|ascii_upcase||", name: "UP", spec: ".subject|ascii_upcase", jq: true, attrs: colAttrs{align: left}},
		"jq-with-flags":               {s: "UP:.subject|ascii_upcase||WR", name: "UP", spec: ".subject|ascii_upcase", jq: true, attrs: colAttrs{align: right, wide: true}},
		"partial-no-spec-no-wide":     {s: "fred|T", name: "fred", attrs: colAttrs{align: left, time: true}},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			// when
			c, err := parse(u.s)

			// then
			require.NoError(t, err)
			assert.Equal(t, colDef{name: u.name, idx: -1, spec: u.spec, jq: u.jq, colAttrs: u.attrs}, c)
		})
	}
}

func TestCustCol_parse_RejectsAnInvalidDefinition(t *testing.T) {
	uu := map[string]struct {
		s   string
		err error
	}{
		"empty": {
			err: errors.New(`invalid column definition ""`),
		},
		"toast-no-name": {
			s:   ":.metadata.name.fred|TW",
			err: errors.New(`invalid column definition ":.metadata.name.fred|TW"`),
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			// when
			_, err := parse(u.s)

			// then
			assert.Equal(t, u.err, err)
		})
	}
}
