// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package cmd

import (
	"regexp"
)

const (
	cowCmd         = "cow"
	canCmd         = "can"
	nsFlag         = "-n"
	filterFlag     = "/"
	labelFlagEq    = "="
	labelFlagEqs   = "=="
	labelFlagNotEq = "!="
	labelFlagIn    = " in "
	labelFlagNotin = " notin "
	labelFlagQuote = "'"
	labelFlag      = "-l"
	fuzzyFlag      = "-f"
	contextFlag    = "@"
)

var (
	labelFlags = []string{
		labelFlagEq,
		labelFlagEqs,
		labelFlagNotEq,
		labelFlagIn,
		labelFlagNotin,
	}
	rbacRX = regexp.MustCompile(`^can\s+([ugs]):\s*([\w-:]+)\s*$`)

	contextCmd = []string{
		"ctx",
		"context",
		"contexts",
	}
	namespaceCmd = []string{
		"ns",
		"namespace",
		"namespaces",
	}
	dirCmd = []string{
		"dir",
		"dirs",
		"d",
		"ls",
	}
	bailCmd = []string{
		"q",
		"q!",
		"qa",
		"Q",
		"quit",
		"exit",
	}
	helpCmd = []string{
		"?",
		"h",
		"help",
	}
	aliasCmd = []string{
		"a",
		"alias",
		"aliases",
	}
	xrayCmd = []string{
		"x",
		"xr",
		"xray",
	}
)
