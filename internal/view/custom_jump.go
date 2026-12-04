// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"text/template"

	"github.com/bmcszk/g1t/internal"
	"github.com/bmcszk/g1t/internal/config"
	cfgdata "github.com/bmcszk/g1t/internal/config/data"
	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/slogs"
)

// chainContext keeps the viewer's own context values and adds the field selector.
func chainContext(existingCtxFn ContextFunc, fieldSelector string) ContextFunc {
	return func(ctx context.Context) context.Context {
		if existingCtxFn != nil {
			ctx = existingCtxFn(ctx)
		}
		if fieldSelector != "" {
			ctx = context.WithValue(ctx, internal.KeyFields, fieldSelector)
		}
		return ctx
	}
}

// customJump handles custom jumps between resources based on user configuration.
func customJump(app *App, _ resource.GVR, sourcePath string, rule *config.JumpRule) error {
	sourceObj, err := fetchResourceObject(app, sourcePath)
	if err != nil {
		return fmt.Errorf("failed to fetch source resource: %w", err)
	}

	targetGVR := resource.GVR(rule.TargetGVR)
	targetNS, err := determineTargetNamespace(sourcePath, rule.TargetNamespace, sourceObj)
	if err != nil {
		return err
	}

	var v ResourceViewer
	if mv, ok := customViewers[targetGVR]; ok && mv.viewerFn != nil {
		v = mv.viewerFn(targetGVR)
	} else {
		v = NewBrowser(targetGVR)
	}

	var labelStr string
	if rule.LabelSelector != "" {
		if labelStr, err = applyTemplate(rule.LabelSelector, sourceObj); err != nil {
			return fmt.Errorf("failed to process label selector template: %w", err)
		}
		v.SetLabelSelector(model.LabelQuery(labelStr), true)
	}

	var fieldSel string
	if rule.FieldSelector != "" {
		if fieldSel, err = applyTemplate(rule.FieldSelector, sourceObj); err != nil {
			return fmt.Errorf("failed to process field selector template: %w", err)
		}
	}
	v.SetContextFn(chainContext(v.GetContextFn(), fieldSel))

	if targetNS != "" && targetNS != cfgdata.NamespaceAll && targetNS != cfgdata.ClusterScope {
		if err := app.Config.SetActiveNamespace(targetNS); err != nil {
			slog.Error("Unable to set active namespace during custom jump", slogs.Error, err)
		}
	}

	if err := app.inject(v, false); err != nil {
		return fmt.Errorf("failed to inject target view: %w", err)
	}

	return nil
}

// fetchResourceObject retrieves the resource row fields for templating.
func fetchResourceObject(app *App, path string) (map[string]any, error) {
	return app.Repo().Get(context.Background(), path)
}

// determineTargetNamespace determines which namespace to use for the target resource.
func determineTargetNamespace(sourcePath, targetNSConfig string, sourceObj map[string]any) (string, error) {
	sourceNS, _ := dao.Namespaced(sourcePath)

	switch targetNSConfig {
	case "":
		if sourceNS == cfgdata.ClusterScope {
			return cfgdata.ClusterScope, nil
		}
		return sourceNS, nil
	case "all":
		return cfgdata.NamespaceAll, nil
	default:
		if strings.Contains(targetNSConfig, "{{") {
			return applyTemplate(targetNSConfig, sourceObj)
		}
		return targetNSConfig, nil
	}
}

// applyTemplate applies Go template to the selector using the source resource data.
func applyTemplate(tmplStr string, data map[string]any) (string, error) {
	tmpl, err := template.New("selector").Parse(tmplStr)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}
