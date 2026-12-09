// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"strings"
	"testing"
	"time"

	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
)

func TestToAge(t *testing.T) {
	uu := map[string]struct {
		t time.Time
		e string
	}{
		"zero": {
			t: time.Time{},
			e: UnknownValue,
		},
	}

	for k := range uu {
		uc := uu[k]
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, uc.e, ToAge(uc.t))
		})
	}
}

func TestToAgeHuman(t *testing.T) {
	uu := map[string]struct {
		t, e string
	}{
		"blank": {
			t: "",
			e: UnknownValue,
		},
		"good": {
			t: time.Now().Add(-10 * time.Second).Format(time.RFC3339Nano),
			e: "10s",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u.e, toAgeHuman(u.t))
		})
	}
}

func TestTruncate(t *testing.T) {
	uu := map[string]struct {
		data string
		size int
		e    string
	}{
		"same": {
			data: "fred",
			size: 4,
			e:    "fred",
		},
		"small": {
			data: "fred",
			size: 10,
			e:    "fred",
		},
		"larger": {
			data: "fred",
			size: 3,
			e:    "fr…",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u.e, Truncate(u.data, u.size))
		})
	}
}

func TestMapToStr(t *testing.T) {
	uu := []struct {
		i map[string]string
		e string
	}{
		{map[string]string{"blee": "duh", "aa": "bb"}, "aa=bb,blee=duh"},
		{map[string]string{}, ""},
	}
	for _, u := range uu {
		assert.Equal(t, u.e, mapToStr(u.i))
	}
}

func BenchmarkMapToStr(b *testing.B) {
	ll := map[string]string{
		"blee": "duh",
		"aa":   "bb",
	}

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		mapToStr(ll)
	}
}

func TestRunesToNum(t *testing.T) {
	uu := map[string]struct {
		rr []rune
		e  int64
	}{
		"0": {
			rr: []rune(""),
			e:  0,
		},
		"100": {
			rr: []rune("100"),
			e:  100,
		},
		"64": {
			rr: []rune("64"),
			e:  64,
		},
		"52640": {
			rr: []rune("52640"),
			e:  52640,
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u.e, runesToNum(u.rr))
		})
	}
}

func BenchmarkRunesToNum(b *testing.B) {
	rr := []rune("5465")

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		runesToNum(rr)
	}
}

func TestIntToStr(t *testing.T) {
	uu := []struct {
		v int
		e string
	}{
		{0, "0"},
		{10, "10"},
	}

	for _, u := range uu {
		assert.Equal(t, u.e, IntToStr(u.v))
	}
}

func BenchmarkIntToStr(b *testing.B) {
	v := 10
	b.ResetTimer()
	b.ReportAllocs()
	for range b.N {
		IntToStr(v)
	}
}

func TestTruncateMarked_KeepsAShortValueVerbatim(t *testing.T) {
	// given
	const (
		value  = "commit two"
		marker = "[#ff0000::]…"
	)

	// when
	got := TruncateMarked(value, 20, marker)

	// then
	assert.Equal(t, value, got, "a value that fits must not grow a marker")
}

func TestTruncateMarked_CutsToTheWidthAndEndsWithTheTaggedMarker(t *testing.T) {
	// given
	const (
		value  = "a subject that runs past the edge"
		width  = 11
		marker = "[#ff0000::]…"
	)

	// when
	got := TruncateMarked(value, width, marker)

	// then
	assert.Equal(t, "a subject "+marker, got)
	assert.Equal(t, width, tview.TaggedStringWidth(got), "the cut fills the width it was given")
}

func TestTruncateMarked_KeepsTheTagsOfTheKeptText(t *testing.T) {
	// given
	const (
		value  = "[#1e90ff]●[-] pink"
		width  = 5
		marker = "[#ff0000::]…"
	)

	// when
	got := TruncateMarked(value, width, marker)

	// then
	assert.Equal(t, "[#1e90ff]●[-] pi"+marker, got, "a tag costs no width and must survive the cut")
	assert.Equal(t, width, tview.TaggedStringWidth(got))
}

func TestTruncateMarked_CountsWideRunesAsTheirCells(t *testing.T) {
	// given
	const (
		value  = "日本語のテキスト"
		width  = 5
		marker = "[#ff0000::]…"
	)

	// when
	got := TruncateMarked(value, width, marker)

	// then
	assert.Equal(t, "日本"+marker, got, "a double width rune takes two cells")
	assert.Equal(t, width, tview.TaggedStringWidth(got))
}

func TestTruncateMarked_DoesNotCountABracketRunTheRendererPrints(t *testing.T) {
	// given a value whose brackets are content — a Go slice, a regexp class — and not a color tag
	for _, value := range []string{
		"slice []int and a map[string][]byte and no more",
		"a regexp [a-z]+ and [0-9]{2,3} that runs past the edge",
	} {
		const (
			width  = 20
			marker = "[#ff0000::]…"
		)

		// when
		got := TruncateMarked(value, width, marker)

		// then the cut fills the width it was given, whatever the text below it looks like
		assert.Equal(t, width, tview.TaggedStringWidth(got), "cut %q fills the width", value)
		assert.True(t, strings.HasSuffix(got, marker), "the cut of %q ends with the marker", value)
	}
}

func TestVisibleWidth_CountsWhatTheDrawPrints(t *testing.T) {
	uu := []struct {
		value string
		cells int
	}{
		{value: "", cells: 0},
		{value: "fred", cells: 4},
		{value: "  middle  ", cells: 10},
		{value: "[green]fred[-]", cells: 4},
		{value: "[#1e90ff]*[#ff8700]|", cells: 2},
		{value: "a[b]c", cells: 2},
		{value: "slice []int", cells: 11},
		{value: "héllo", cells: 5},
		{value: "ユニcode", cells: 8},
		{value: "tab\there", cells: 7},
	}

	for _, u := range uu {
		assert.Equal(t, u.cells, VisibleWidth(u.value), "width of %q", u.value)
	}
}

func TestVisibleWidth_AgreesWithTheTviewStep(t *testing.T) {
	uu := []string{
		"",
		"-",
		"@@ -50,203 +50,203 @@",
		"  context line with payload-xxxxxxxxxxxxxxxxxxxxxxxx",
		"[green]+added[-]",
		"[[a-z]+]+",
		"日本語テキスト",
		"mixed 日本 text",
		"\x00control",
		"emoji 😅 here",
	}

	for _, value := range uu {
		assert.Equal(t, tview.TaggedStringWidth(value), VisibleWidth(value), "width of %q", value)
	}
}
