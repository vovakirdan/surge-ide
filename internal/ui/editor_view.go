package ui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"surge-ide/internal/input"
)

// EditorView is a placeholder for step 1: just a text area with a caret marker.
// Later we will replace internals with a real rope-backed buffer + highlighting.
type EditorView struct {
	View *tview.TextView
	Mode string // "NORMAL" or "INSERT"
}

func NewEditorView() *EditorView {
	tv := tview.NewTextView().
		SetDynamicColors(true).
		SetRegions(false).
		SetScrollable(true)

	ev := &EditorView{View: tv, Mode: "NORMAL"}
	ev.render()
	return ev
}

func (e *EditorView) render() {
	e.View.SetText(fmt.Sprintf("[yellow]Editor[%s] placeholder — press Ctrl+E to focus, Ctrl+B to switch to Tree, Ctrl+Q to quit.", " "+e.Mode+" "))
}

// HandleKey implements input.LocalHandler.
// For step 1 we only toggle mode and show a message.
func (e *EditorView) HandleKey(ev *tcell.EventKey) bool {
	switch {
	case ev.Key() == tcell.KeyRune && ev.Rune() == 'i' && e.Mode == "NORMAL":
		e.Mode = "INSERT"
		e.render()
		return true
	case ev.Key() == tcell.KeyEsc && e.Mode == "INSERT":
		e.Mode = "NORMAL"
		e.render()
		return true
	}
	return false
}

var _ input.LocalHandler = (*EditorView)(nil)
