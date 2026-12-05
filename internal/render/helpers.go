// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mattn/go-runewidth"
	"github.com/rivo/tview"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

func runesToNum(rr []rune) int64 {
	var r int64
	var m int64 = 1
	for i := len(rr) - 1; i >= 0; i-- {
		v := int64(rr[i] - '0')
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

// Truncate a string to the given l and suffix ellipsis if needed.
func Truncate(str string, width int) string {
	return runewidth.Truncate(str, width, string(tview.SemigraphicsHorizontalEllipsis))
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

	minutes := int(d / time.Minute)
	if minutes < 10 {
		s := int(d/time.Second) % 60
		if s == 0 {
			return strconv.Itoa(minutes) + "m"
		}
		return strconv.Itoa(minutes) + "m" + strconv.Itoa(s) + "s"
	} else if minutes < 60*3 {
		return strconv.Itoa(minutes) + "m"
	}

	hours := int(d / time.Hour)
	if hours < 8 {
		m := int(d/time.Minute) % 60
		if m == 0 {
			return strconv.Itoa(hours) + "h"
		}
		return strconv.Itoa(hours) + "h" + strconv.Itoa(m) + "m"
	} else if hours < 48 {
		return strconv.Itoa(hours) + "h"
	} else if hours < 24*8 {
		h := hours % 24
		if h == 0 {
			return strconv.Itoa(hours/24) + "d"
		}
		return strconv.Itoa(hours/24) + "d" + strconv.Itoa(h) + "h"
	} else if hours < 24*365*2 {
		return strconv.Itoa(hours/24) + "d"
	} else if hours < 24*365*8 {
		dy := (hours / 24) % 365
		if dy == 0 {
			return strconv.Itoa(hours/24/365) + "y"
		}
		return strconv.Itoa(hours/24/365) + "y" + strconv.Itoa(dy) + "d"
	}

	return strconv.Itoa(hours/24/365) + "y"
}
