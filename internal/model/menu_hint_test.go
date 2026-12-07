// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model_test

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/model"
)

func TestMenuHintsSort(t *testing.T) {
	uu := map[string]struct {
		hh model.MenuHints
		e  []int
	}{
		"mixed": {
			hh: model.MenuHints{
				model.MenuHint{Mnemonic: "2", Description: "Bubba"},
				model.MenuHint{Mnemonic: "b", Description: "Duh"},
				model.MenuHint{Mnemonic: "a", Description: "Blee"},
				model.MenuHint{Mnemonic: "1", Description: "Zorg"},
			},
			e: []int{3, 0, 2, 1},
		},
		"all_strs": {
			hh: model.MenuHints{
				model.MenuHint{Mnemonic: "b", Description: "Bob"},
				model.MenuHint{Mnemonic: "a", Description: "Abby"},
				model.MenuHint{Mnemonic: "c", Description: "Chris"},
			},
			e: []int{1, 0, 2},
		},
		"all_ints": {
			hh: model.MenuHints{
				model.MenuHint{Mnemonic: "3", Description: "Bob"},
				model.MenuHint{Mnemonic: "2", Description: "Abby"},
				model.MenuHint{Mnemonic: "1", Description: "Chris"},
			},
			e: []int{2, 1, 0},
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			o := make(model.MenuHints, len(u.hh))
			copy(o, u.hh)
			sort.Sort(u.hh)
			for i, idx := range u.e {
				assert.Equal(t, o[idx], u.hh[i])
			}
		})
	}
}

func TestMenuHintsSortGroupsTheDangerousHintsLast(t *testing.T) {
	// given a destructive hint bound among the clean ones
	hh := model.MenuHints{
		{Mnemonic: "a", Description: "Amend"},
		{Mnemonic: "Shift-D", Description: "Discard", Dangerous: true},
		{Mnemonic: "b", Description: "Zulu"},
	}

	// when
	sort.Sort(hh)

	// then the destructive hint is listed with the ones that destroy work, at the end
	assert.Equal(t, "Shift-D", hh[len(hh)-1].Mnemonic)
	assert.False(t, hh[0].Dangerous)
	assert.False(t, hh[1].Dangerous)
}

func TestMenuHintsSortGroupsTheTaskBlocks(t *testing.T) {
	// given hints from two task blocks whose descriptions interleave alphabetically
	hh := model.MenuHints{
		{Mnemonic: "z", Description: "Copy", Group: 2},
		{Mnemonic: "a", Description: "Unstage", Group: 1},
		{Mnemonic: "b", Description: "Paste", Group: 2},
		{Mnemonic: "c", Description: "Stage", Group: 1},
	}

	// when
	sort.Sort(hh)

	// then each block is one run, listed in rank order
	assert.Equal(t, []string{"c", "a", "z", "b"}, mnemonics(hh))
}

func TestMenuHintsSortKeepsTheUngroupedHintsAfterTheTaskBlocks(t *testing.T) {
	// given a ranked hint and two hints no view ranked
	hh := model.MenuHints{
		{Mnemonic: "?", Description: "Help"},
		{Mnemonic: "t", Description: "View Tree", Group: 1},
		{Mnemonic: "!", Description: "Zulu"},
	}

	// when
	sort.Sort(hh)

	// then the ranked block leads and the ungrouped hints keep their alphabetical order behind it
	assert.Equal(t, []string{"t", "?", "!"}, mnemonics(hh))
}

func TestMenuHintsSortKeepsTheDangerousHintsLastWhateverTheirGroup(t *testing.T) {
	// given a destructive hint ranked ahead of a clean one
	hh := model.MenuHints{
		{Mnemonic: "Shift-D", Description: "Discard", Dangerous: true, Group: 1},
		{Mnemonic: "c", Description: "Commit", Group: 2},
		{Mnemonic: "Shift-E", Description: "Amend", Dangerous: true, Group: 3},
	}

	// when
	sort.Sort(hh)

	// then the rank does not lift a destructive key out of the cluster it ends the listing with
	assert.Equal(t, []string{"c", "Shift-D", "Shift-E"}, mnemonics(hh))
}

func mnemonics(hh model.MenuHints) []string {
	kk := make([]string, 0, len(hh))
	for _, h := range hh {
		kk = append(kk, h.Mnemonic)
	}

	return kk
}

func TestMenuHintBlank(t *testing.T) {
	uu := map[string]struct {
		hint model.MenuHint
		e    bool
	}{
		"yes": {hint: model.MenuHint{}, e: true},
		"no":  {hint: model.MenuHint{Mnemonic: "a", Description: "blee"}},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u.e, u.hint.IsBlank())
		})
	}
}

func TestMenuHintDisplayMarksDangerous(t *testing.T) {
	// given
	hint := model.MenuHint{Mnemonic: "d", Description: "Discard", Dangerous: true}

	// when
	got := hint.Display()

	// then
	assert.Equal(t, "! Discard", got)
}
