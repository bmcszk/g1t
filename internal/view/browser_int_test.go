// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/config"
)

func TestBrowserSuggestFilter(t *testing.T) {
	b := NewBrowser("v1/pods").(*Browser)
	b.app = NewApp(config.NewConfig())
	b.app.filterHistory.Push("-l app=MyApp")
	b.app.filterHistory.Push("nginx")

	uu := map[string]struct {
		s string
		e sort.StringSlice
	}{
		"empty": {
			e: sort.StringSlice{"-l app=MyApp", "nginx"},
		},
		"label": {
			s: "-l app=My",
			e: sort.StringSlice{"App"},
		},
		"label-other-case": {
			s: "-l app=my",
		},
		"filter": {
			s: "ng",
			e: sort.StringSlice{"inx"},
		},
		"same": {
			s: "nginx",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u.e, b.suggestFilter()(u.s))
		})
	}
}
