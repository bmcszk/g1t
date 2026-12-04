package view

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/view/cmd"
)

func Test_viewMetaFor(t *testing.T) {
	uu := map[string]struct {
		cmd string
		gvr string
		err string
	}{
		"empty": {
			err: "`` command not found",
		},

		"toast": {
			cmd: "v1/pd",
			err: "`v1/pd` command not found",
		},

		"gvr": {
			cmd: "v1/pods",
			gvr: "v1/pods",
		},

		"short-name": {
			cmd: "po",
			gvr: "v1/pods",
		},

		"custom-alias": {
			cmd: "pdl",
			gvr: "pod @fred 'app=blee' default",
		},
	}

	c := &Command{
		alias: &dao.Alias{
			Aliases: config.NewAliases(),
		},
	}
	c.alias.Define("v1/pods", "po", "pod", "pods", "v1/pods")
	c.alias.Define("pod default", "pd")
	c.alias.Define("pod @fred 'app=blee' default", "pdl")

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			// when
			gvr, _, _, err := c.viewMetaFor(cmd.NewInterpreter(u.cmd))

			// then
			if u.err != "" {
				assert.EqualError(t, err, u.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, resource.GVR(u.gvr), gvr)
		})
	}
}
