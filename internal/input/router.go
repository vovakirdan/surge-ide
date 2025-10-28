package input

import (
	"github.com/gdamore/tcell/v2"
)

// LocalHandler handles key events in a focused pane.
// Return true if the event is consumed and should NOT propagate globally.
type LocalHandler interface {
	HandleKey(ev *tcell.EventKey) bool
}

// FocusID identifies current logical focus (tree/editor/…).
type FocusID string

const (
	FocusTree   FocusID = "tree"
	FocusEditor FocusID = "editor"
	FocusDialog FocusID = "dialog"
)

// Router separates global vs local event handling.
type Router struct {
	// Who is focused now (updated by App when focus changes).
	Focused FocusID

	// Hook to deliver a command from global keys (e.g., switch focus).
	OnCommand func(cmd string)

	// Local handlers for each focus area.
	Local map[FocusID]LocalHandler
}

func NewRouter() *Router {
	return &Router{
		Focused: FocusTree,
		Local:   map[FocusID]LocalHandler{},
	}
}

// GlobalCapture processes global shortcuts first.
// Return (nil) to STOP propagation; return (ev) to let tview deliver to focused primitive.
func (r *Router) GlobalCapture(ev *tcell.EventKey) *tcell.EventKey {
	// Global quits and focus switching.
	switch {
	case ev.Key() == tcell.KeyCtrlQ:
		r.OnCommand("quit")
		return nil
	case ev.Key() == tcell.KeyCtrlB:
		r.OnCommand("focus_tree")
		return nil
	case ev.Key() == tcell.KeyCtrlE:
		r.OnCommand("focus_editor")
		return nil
	case ev.Key() == tcell.KeyF2:
		r.OnCommand("toggle_right")
		return nil
	case ev.Key() == tcell.KeyCtrlT:
		r.OnCommand("open_settings")
		return nil
	case ev.Key() == tcell.KeyCtrlR:
		r.OnCommand("refresh_tree")
		return nil
	// Alt+- shrink left; Alt+= grow left
	case ev.Key() == tcell.KeyRune && ev.Modifiers()&tcell.ModAlt != 0 && ev.Rune() == '-':
		r.OnCommand("left_shrink")
		return nil
	case ev.Key() == tcell.KeyRune && ev.Modifiers()&tcell.ModAlt != 0 && (ev.Rune() == '=' || ev.Rune() == '+'):
		r.OnCommand("left_grow")
		return nil
	}
	return ev
}

// LocalCapture lets the focused pane consume keys before they reach default handlers.
func (r *Router) LocalCapture(ev *tcell.EventKey) *tcell.EventKey {
	if h, ok := r.Local[r.Focused]; ok {
		if h.HandleKey(ev) {
			return nil
		}
	}
	return ev
}
