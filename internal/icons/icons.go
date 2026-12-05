// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package icons

import "sort"

// Icon is one concept's nerd-font glyph and the plain ASCII fallback every terminal can draw.
type Icon struct {
	Nerd  string
	ASCII string
}

// Names of the shipped icons; call sites name an icon through these constants so a typo cannot render nothing.
const (
	Branch  = "branch"
	Commit  = "commit"
	Merge   = "merge"
	Stash   = "stash"
	Tag     = "tag"
	Remote  = "remote"
	Push    = "push"
	Pull    = "pull"
	Fetch   = "fetch"
	Diff    = "diff"
	DiffAdd = "diff_add"
	DiffDel = "diff_del"
	Lock    = "lock"
	Unlock  = "unlock"
	Warn    = "warn"
	Error   = "error"
	Info    = "info"
	History = "history"
	Search  = "search"
	Cmd     = "cmd"
	Dirty   = "dirty"
	Clean   = "clean"
	Folder  = "folder"
	File    = "file"
)

var table = map[string]Icon{
	Branch:  {Nerd: "\uec6f", ASCII: "b"},
	Commit:  {Nerd: "\ueafc", ASCII: "o"},
	Merge:   {Nerd: "\ueafe", ASCII: "M"},
	Stash:   {Nerd: "\uec26", ASCII: "S"},
	Tag:     {Nerd: "\uea66", ASCII: "T"},
	Remote:  {Nerd: "\uea63", ASCII: "R"},
	Push:    {Nerd: "\ueb41", ASCII: "^"},
	Pull:    {Nerd: "\ueb40", ASCII: "v"},
	Fetch:   {Nerd: "\uec1d", ASCII: "F"},
	Diff:    {Nerd: "\ueae1", ASCII: "d"},
	DiffAdd: {Nerd: "\ueadc", ASCII: "+"},
	DiffDel: {Nerd: "\ueadf", ASCII: "-"},
	Lock:    {Nerd: "\uea75", ASCII: "[R]"},
	Unlock:  {Nerd: "\ueb74", ASCII: "[RW]"},
	Warn:    {Nerd: "\uea6c", ASCII: "!"},
	Error:   {Nerd: "\uea87", ASCII: "x"},
	Info:    {Nerd: "\uea74", ASCII: "i"},
	History: {Nerd: "\uea82", ASCII: "h"},
	Search:  {Nerd: "\uea6d", ASCII: "/"},
	Cmd:     {Nerd: "\uea85", ASCII: ">"},
	Dirty:   {Nerd: "\uea71", ASCII: "*"},
	Clean:   {Nerd: "\ueab2", ASCII: "V"},
	Folder:  {Nerd: "\uea83", ASCII: "D"},
	File:    {Nerd: "\uea7b", ASCII: "f"},
}

// Glyph returns the icon's nerd-font glyph, or its ASCII fallback when the terminal carries no nerd font.
func Glyph(name string, noIcons bool) string {
	ic, ok := table[name]
	if !ok {
		return ""
	}
	if noIcons {
		return ic.ASCII
	}

	return ic.Nerd
}

// Names lists every icon name in sorted order.
func Names() []string {
	names := make([]string, 0, len(table))
	for name := range table {
		names = append(names, name)
	}
	sort.Strings(names)

	return names
}
