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
	form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEnter:
			dialog.fireSubmit()
			return nil
		case tcell.KeyEsc:
			dialog.fireCancel()
			return nil
		}
		return event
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

// ConfirmDialog wraps tview.Modal for reusable yes/no prompts.
type ConfirmDialog struct {
	modal    *tview.Modal
	onResult func(confirm bool)
}

// NewConfirmDialog constructs a confirmation dialog with the provided labels.
func NewConfirmDialog(title, confirmLabel, cancelLabel string) *ConfirmDialog {
	if confirmLabel == "" {
		confirmLabel = "OK"
	}
	if cancelLabel == "" {
		cancelLabel = "Cancel"
	}
	modal := tview.NewModal().
		SetText("").
		SetBackgroundColor(tview.Styles.PrimitiveBackgroundColor).
		AddButtons([]string{confirmLabel, cancelLabel})
	if title != "" {
		modal.SetTitle(title).SetBorder(true)
	}

	dialog := &ConfirmDialog{modal: modal}
	modal.SetDoneFunc(func(buttonIndex int, buttonLabel string) {
		switch buttonIndex {
		case 0:
			dialog.fireResult(true)
		default:
			dialog.fireResult(false)
		}
	})
	return dialog
}

// Primitive returns the root primitive for page stacking.
func (c *ConfirmDialog) Primitive() tview.Primitive { return c.modal }

// FocusTarget returns the primitive to focus when the dialog is shown.
func (c *ConfirmDialog) FocusTarget() tview.Primitive { return c.modal }

// SetText updates the dialog message.
func (c *ConfirmDialog) SetText(text string) {
	c.modal.SetText(text)
}

// SetResultFunc registers the confirmation callback.
func (c *ConfirmDialog) SetResultFunc(fn func(confirm bool)) {
	c.onResult = fn
}

func (c *ConfirmDialog) fireResult(confirm bool) {
	if c.onResult != nil {
		c.onResult(confirm)
	}
}
