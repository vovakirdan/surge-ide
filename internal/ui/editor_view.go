package ui

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"surge-ide/internal/input"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/zyedidia/rope"
)

const (
	editorPlaceholder = "Open a file from the tree (Enter) — Ctrl+S to save, Ctrl+W to close"
	maxUndoHistory    = 240
)

// EditorView manages the editor tabs, buffers and editing widget.
type EditorView struct {
	Root    *tview.Flex
	tabs    *TabsBar
	area    *tview.TextArea
	buffers []*editorBuffer
	active  int

	suspended bool

	onStatus func(text string, d time.Duration)
}

// editorBuffer stores the state of a single opened file.
type editorBuffer struct {
	tab       Tab
	rope      *rope.Node
	undoStack []*rope.Node
	redoStack []*rope.Node
	saved     string
}

func newEditorBuffer(path, text string) *editorBuffer {
	return &editorBuffer{
		tab: Tab{
			Title: filepath.Base(path),
			Path:  path,
			Dirty: false,
		},
		rope:  rope.New(append([]byte{}, text...)),
		saved: text,
	}
}

func cloneRope(n *rope.Node) *rope.Node {
	if n == nil {
		return rope.New([]byte{})
	}
	return rope.New(append([]byte{}, n.Value()...))
}

func (b *editorBuffer) currentText() string {
	if b.rope == nil {
		return ""
	}
	return string(b.rope.Value())
}

func (b *editorBuffer) applyText(text string, recordHistory bool) {
	if b.rope == nil {
		b.rope = rope.New([]byte{})
	}
	if text == b.currentText() {
		b.updateDirty()
		return
	}
	if recordHistory {
		b.pushUndo(cloneRope(b.rope))
		b.redoStack = nil
	}
	b.rope = rope.New(append([]byte{}, text...))
	b.updateDirty()
}

func (b *editorBuffer) pushUndo(node *rope.Node) {
	if node == nil {
		return
	}
	b.undoStack = append(b.undoStack, node)
	if len(b.undoStack) > maxUndoHistory {
		copy(b.undoStack, b.undoStack[len(b.undoStack)-maxUndoHistory:])
		b.undoStack = b.undoStack[len(b.undoStack)-maxUndoHistory:]
	}
}

func (b *editorBuffer) markSaved(text string) {
	b.saved = text
	b.updateDirty()
}

func (b *editorBuffer) updateDirty() {
	if b.rope == nil {
		b.tab.Dirty = b.saved != ""
		return
	}
	b.tab.Dirty = b.currentText() != b.saved
}

func (b *editorBuffer) undo() (string, bool) {
	if len(b.undoStack) == 0 {
		return "", false
	}
	last := b.undoStack[len(b.undoStack)-1]
	b.undoStack = b.undoStack[:len(b.undoStack)-1]
	b.redoStack = append(b.redoStack, cloneRope(b.rope))
	b.rope = cloneRope(last)
	b.updateDirty()
	return b.currentText(), true
}

func (b *editorBuffer) redo() (string, bool) {
	if len(b.redoStack) == 0 {
		return "", false
	}
	next := b.redoStack[len(b.redoStack)-1]
	b.redoStack = b.redoStack[:len(b.redoStack)-1]
	b.pushUndo(cloneRope(b.rope))
	b.rope = cloneRope(next)
	b.updateDirty()
	return b.currentText(), true
}

func NewEditorView() *EditorView {
	tabs := NewTabsBar()
	area := tview.NewTextArea()
	area.SetPlaceholder(editorPlaceholder)
	area.SetDisabled(true)

	ev := &EditorView{
		Root:    tview.NewFlex().SetDirection(tview.FlexRow),
		tabs:    tabs,
		area:    area,
		active:  -1,
		buffers: []*editorBuffer{},
	}

	ev.Root.AddItem(tabs.View, 1, 0, false)
	ev.Root.AddItem(area, 0, 1, true)

	tabs.OnSelect = func(idx int) {
		ev.selectTab(idx)
	}
	tabs.OnClose = func(idx int) {
		ev.closeTab(idx)
	}

	area.SetChangedFunc(func() {
		if ev.suspended {
			return
		}
		ev.onTextChanged()
	})

	return ev
}

// SetStatusHandler registers callback for status messages.
func (e *EditorView) SetStatusHandler(fn func(text string, d time.Duration)) {
	e.onStatus = fn
}

// Primitive returns the root primitive.
func (e *EditorView) Primitive() tview.Primitive { return e.Root }

// FocusTarget returns the widget to focus for editing.
func (e *EditorView) FocusTarget() tview.Primitive { return e.area }

// HandleKey implements input.LocalHandler.
func (e *EditorView) HandleKey(ev *tcell.EventKey) bool {
	switch {
	case ev.Key() == tcell.KeyCtrlS:
		e.saveActive()
		return true
	case ev.Key() == tcell.KeyCtrlW:
		e.closeTab(e.active)
		return true
	case ev.Key() == tcell.KeyCtrlZ:
		e.applyUndo()
		return true
	case ev.Key() == tcell.KeyCtrlY:
		e.applyRedo()
		return true
	case ev.Key() == tcell.KeyRune && ev.Modifiers()&tcell.ModAlt != 0 && (ev.Rune() == '[' || ev.Rune() == ']' || (ev.Rune() >= '1' && ev.Rune() <= '9')):
		switch ev.Rune() {
		case '[':
			e.reorderActive(e.active - 1)
		case ']':
			e.reorderActive(e.active + 1)
		default:
			e.selectTab(int(ev.Rune() - '1'))
		}
		return true
	case ev.Key() == tcell.KeyLeft && ev.Modifiers()&tcell.ModAlt != 0:
		e.stepActive(-1)
		return true
	case ev.Key() == tcell.KeyRight && ev.Modifiers()&tcell.ModAlt != 0:
		e.stepActive(1)
		return true
	}
	return false
}

