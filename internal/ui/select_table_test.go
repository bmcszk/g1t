// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"maps"
	"slices"
	"testing"

	"github.com/derailed/tview"
	"github.com/stretchr/testify/assert"
)

func TestClearMark(t *testing.T) {
	uu := map[string]struct {
		marks []string
	}{
		"empty": {},

		"single": {
			marks: []string{"id1"},
		},

		"multiple": {
			marks: []string{"id1", "id2", "id3"},
		},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			s := SelectTable{
				Table: tview.NewTable(),
				marks: make(map[string]struct{}),
			}
			for _, id := range u.marks {
				s.marks[id] = struct{}{}
			}
			s.ClearMarks()
			assert.Empty(t, s.marks)
		})
	}
}

func TestDeleteMark(t *testing.T) {
	uu := map[string]struct {
		marks   []string
		deletes []string
		e       []string
	}{
		"empty": {
			deletes: []string{"foo"},
		},

		"delete-none": {
			marks:   []string{"id1", "id2", "id3"},
			deletes: []string{"id5", "id6", "id4"},
			e:       []string{"id1", "id2", "id3"},
		},

		"delete-multiple": {
			marks:   []string{"id1", "id2", "id3"},
			deletes: []string{"id1", "id2"},
			e:       []string{"id3"},
		},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			s := SelectTable{
				Table: tview.NewTable(),
				marks: make(map[string]struct{}),
			}
			for _, id := range u.marks {
				s.marks[id] = struct{}{}
			}
			for _, id := range u.deletes {
				delete(s.marks, id)
			}
			assert.Equal(t, u.e, slices.Sorted(maps.Keys(s.marks)))
		})
	}
}
