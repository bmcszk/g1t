// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dialog

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/rivo/tview"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/ui"
)

const pluginInputsKey = "pluginInputs"

// PluginInputValues holds the collected input values from the dialog.
type PluginInputValues map[string]string

// PluginInputsOkFunc is called when the user confirms the plugin inputs.
type PluginInputsOkFunc func(values PluginInputValues)

// PluginInputsFlashFunc is called to display flash messages.
type PluginInputsFlashFunc func(msg string)

// ShowPluginInputs pops a dialog to collect plugin input values.
func ShowPluginInputs(
	styles *config.Dialog,
	pages *ui.Pages,
	title string,
	inputs []config.PluginInput,
	flash PluginInputsFlashFunc,
	ok PluginInputsOkFunc,
	cancel cancelFunc,
) {
	if len(inputs) == 0 {
		ok(make(PluginInputValues))
		return
	}

	values := make(PluginInputValues)
	f := newPluginInputsForm(styles, inputs, values)
	f.AddButton("Cancel", func() {
		dismissPluginInputs(pages)
		cancel()
	})
	f.AddButton("OK", func() {
		confirmPluginInputs(inputs, values, flash, func() {
			ok(values)
			dismissPluginInputs(pages)
			cancel()
		})
	})
	styleButtons(f, styles)

	f.SetFocus(0)
	showPluginInputsModal(styles, pages, title, f, cancel)
}

// newPluginInputsForm builds the form holding one field per plugin input.
func newPluginInputsForm(styles *config.Dialog, inputs []config.PluginInput, values PluginInputValues) *tview.Form {
	f := tview.NewForm()
	f.SetItemPadding(0)
	f.SetButtonsAlign(tview.AlignCenter).
		SetButtonBackgroundColor(styles.ButtonBgColor.Color()).
		SetButtonTextColor(styles.ButtonFgColor.Color()).
		SetLabelColor(styles.LabelFgColor.Color()).
		SetFieldTextColor(styles.FieldFgColor.Color())
	for i := range inputs {
		addInputField(f, styles, &inputs[i], values)
	}

	return f
}

// inputLabel is the field's caption: the label when set, the name otherwise, starred when required.
func inputLabel(input *config.PluginInput) string {
	label := input.Name
	if input.Label != "" {
		label = input.Label
	}
	if input.Required {
		label += " *"
	}

	return label + ":"
}

// addInputField adds the form item the input's type asks for and records its value under the input's name.
func addInputField(f *tview.Form, styles *config.Dialog, input *config.PluginInput, values PluginInputValues) {
	label := inputLabel(input)

	switch input.Type {
	case config.InputTypeString:
		addStringInput(f, label, input, values)
	case config.InputTypeNumber:
		addNumberInput(f, label, input, values)
	case config.InputTypeBool:
		addBoolInput(f, label, input, values)
	case config.InputTypeDropdown:
		addDropdownInput(f, styles, label, input, values)
	}
}

func addStringInput(f *tview.Form, label string, input *config.PluginInput, values PluginInputValues) {
	values[input.Name] = input.Default
	f.AddInputField(label, input.Default, 40, nil, func(text string) {
		if strings.Contains(text, " ") {
			text = fmt.Sprintf("%q", text)
		}
		values[input.Name] = text
	})
}

// addNumberInput accepts a partially typed number, so the field can pass through empty and the sign and dot.
func addNumberInput(f *tview.Form, label string, input *config.PluginInput, values PluginInputValues) {
	values[input.Name] = input.Default
	f.AddInputField(label, input.Default, 20, func(text string, _ rune) bool {
		if text == "" || text == "-" || text == "." || text == "-." {
			return true
		}
		_, err := strconv.ParseFloat(text, 64)

		return err == nil
	}, func(text string) {
		values[input.Name] = text
	})
}

func addBoolInput(f *tview.Form, label string, input *config.PluginInput, values PluginInputValues) {
	values[input.Name] = input.Default
	f.AddCheckbox(label, input.Default == "true", func(checked bool) {
		values[input.Name] = fmt.Sprintf("%t", checked)
	})
}

// addDropdownInput adds the dropdown behind an empty option, so it starts unselected.
func addDropdownInput(f *tview.Form, styles *config.Dialog, label string, input *config.PluginInput, values PluginInputValues) {
	if len(input.Options) == 0 {
		return
	}
	options := append([]string{""}, input.Options...)
	defaultIndex := max(0, slices.Index(options, input.Default))
	values[input.Name] = options[defaultIndex]
	f.AddDropDown(label, options, defaultIndex, func(_ string, optionIndex int) {
		if optionIndex >= 0 && optionIndex < len(options) {
			values[input.Name] = options[optionIndex]
		}
	})
	styleDropdown(f, label, styles)
}

// styleDropdown paints the opened list of the dropdown item added under the label.
func styleDropdown(f *tview.Form, label string, styles *config.Dialog) {
	item := f.GetFormItemByLabel(label)
	if item == nil {
		return
	}
	dd, ok := item.(*tview.DropDown)
	if !ok {
		return
	}
	dd.SetListStyles(
		dropDownListStyle(styles.FgColor.Color(), styles.BgColor.Color()),
		dropDownListStyle(styles.ButtonFocusFgColor.Color(), styles.ButtonFocusBgColor.Color()),
	)
}

// styleButtons paints each button's focused colors.
func styleButtons(f *tview.Form, styles *config.Dialog) {
	for i := range f.GetButtonCount() {
		if b := f.GetButton(i); b != nil {
			b.SetBackgroundColorActivated(styles.ButtonFocusBgColor.Color())
			b.SetLabelColorActivated(styles.ButtonFocusFgColor.Color())
		}
	}
}

// confirmPluginInputs hands the values over when every required input is filled, after dropping the blank optional ones.
func confirmPluginInputs(inputs []config.PluginInput, values PluginInputValues, flash PluginInputsFlashFunc, confirmed func()) {
	if len(missingRequired(inputs, values)) > 0 {
		if flash != nil {
			flash("Required fields are missing")
		}

		return
	}
	dropBlankOptional(inputs, values)
	confirmed()
}

// missingRequired lists the required inputs left blank; a bool always holds a value.
func missingRequired(inputs []config.PluginInput, values PluginInputValues) []string {
	var missing []string
	for _, input := range inputs {
		if input.Required && input.Type != config.InputTypeBool && values[input.Name] == "" {
			missing = append(missing, input.Name)
		}
	}

	return missing
}

// dropBlankOptional removes the optional inputs the user left blank.
func dropBlankOptional(inputs []config.PluginInput, values PluginInputValues) {
	for _, input := range inputs {
		if !input.Required && input.Type != config.InputTypeBool && values[input.Name] == "" {
			delete(values, input.Name)
		}
	}
}

// showPluginInputsModal wraps the form in a modal and shows it.
func showPluginInputsModal(styles *config.Dialog, pages *ui.Pages, title string, f *tview.Form, cancel cancelFunc) {
	modal := ui.NewModalForm("<"+title+">", f)
	modal.SetTextColor(styles.FgColor.Color())
	modal.SetDoneFunc(func(int, string) {
		dismissPluginInputs(pages)
		cancel()
	})

	pages.AddPage(pluginInputsKey, modal, false, false)
	pages.ShowPage(pluginInputsKey)
}

func dismissPluginInputs(pages *ui.Pages) {
	pages.RemovePage(pluginInputsKey)
}