func (e *EditorView) onTextChanged() {
	if e.active < 0 || e.active >= len(e.buffers) {
		return
	}
	buf := e.buffers[e.active]
	text := e.area.GetText()
	buf.applyText(text, true)
	e.updateTabs()
}

func (e *EditorView) updateTabs() {
	tabs := make([]Tab, len(e.buffers))
	for i, buf := range e.buffers {
		t := buf.tab
		t.Dirty = buf.tab.Dirty
		tabs[i] = t
	}
	e.tabs.SetTabs(tabs, e.active)
}

func (e *EditorView) selectTab(idx int) {
	if idx < 0 || idx >= len(e.buffers) {
		return
	}
	if idx == e.active {
		return
	}
	e.active = idx
	e.applyActiveBuffer(false)
	e.updateTabs()
}

func (e *EditorView) applyActiveBuffer(cursorEnd bool) {
	if e.active < 0 || e.active >= len(e.buffers) {
		e.suspended = true
		e.area.SetDisabled(true)
		e.area.SetText("", false)
		e.suspended = false
		return
	}
	buf := e.buffers[e.active]
	e.suspended = true
	e.area.SetDisabled(false)
	e.area.SetText(buf.currentText(), cursorEnd)
	e.suspended = false
}

func (e *EditorView) stepActive(delta int) {
	n := len(e.buffers)
	if n == 0 {
		return
	}
	idx := e.active
	if idx < 0 {
		idx = 0
	}
	idx = (idx + delta + n) % n
	e.active = idx
	e.applyActiveBuffer(false)
	e.updateTabs()
}

func (e *EditorView) reorderActive(newIdx int) {
	if len(e.buffers) < 2 || e.active < 0 {
		return
	}
	if newIdx < 0 || newIdx >= len(e.buffers) {
		return
	}
	if newIdx == e.active {
		return
	}
	buf := e.buffers[e.active]
	e.buffers = append(e.buffers[:e.active], e.buffers[e.active+1:]...)
	if newIdx >= len(e.buffers) {
		e.buffers = append(e.buffers, buf)
		e.active = len(e.buffers) - 1
	} else {
		e.buffers = append(e.buffers[:newIdx], append([]*editorBuffer{buf}, e.buffers[newIdx:]...)...)
		e.active = newIdx
	}
	e.updateTabs()
}

func (e *EditorView) closeTab(idx int) {
	if idx < 0 || idx >= len(e.buffers) {
		return
	}

	buf := e.buffers[idx]
	if buf.tab.Dirty && e.onStatus != nil {
		e.onStatus(fmt.Sprintf("[yellow]TODO: confirm closing unsaved file %s", buf.tab.Title), 4*time.Second)
	}

	e.buffers = append(e.buffers[:idx], e.buffers[idx+1:]...)

	switch {
	case len(e.buffers) == 0:
		e.active = -1
		e.applyActiveBuffer(false)
	case idx <= e.active && e.active > 0:
		e.active--
		e.applyActiveBuffer(false)
	default:
		if e.active >= len(e.buffers) {
			e.active = len(e.buffers) - 1
		}
		e.applyActiveBuffer(false)
	}
	e.updateTabs()
}

func (e *EditorView) applyUndo() {
	if e.active < 0 || e.active >= len(e.buffers) {
		return
	}
	buf := e.buffers[e.active]
	if text, ok := buf.undo(); ok {
		e.suspended = true
		e.area.SetText(text, false)
		e.suspended = false
		e.updateTabs()
	}
}

func (e *EditorView) applyRedo() {
	if e.active < 0 || e.active >= len(e.buffers) {
		return
	}
	buf := e.buffers[e.active]
	if text, ok := buf.redo(); ok {
		e.suspended = true
		e.area.SetText(text, false)
		e.suspended = false
		e.updateTabs()
	}
}

// OpenFile loads the given path into the editor (or focuses existing tab).
func (e *EditorView) OpenFile(path string) error {
	if path == "" {
		return errors.New("empty path")
	}
	for idx, buf := range e.buffers {
		if buf.tab.Path == path {
			e.active = idx
			e.applyActiveBuffer(false)
			e.updateTabs()
			return nil
		}
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	buf := newEditorBuffer(path, string(content))
	e.buffers = append(e.buffers, buf)
	e.active = len(e.buffers) - 1
	e.applyActiveBuffer(false)
	e.updateTabs()
	return nil
}

func (e *EditorView) saveActive() {
	if e.active < 0 || e.active >= len(e.buffers) {
		return
	}
	buf := e.buffers[e.active]
	if buf.tab.Path == "" {
		if e.onStatus != nil {
			e.onStatus("[yellow]Save dialog not implemented yet", 3*time.Second)
		}
		return
	}
	text := e.area.GetText()
	if err := ensureDir(filepath.Dir(buf.tab.Path)); err != nil {
		if e.onStatus != nil {
			e.onStatus("[red]"+err.Error(), 4*time.Second)
		}
		return
	}
	if err := os.WriteFile(buf.tab.Path, []byte(text), 0o644); err != nil {
		if e.onStatus != nil {
			e.onStatus("[red]"+err.Error(), 4*time.Second)
		}
		return
	}
	buf.applyText(text, false)
	buf.markSaved(text)
	e.updateTabs()
	if e.onStatus != nil {
		e.onStatus(fmt.Sprintf("[green]Saved %s", buf.tab.Title), 3*time.Second)
	}
}

func ensureDir(dir string) error {
	if dir == "" || dir == "." {
		return nil
	}
	return os.MkdirAll(dir, fs.FileMode(0o755))
}

var _ input.LocalHandler = (*EditorView)(nil)
