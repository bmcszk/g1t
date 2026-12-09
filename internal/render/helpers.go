// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
	"github.com/rivo/tview"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

func runesToNum(rr []rune) int64 {
	var r int64
	var m int64 = 1
	for _, r0 := range slices.Backward(rr) {
		v := int64(r0 - '0')
		r += v * m
		m *= 10
	}

	return r
}

// AsThousands prints a number with thousand separator.
func AsThousands(n int64) string {
	p := message.NewPrinter(language.English)
	return p.Sprintf("%d", n)
}

// AsStatus returns error as string.
func AsStatus(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func mapToStr(m map[string]string) string {
	if len(m) == 0 {
		return ""
	}

	kk := make([]string, 0, len(m))
	for k := range m {
		kk = append(kk, k)
	}
	sort.Strings(kk)

	bb := make([]byte, 0, 100)
	for i, k := range kk {
		bb = append(bb, k+"="+m[k]...)
		if i < len(kk)-1 {
			bb = append(bb, ',')
		}
	}

	return string(bb)
}

// Pad a string up to the given length or truncates if greater than length.
func Pad(s string, width int) string {
	if len(s) == width {
		return s
	}

	if len(s) > width {
		return Truncate(s, width)
	}

	return s + strings.Repeat(" ", width-len(s))
}

// AsPerc prints a number as percentage with parens.
func AsPerc(p string) string {
	return "(" + p + ")"
}

// PrintPerc prints a number as percentage.
func PrintPerc(p int) string {
	return strconv.Itoa(p) + "%"
}

// IntToStr converts an int to a string.
func IntToStr(p int) string {
	return strconv.Itoa(p)
}

// VisibleWidth is the cells a value paints. A printable ASCII value without a bracket counts one cell per byte, which
// is what a patch line, a line number and a stat row are; everything else — a color tag, a wide rune, a control cell —
// goes through tview's own step, so a planned width never disagrees with the draw that fills it.
func VisibleWidth(s string) int {
	for i := range len(s) {
		if s[i] < ' ' || s[i] > '~' || s[i] == '[' {
			return tview.TaggedStringWidth(s)
		}
	}

	return len(s)
}

// Truncate a string to the given l and suffix ellipsis if needed.
func Truncate(str string, width int) string {
	return runewidth.Truncate(str, width, string(tview.SemigraphicsHorizontalEllipsis))
}

// TruncateMarked cuts s to width cells, keeps the color tags of the kept text and ends the cut with marker, so a clipped
// row says that content continues instead of stopping at a bare cut. marker carries its own tags and is one cell wide.
func TruncateMarked(s string, width int, marker string) string {
	if width <= 0 {
		return ""
	}
	if VisibleWidth(s) <= width {
		return s
	}

	var (
		out  strings.Builder
		used int
	)
	for i := 0; i < len(s); {
		if tag, size := scanTag(s[i:]); size > 0 {
			out.WriteString(tag)
			i += size
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		w := runewidth.RuneWidth(r)
		if used+w > width-1 {
			break
		}
		out.WriteString(s[i : i+size])
		used += w
		i += size
	}
	out.WriteString(marker)

	return out.String()
}

// scanTag reads one color tag at the start of s, or reports none when the bracket run is content tview would print. A
// bracket run is a tag when the renderer reads the run alone as no text at all, so the clip counts exactly the cells the
// draw prints: "[]" (a Go slice), "[a-z]" (a regexp class) and "[ ]" are content, "[red]" and "[::b]" are tags.
func scanTag(s string) (tag string, size int) {
	if s == "" || s[0] != '[' {
		return "", 0
	}
	for i := 1; i < len(s); i++ {
		if s[i] == ']' {
			if tview.TaggedStringWidth(s[:i+1]) > 0 {
				return "", 0
			}

			return s[:i+1], i + 1
		}
		if !isTagByte(s[i]) {
			return "", 0
		}
	}

	return "", 0
}

// isTagByte reports the bytes a tview color tag holds: a color name or hex value, its separators and its attributes.
func isTagByte(b byte) bool {
	letter := b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9'

	return letter || strings.IndexByte("#:-\"", b) >= 0
}

// ToAge converts a timestamp to a human readable duration.
func ToAge(t time.Time) string {
	if t.IsZero() {
		return UnknownValue
	}

	return humanDuration(time.Since(t))
}

func toAgeHuman(s string) string {
	if s == "" {
		return UnknownValue
	}

	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return NAValue
	}

	return humanDuration(time.Since(t))
}

// humanDuration renders d as a short age: seconds under two minutes, then minutes, hours, days and years.
func humanDuration(d time.Duration) string {
	if seconds := int(d.Seconds()); seconds < -1 {
		return UnknownValue
	} else if seconds < 0 {
		return "0s"
	} else if seconds < 60*2 {
		return strconv.Itoa(seconds) + "s"
	}

	if s, ok := humanMinutes(d); ok {
		return s
	}
	if s, ok := humanHours(d); ok {
		return s
	}
	if s, ok := humanDays(d); ok {
		return s
	}

	return humanYears(d)
}

// humanMinutes renders a duration under three hours in minutes, carrying the seconds under ten minutes.
func humanMinutes(d time.Duration) (string, bool) {
	minutes := int(d / time.Minute)
	if minutes >= 60*3 {
		return "", false
	}
	if minutes >= 10 {
		return strconv.Itoa(minutes) + "m", true
	}
	if s := int(d/time.Second) % 60; s != 0 {
		return strconv.Itoa(minutes) + "m" + strconv.Itoa(s) + "s", true
	}

	return strconv.Itoa(minutes) + "m", true
}

// humanHours renders a duration under two days in hours, carrying the minutes under eight hours.
func humanHours(d time.Duration) (string, bool) {
	hours := int(d / time.Hour)
	if hours >= 24*2 {
		return "", false
	}
	if hours >= 8 {
		return strconv.Itoa(hours) + "h", true
	}
	if m := int(d/time.Minute) % 60; m != 0 {
		return strconv.Itoa(hours) + "h" + strconv.Itoa(m) + "m", true
	}

	return strconv.Itoa(hours) + "h", true
}

// humanDays renders a duration under two years in days, carrying the hours under eight days.
func humanDays(d time.Duration) (string, bool) {
	hours := int(d / time.Hour)
	if hours >= 24*365*2 {
		return "", false
	}
	if hours >= 24*8 {
		return strconv.Itoa(hours/24) + "d", true
	}
	if h := hours % 24; h != 0 {
		return strconv.Itoa(hours/24) + "d" + strconv.Itoa(h) + "h", true
	}

	return strconv.Itoa(hours/24) + "d", true
}

// humanYears renders a duration of two years or more, carrying the days under eight years.
func humanYears(d time.Duration) string {
	hours := int(d / time.Hour)
	years := hours / 24 / 365
	if days := (hours / 24) % 365; hours < 24*365*8 && days != 0 {
		return strconv.Itoa(years) + "y" + strconv.Itoa(days) + "d"
	}

	return strconv.Itoa(years) + "y"
}
