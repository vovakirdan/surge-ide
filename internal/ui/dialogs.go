package ui

import (
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// InputDialog provides a reusable centered modal dialog with a single input field.
type InputDialog struct {
	grid        *tview.Grid
	form        *tview.Form
	input       *tview.InputField
	submitLabel string
	cancelLabel string

	onSubmit func(text string)
	onCancel func()
}

// NewInputDialog constructs a centered modal dialog with the given labels.
func NewInputDialog(title, fieldLabel, submitLabel string) *InputDialog {
	if submitLabel == "" {
		submitLabel = "OK"
	}

	input := tview.NewInputField().
		SetLabel(fieldLabel + ": ").
		SetAcceptanceFunc(func(text string, lastChar rune) bool {
			// prevent direct newline input
			return lastChar != '\n' && lastChar != '\r'
		})

	form := tview.NewForm().
		AddFormItem(input)

	dialog := &InputDialog{
		form:        form,
		input:       input,
		submitLabel: submitLabel,
		cancelLabel: "Cancel",
	}

	form.AddButton(submitLabel, dialog.fireSubmit)
	form.AddButton(dialog.cancelLabel, dialog.fireCancel)
	form.SetButtonsAlign(tview.AlignRight)
	form.SetBorder(true).
		SetTitle(title).
		SetTitleAlign(tview.AlignLeft)

	form.SetCancelFunc(dialog.fireCancel)

	input.SetDoneFunc(func(key tcell.Key) {
		switch key {
		case tcell.KeyEnter:
			dialog.fireSubmit()
		case tcell.KeyEsc:
			dialog.fireCancel()
		}
	})

	dialog.grid = centeredPrimitive(form, 60, 7)

	return dialog
}

// centeredPrimitive wraps p into a grid that centers it on the screen.
func centeredPrimitive(p tview.Primitive, width, height int) *tview.Grid {
	grid := tview.NewGrid().
		SetColumns(0, width, 0).
		SetRows(0, height, 0)

	grid.AddItem(p, 1, 1, 1, 1, 0, 0, true)
	return grid
}

// Primitive exposes the root primitive for inclusion in a Pages stack.
func (d *InputDialog) Primitive() tview.Primitive { return d.grid }

// FocusTarget returns the primitive to focus when the dialog is shown.
func (d *InputDialog) FocusTarget() tview.Primitive { return d.form }

// SetText sets the current input value.
func (d *InputDialog) SetText(value string) {
	d.input.SetText(value)
}

// SetLabel updates the input field label.
func (d *InputDialog) SetLabel(label string) {
	d.input.SetLabel(label + ": ")
}

// SetDoneFunc registers the submit handler.
func (d *InputDialog) SetDoneFunc(fn func(string)) {
	d.onSubmit = fn
}

// SetCancelFunc registers the cancel handler.
func (d *InputDialog) SetCancelFunc(fn func()) {
	d.onCancel = fn
}

func (d *InputDialog) fireSubmit() {
	if d.onSubmit == nil {
		return
	}
	text := strings.TrimSpace(d.input.GetText())
	d.onSubmit(text)
}

func (d *InputDialog) fireCancel() {
	if d.onCancel != nil {
		d.onCancel()
	}
}
