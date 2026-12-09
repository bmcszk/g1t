// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package cmd

import (
	"maps"
	"slices"
	"strings"
)

const (
	nsKey      = "ns"
	topicKey   = "topic"
	filterKey  = "filter"
	fuzzyKey   = "fuzzy"
	labelKey   = "labels"
	contextKey = "context"
)

type args map[string]string

func newArgs(p *Interpreter, aa []string) args {
	arguments := make(args, len(aa))
	for i := 0; i < len(aa); i++ {
		a := strings.TrimSpace(aa[i])
		if strings.HasPrefix(a, fuzzyFlag) {
			i = arguments.setFuzzy(aa, i, a)
			continue
		}
		arguments.setArgument(p, a)
	}

	return arguments
}

// setFuzzy records the fuzzy filter, taking the next word when the flag stands alone, and returns the last index read.
func (a args) setFuzzy(all []string, i int, arg string) int {
	if arg != fuzzyFlag {
		a[fuzzyKey] = strings.ToLower(arg[len(fuzzyFlag):])

		return i
	}
	i++
	if i < len(all) {
		a[fuzzyKey] = strings.ToLower(strings.TrimSpace(all[i]))
	}

	return i
}

// setArgument records one trimmed word: a flag, a label, or the slot the command's resource reads.
func (a args) setArgument(p *Interpreter, arg string) {
	switch {
	case strings.HasPrefix(arg, filterFlag):
		a.setFilter(p, arg)

	case strings.HasPrefix(arg, contextFlag):
		a[contextKey] = arg[1:]

	case arg == labelFlag:
		// Just skip -l, the selector after it is picked up as a label.
		// Quoted selectors get moved to the end, so don't grab the next word.

	case strings.HasPrefix(arg, labelFlag) && isLabelArg(arg):
		a[labelKey] = arg[len(labelFlag):]

	case isLabelArg(arg):
		a[labelKey] = arg

	default:
		a.setTopic(p, arg)
	}
}

// setFilter records the filter, or the dir command's topic when the filter flag starts one.
func (a args) setFilter(p *Interpreter, arg string) {
	if p.IsDirCmd() {
		if _, ok := a[topicKey]; !ok {
			a[topicKey] = arg
		}

		return
	}
	a[filterKey] = strings.ToLower(arg[1:])
}

// setTopic places a bare word in the slot the command's resource reads it from.
func (a args) setTopic(p *Interpreter, arg string) {
	switch {
	case p.IsContextCmd():
		a[contextKey] = arg

	case p.IsDirCmd():
		if _, ok := a[topicKey]; !ok {
			a[topicKey] = arg
		}

	case p.IsXrayCmd():
		// The xray topic and its path keep their case: revisions and paths are case-sensitive.
		if _, ok := a[topicKey]; ok {
			a[nsKey] = arg

			return
		}
		a[topicKey] = arg

	default:
		// The instance slot keeps its case: revisions and paths are case-sensitive.
		a[nsKey] = arg
	}
}

func (a args) String() string {
	ss := make([]string, 0, len(a))
	kk := maps.Keys(a)
	for _, k := range slices.Sorted(kk) {
		v := a[k]
		switch k {
		case labelKey:
			v = "'" + v + "'"
		case filterKey:
			v = filterFlag + v
		case fuzzyKey:
			v = fuzzyFlag + " " + v
		case contextKey:
			v = contextFlag + v
		}
		ss = append(ss, v)
	}

	return strings.Join(ss, " ")
}

func (a args) hasFilters() bool {
	_, fok := a[filterKey]
	_, zok := a[fuzzyKey]
	_, lok := a[labelKey]

	return fok || zok || lok
}

func isLabelArg(arg string) bool {
	for _, flag := range labelFlags {
		if strings.Contains(arg, flag) {
			return true
		}
	}

	return false
}
