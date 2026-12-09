// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"bytes"
	"cmp"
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

// viewerFor builds the viewer a jump opens: the registered one for that resource, or a plain browser.
func viewerFor(gvr resource.GVR) ResourceViewer {
	if mv, ok := customViewers[gvr]; ok && mv.viewerFn != nil {
		return mv.viewerFn(gvr)
	}

	return NewBrowser(gvr)
}

// gitJump opens the view a git jump rule names for the selected row, and reports whether a rule fired at all. The rule's
// field selector templates the instance the target view opens, so a commits rule hands a tree its SHA.
func gitJump(t *Table) bool {
	rule, ok := t.App().CustomJumps().GetRule(string(t.GVR()))
	if !ok {
		return false
	}
	instance, err := applyTemplate(rule.FieldSelector, jumpRow(t))
	if err != nil {
		t.App().Flash().Errf("Custom jump failed: %s", err)
		return true
	}
	v := viewerFor(resource.GVR(rule.TargetGVR))
	v.SetInstance(instance)
	if err := t.App().inject(v, false); err != nil {
		t.App().Flash().Errf("Custom jump failed: %s", err)
	}

	return true
}

// jumpRow names the selected row the way a jumps.yaml template reads it: id is the row identity, path/branch/author/date
// come from the row's cells. A key the view does not carry stays empty, so a template over it renders blank rather than
// failing.
func jumpRow(t *Table) map[string]any {
	env := t.EnvFn()()
	jr := map[string]any{"id": t.GetSelectedItem(), "path": "", "branch": "", "author": "", "date": ""}
	for _, k := range []string{"path", "author", "date"} {
		jr[k] = env["COL-"+strings.ToUpper(k)]
	}
	jr["branch"] = cmp.Or(env["COL-BRANCH"], env["COL-NAME"])

	return jr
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

	v := viewerFor(targetGVR)
	if err := applyJumpSelectors(v, rule, sourceObj); err != nil {
		return err
	}
	activateNamespace(app, targetNS)

	if err := app.inject(v, false); err != nil {
		return fmt.Errorf("failed to inject target view: %w", err)
	}

	return nil
}

// applyJumpSelectors fills the target view's label and field selectors from the rule's templates.
func applyJumpSelectors(v ResourceViewer, rule *config.JumpRule, sourceObj map[string]any) error {
	if err := applyLabelSelector(v, rule.LabelSelector, sourceObj); err != nil {
		return err
	}
	fieldSel, err := fieldSelectorTemplate(rule.FieldSelector, sourceObj)
	if err != nil {
		return err
	}
	v.SetContextFn(chainContext(v.GetContextFn(), fieldSel))

	return nil
}

// applyLabelSelector sets the view's label selector from the rule's template.
func applyLabelSelector(v ResourceViewer, tmpl string, sourceObj map[string]any) error {
	if tmpl == "" {
		return nil
	}
	labelStr, err := applyTemplate(tmpl, sourceObj)
	if err != nil {
		return fmt.Errorf("failed to process label selector template: %w", err)
	}
	v.SetLabelSelector(model.LabelQuery(labelStr), true)

	return nil
}

// fieldSelectorTemplate renders the rule's field selector, empty when the rule carries none.
func fieldSelectorTemplate(tmpl string, sourceObj map[string]any) (string, error) {
	if tmpl == "" {
		return "", nil
	}
	fieldSel, err := applyTemplate(tmpl, sourceObj)
	if err != nil {
		return "", fmt.Errorf("failed to process field selector template: %w", err)
	}

	return fieldSel, nil
}

// activateNamespace makes the jumped-to namespace the active one, logging a config save failure.
func activateNamespace(app *App, ns string) {
	if ns == "" || ns == cfgdata.NamespaceAll || ns == cfgdata.ClusterScope {
		return
	}
	if err := app.Config.SetActiveNamespace(ns); err != nil {
		slog.Error("Unable to set active namespace during custom jump", slogs.Error, err)
	}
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
