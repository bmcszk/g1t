// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/ui"
)

func TestFlash(t *testing.T) {
	const delay = 10 * time.Millisecond
	uu := map[string]struct {
		l            model.FlashLevel
		i, nerd, asc string
	}{
		"info": {l: model.FlashInfo, i: "hello", nerd: "\uea74 hello", asc: "i hello"},
		"warn": {l: model.FlashWarn, i: "hello", nerd: "\uea6c hello", asc: "! hello"},
		"err":  {l: model.FlashErr, i: "hello", nerd: "\uea87 hello", asc: "x hello"},
	}

	a := ui.NewApp(config.NewConfig(), "test")
	f := ui.NewFlash(a)
	f.SetTestMode(true)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go f.Watch(ctx, a.Flash().Channel())

	for k := range uu {
		u := uu[k]
		for _, noIcons := range []bool{false, true} {
			t.Run(k+"/"+variant(noIcons), func(t *testing.T) {
				// given
				a.Config.G1t.UI.NoIcons = noIcons
				e := u.nerd
				if noIcons {
					e = u.asc
				}

				// when
				a.Flash().SetMessage(u.l, u.i)
				time.Sleep(delay)

				// then
				assert.Equal(t, e, f.GetText(false))
			})
		}
	}
}

func variant(noIcons bool) string {
	if noIcons {
		return "ascii"
	}

	return "nerd"
}
