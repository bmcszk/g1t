// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package cmd

import (
	"slices"
	"strings"

	"github.com/bmcszk/g1t/internal/config/data"
)

// ToLabels converts a string into a map of labels.
func ToLabels(s string) map[string]string {
	var (
		ll   = strings.Split(s, ",")
		lbls = make(map[string]string, len(ll))
	)
	for _, l := range ll {
		if k, v, ok := splitKv(l); ok {
			lbls[k] = v
		} else {
			continue
		}
	}
	if len(lbls) == 0 {
		return nil
	}

	return lbls
}

func splitKv(s string) (k, v string, ok bool) {
	for _, sep := range []string{labelFlagNotEq, labelFlagEqs, labelFlagEq} {
		if !strings.Contains(s, sep) {
			continue
		}
		before, after, _ := strings.Cut(s, sep)
		k, v = strings.TrimSpace(before), strings.TrimSpace(after)
		return k, v, k != "" && v != ""
	}

	return "", "", false
}

// ShouldAddSuggest checks if a suggestion match the given command.
func ShouldAddSuggest(command, suggest string) (string, bool) {
	if command != suggest && strings.HasPrefix(suggest, command) {
		return strings.TrimPrefix(suggest, command), true
	}

	return "", false
}

// SuggestSubCommand suggests namespaces or contexts based on current command.
func SuggestSubCommand(command string, namespaces, contexts []string) []string {
	suggests := subCommandSuggestions(NewInterpreter(command), command, namespaces, contexts)
	slices.Sort(suggests)

	return suggests
}

// subCommandSuggestions picks the slot the command line is completing.
func subCommandSuggestions(p *Interpreter, command string, namespaces, contexts []string) []string {
	switch {
	case p.IsCowCmd(), p.IsHelpCmd(), p.IsAliasCmd(), p.IsBailCmd(), p.IsDirCmd():
		return nil

	case p.IsXrayCmd():
		return xraySuggestions(p, namespaces)

	case p.IsContextCmd():
		return contextSlotSuggestions(p, command, contexts)
	}

	if p.HasNS() {
		return namespaceSlotSuggestions(p, command, namespaces, contexts)
	}
	if n, ok := p.HasContext(); ok {
		return completeCtx(command, n, contexts)
	}

	return nil
}

// xraySuggestions completes the xray command's namespace slot.
func xraySuggestions(p *Interpreter, namespaces []string) []string {
	_, ns, ok := p.XrayArgs()
	if !ok || ns == "" {
		return nil
	}

	return completeNS(ns, namespaces)
}

// contextSlotSuggestions completes the context argument.
func contextSlotSuggestions(p *Interpreter, command string, contexts []string) []string {
	n, ok := p.ContextArg()
	if !ok {
		return nil
	}

	return completeCtx(command, n, contexts)
}

// namespaceSlotSuggestions completes the context when one is pending, else the namespace.
func namespaceSlotSuggestions(p *Interpreter, command string, namespaces, contexts []string) []string {
	if n, ok := p.HasContext(); ok {
		if suggests := completeCtx(command, n, contexts); len(suggests) > 0 {
			return suggests
		}
	}
	ns, ok := p.NSArg()
	if !ok {
		return nil
	}

	return completeNS(ns, namespaces)
}

func completeNS(s string, nn []string) []string {
	s = strings.ToLower(s)
	var suggests []string
	if suggest, ok := ShouldAddSuggest(s, data.NamespaceAll); ok {
		suggests = append(suggests, suggest)
	}
	for _, ns := range nn {
		if suggest, ok := ShouldAddSuggest(s, ns); ok {
			suggests = append(suggests, suggest)
		}
	}

	return suggests
}

func completeCtx(command, s string, contexts []string) []string {
	var suggests []string
	for _, ctxName := range contexts {
		if suggest, ok := ShouldAddSuggest(s, ctxName); ok {
			if s == "" && !strings.HasSuffix(command, " ") {
				suggests = append(suggests, " "+suggest)
				continue
			}
			suggests = append(suggests, suggest)
		}
	}

	return suggests
}
