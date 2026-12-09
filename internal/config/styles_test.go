// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config_test

import (
	"reflect"
	"sort"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/lucasb-eyer/go-colorful"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
)

func TestNewStyle(t *testing.T) {
	s := config.NewStyles()

	assert.Equal(t, config.Color("black"), s.G1t.Body.BgColor)
	assert.Equal(t, config.Color("cadetblue"), s.G1t.Body.FgColor)
	assert.Equal(t, config.Color("lightskyblue"), s.G1t.Frame.Status.NewColor)
	assert.NotEmpty(t, s.Views().Graph.Lanes)
	assert.NotEmpty(t, s.Views().Diff.AddColor)
}

func TestColor(t *testing.T) {
	uu := map[string]tcell.Color{
		"blah":    tcell.ColorDefault,
		"blue":    tcell.ColorBlue.TrueColor(),
		"#ffffff": tcell.NewHexColor(16777215),
		"#ff0000": tcell.NewHexColor(16711680),
	}

	for k := range uu {
		c, u := k, uu[k]
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u, config.NewColor(c).Color())
		})
	}
}

func TestSkinHappy(t *testing.T) {
	s := config.NewStyles()
	require.NoError(t, s.Load("../../skins/black-and-wtf.yaml", false))
	s.Update()

	assert.Equal(t, "#ffffff", s.Body().FgColor.String())
	assert.Equal(t, "#000000", s.Body().BgColor.String())
	assert.Equal(t, "#000000", s.Table().BgColor.String())
	assert.Equal(t, tcell.ColorWhite.TrueColor(), s.FgColor())
	assert.Equal(t, tcell.ColorBlack.TrueColor(), s.BgColor())
	assert.Equal(t, tcell.ColorBlack.TrueColor(), tview.Styles.PrimitiveBackgroundColor)
}

func TestG1tSkinsSetGitViewKeys(t *testing.T) {
	for _, name := range g1tSkins() {
		t.Run(name, func(t *testing.T) {
			// given the shipped skin loaded from the skins dir
			s := config.NewStyles()
			require.NoError(t, s.Load("../../skins/"+name+".yaml", false))

			// when the git-view styles are read
			v := s.Views()

			// then every git-view key the engine added carries a color
			assert.NotEmpty(t, v.Diff.AddColor)
			assert.NotEmpty(t, v.Diff.DelColor)
			assert.NotEmpty(t, v.Diff.ContextColor)
			require.NotEmpty(t, v.Graph.Lanes)
			for i, lane := range v.Graph.Lanes {
				assert.NotEmpty(t, lane, "lane %d", i)
			}
		})
	}
}

func TestNewStyles_NamesEveryPulseSeriesColor(t *testing.T) {
	// given
	s := config.NewStyles()

	// when
	colors := s.Charts().ResourceColors

	// then
	for _, series := range pulseSeriesNames() {
		assert.NotEmptyf(t, colors[series], "series %q", series)
	}
}

func TestG1tSkins_CarryEveryPulseSeriesColor(t *testing.T) {
	for _, name := range g1tSkins() {
		// given
		s := config.NewStyles()
		require.NoError(t, s.Load("../../skins/"+name+".yaml", false))

		// when
		colors := s.Charts().ResourceColors

		// then
		for _, series := range pulseSeriesNames() {
			assert.NotEmptyf(t, colors[series], "skin %q series %q", name, series)
		}
	}
}

// pulseSeriesNames are the skin keys the pulse view reads, in chart order.
func pulseSeriesNames() []string {
	return []string{"dirty", "ahead", "behind", "stashes", "unpushed", "commits/7d"}
}

func g1tSkins() []string {
	return []string{"default", "dracula", "gruvbox-dark", "nord", "tokyonight"}
}

func TestSkinLoad(t *testing.T) {
	uu := map[string]struct {
		f   string
		err string
	}{
		"not-exist": {
			f:   "testdata/skins/blee.yaml",
			err: "open testdata/skins/blee.yaml: no such file or directory",
		},
		"toast": {
			f: "testdata/skins/boarked.yaml",
			err: `Additional property bgColor is not allowed
Additional property fgColor is not allowed
Additional property logoColor is not allowed
Invalid type. Expected: object, given: array`,
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			s := config.NewStyles()
			err := s.Load(u.f, false)
			if err != nil {
				assert.Equal(t, u.err, err.Error())
			}
			assert.Equal(t, "#5f9ea0", s.Body().FgColor.String())
			assert.Equal(t, "#000000", s.Body().BgColor.String())
			assert.Equal(t, "#000000", s.Table().BgColor.String())
			assert.Equal(t, tcell.ColorCadetBlue.TrueColor(), s.FgColor())
			assert.Equal(t, tcell.ColorBlack.TrueColor(), s.BgColor())
			assert.Equal(t, tcell.ColorBlack.TrueColor(), tview.Styles.PrimitiveBackgroundColor)
		})
	}
}

func TestG1tSkinInvertFlipsLuminance(t *testing.T) {
	for _, name := range g1tSkins() {
		t.Run(name, func(t *testing.T) {
			// given the same shipped skin loaded plain and inverted
			plain := loadSkin(t, name, false)
			inverted := loadSkin(t, name, true)

			// when every color of the skin is paired with its inverted twin
			pairs := skinColors(&plain.G1t)
			invertedColors := skinColors(&inverted.G1t)
			require.Len(t, invertedColors, len(pairs))
			require.NotEmpty(t, pairs)

			// then every color moved, and each one crossed to the other half of the lightness range
			for i, c := range pairs {
				if !isInvertible(c) {
					continue
				}
				inv := invertedColors[i]
				assert.NotEqual(t, c.String(), inv.String(), "color %q did not move", c)
				assert.NotEqual(t, isLight(t, c), isLight(t, inv), "lightness of %q stayed on the same side", c)
			}
		})
	}
}

func loadSkin(t *testing.T, name string, invert bool) *config.Styles {
	t.Helper()
	s := config.NewStyles()
	require.NoError(t, s.Load("../../skins/"+name+".yaml", invert))

	return s
}

func skinColors(s *config.Style) []config.Color {
	var cc []config.Color
	collectSkinColors(reflect.ValueOf(s).Elem(), &cc)

	return cc
}

func collectSkinColors(v reflect.Value, out *[]config.Color) {
	switch v.Kind() {
	case reflect.Struct:
		for _, field := range v.Fields() {
			collectSkinColors(field, out)
		}
	case reflect.Slice:
		for i := range v.Len() {
			collectSkinColors(v.Index(i), out)
		}
	case reflect.Map:
		keys := v.MapKeys()
		sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })
		for _, k := range keys {
			collectSkinColors(v.MapIndex(k), out)
		}
	case reflect.String:
		if c, ok := v.Interface().(config.Color); ok {
			*out = append(*out, c)
		}
	}
}

func isInvertible(c config.Color) bool {
	return c != config.DefaultColor && c != config.TransparentColor && c != ""
}

func isLight(t *testing.T, c config.Color) bool {
	t.Helper()

	return lightness(t, c) >= 0.5
}

func lightness(t *testing.T, c config.Color) float64 {
	t.Helper()
	col, err := colorful.Hex(c.String())
	require.NoError(t, err)
	l, _, _ := col.OkLch()

	return l
}
