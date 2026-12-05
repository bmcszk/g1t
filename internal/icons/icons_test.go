// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package icons_test

import (
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/icons"
)

func TestGlyph_EveryNameCarriesANerdAndAnASCIIEntry(t *testing.T) {
	names := icons.Names()
	require.NotEmpty(t, names)
	require.GreaterOrEqual(t, len(names), 15)

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			// when
			nerd := icons.Glyph(name, false)
			ascii := icons.Glyph(name, true)

			// then
			assert.NotEmpty(t, nerd)
			assert.False(t, isASCIIText(nerd), "nerd glyph %q must come from the private use area", nerd)
			assert.True(t, isPrivateUse(nerd), "nerd glyph %q must sit in the nerd font private use area", nerd)
			assert.NotEmpty(t, ascii)
			assert.True(t, isASCIIText(ascii), "fallback %q must be plain printable ASCII", ascii)
			assert.NotEqual(t, nerd, ascii)
		})
	}
}

func TestGlyph_FollowsTheNoIconsToggle(t *testing.T) {
	uu := map[string]struct {
		nerd, ascii string
	}{
		icons.Branch: {nerd: "\uec6f", ascii: "b"},
		icons.Commit: {nerd: "\ueafc", ascii: "o"},
		icons.Stash:  {nerd: "\uec26", ascii: "S"},
		icons.Tag:    {nerd: "\uea66", ascii: "T"},
		icons.Dirty:  {nerd: "\uea71", ascii: "*"},
	}

	for name, u := range uu {
		t.Run(name, func(t *testing.T) {
			// when
			nerd := icons.Glyph(name, false)
			ascii := icons.Glyph(name, true)

			// then
			assert.Equal(t, u.nerd, nerd)
			assert.Equal(t, u.ascii, ascii)
		})
	}
}

func TestGlyph_UnknownNameDrawsNothing(t *testing.T) {
	// when
	nerd := icons.Glyph("no-such-icon", false)
	ascii := icons.Glyph("no-such-icon", true)

	// then
	assert.Empty(t, nerd)
	assert.Empty(t, ascii)
}

func isASCIIText(s string) bool {
	for _, r := range s {
		if r > unicode.MaxASCII || !unicode.IsPrint(r) {
			return false
		}
	}

	return true
}

func isPrivateUse(s string) bool {
	for _, r := range s {
		if !unicode.Is(unicode.Co, r) {
			return false
		}
	}

	return true
}
