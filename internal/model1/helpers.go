// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model1

import (
	"errors"
	"log/slog"
	"math"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/fvbommel/sortorder"

	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/slogs"
)

var ErrCustomColumn = errors.New("custom column resolution error")

// capacityScales maps a quantity suffix to its multiplier.
var capacityScales = map[string]float64{
	"":   1,
	"n":  1e-9,
	"u":  1e-6,
	"m":  1e-3,
	"k":  1e3,
	"M":  1e6,
	"G":  1e9,
	"T":  1e12,
	"P":  1e15,
	"E":  1e18,
	"Ki": 1 << 10,
	"Mi": 1 << 20,
	"Gi": 1 << 30,
	"Ti": 1 << 40,
	"Pi": 1 << 50,
	"Ei": 1 << 60,
}

// parallelRender fans work across NumCPU batch workers.
func parallelRender(n int, fn func(i int) error) error {
	if n == 0 {
		return nil
	}

	workers := min(runtime.NumCPU(), n)
	if workers < 1 {
		workers = 1
	}
	chunkSize := (n + workers - 1) / workers

	var (
		wg       sync.WaitGroup
		firstErr error
		errOnce  sync.Once
	)
	for w := range workers {
		lo := w * chunkSize
		hi := min(lo+chunkSize, n)
		if lo >= n {
			break
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := lo; i < hi; i++ {
				if err := fn(i); err != nil {
					errOnce.Do(func() { firstErr = err })
				}
			}
		}()
	}
	wg.Wait()

	return firstErr
}

func Hydrate(ns string, oo []resource.Object, rr Rows, re Renderer) error {
	return parallelRender(len(oo), func(i int) error {
		return handleRenderErr(re.Render(oo[i], ns, &rr[i]))
	})
}

func handleRenderErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrCustomColumn) {
		slog.Warn("Unable to resolve custom column; rendering partial row", slogs.Error, err)
		return nil
	}

	return err
}

// IsValid returns true if resource is valid, false otherwise.
func IsValid(_ string, h Header, r Row) bool {
	if len(r.Fields) == 0 {
		return true
	}
	idx, ok := h.IndexOf("VALID", true)
	if !ok || idx >= len(r.Fields) {
		return true
	}

	return strings.TrimSpace(r.Fields[idx]) == "" || strings.ToLower(strings.TrimSpace(r.Fields[idx])) == "true"
}

func sortLabels(m map[string]string) (keys, vals []string) {
	keys = make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	vals = make([]string, 0, len(m))
	for _, k := range keys {
		vals = append(vals, m[k])
	}

	return
}

// Converts labels string to map.
func labelize(labels string) map[string]string {
	ll := strings.Split(labels, ",")
	data := make(map[string]string, len(ll))
	for _, l := range ll {
		tokens := strings.Split(l, "=")
		if len(tokens) == 2 {
			data[tokens[0]] = tokens[1]
		}
	}

	return data
}

func durationToSeconds(duration string) int64 {
	if duration == "" {
		return 0
	}
	// Placeholders like <unknown>, <none> or n/a have no age and sort last.
	if duration[0] < '0' || duration[0] > '9' {
		return math.MaxInt64
	}

	num := make([]rune, 0, 5)
	var n, m int64
	for _, r := range duration {
		switch r {
		case 'y':
			m = 365 * 24 * 60 * 60
		case 'd':
			m = 24 * 60 * 60
		case 'h':
			m = 60 * 60
		case 'm':
			m = 60
		case 's':
			m = 1
		default:
			num = append(num, r)
			continue
		}
		n, num = n+runesToNum(num)*m, num[:0]
	}

	return n
}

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

// ParseCapacity converts a capacity string to a base-unit number.
// TODO(t1_3): seam — replaces k8s resource.Quantity; only common suffixes are honored.
func ParseCapacity(capacity string) (int64, bool) {
	n := capacityToNumber(capacity)

	return n, n != math.MaxInt64
}

// capacityToNumber converts a capacity string to a base-unit number for sorting.
// TODO(t1_3): seam — replaces k8s resource.Quantity; only common suffixes are honored.
func capacityToNumber(capacity string) int64 {
	s := strings.TrimSpace(capacity)
	if s == "" {
		return 0
	}
	i := len(s)
	for i > 0 && (s[i-1] < '0' || s[i-1] > '9') && s[i-1] != '.' {
		i--
	}
	num, err := strconv.ParseFloat(s[:i], 64)
	if err != nil {
		return math.MaxInt64
	}
	scale, ok := capacityScales[s[i:]]
	if !ok {
		return math.MaxInt64
	}

	return int64(num * scale)
}

// Less return true if v1 sorts before v2.
func Less(isNumber, isDuration, isCapacity bool, id1, id2, v1, v2 string) bool {
	var less, equal bool
	switch {
	case isNumber:
		less = lessNumber(v1, v2)
	case isDuration:
		less, equal = lessDuration(v1, v2)
	case isCapacity:
		less, equal = lessCapacity(v1, v2)
	default:
		less = sortorder.NaturalLess(v1, v2)
	}
	if v1 == v2 || equal {
		return sortorder.NaturalLess(id1, id2)
	}

	return less
}

// lessRow returns true if r1 should sort before r2 in ascending order.
// When isAge is true, every row must carry a non-zero Row.Age; callers check
// this so the whole sort uses one comparison and stays transitive.
func lessRow(isAge, isNumber, isDuration, isCapacity bool, idx int, r1, r2 Row) bool {
	if isAge {
		if r1.Age.Equal(r2.Age) {
			return sortorder.NaturalLess(r1.ID, r2.ID)
		}
		// Later creation time means younger, i.e. smaller age, which sorts first.
		return r1.Age.After(r2.Age)
	}
	v1, v2 := r1.Fields[idx], r2.Fields[idx]
	return Less(isNumber, isDuration, isCapacity, r1.ID, r2.ID, v1, v2)
}

func lessDuration(s1, s2 string) (less, equal bool) {
	d1, d2 := durationToSeconds(s1), durationToSeconds(s2)
	return d1 < d2, d1 == d2
}

func lessCapacity(s1, s2 string) (less, equal bool) {
	c1, c2 := capacityToNumber(s1), capacityToNumber(s2)

	return c1 < c2, c1 == c2
}

func lessNumber(s1, s2 string) bool {
	v1, v2 := strings.ReplaceAll(s1, ",", ""), strings.ReplaceAll(s2, ",", "")

	return sortorder.NaturalLess(v1, v2)
}
