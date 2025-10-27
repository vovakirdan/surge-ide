package ui

import (
	"github.com/rivo/tview"
	"github.com/gdamore/tcell/v2"
)

// RootLayout composes left tree + right editor + status bar.
type RootLayout struct {
	Root      *tview.Flex
	Main      *tview.Flex     // left + gutter + right
	LeftPane  *tview.Flex
	Gutter    *tview.TextView // vertical separator
	RightPane *tview.Flex
	Status    *tview.TextView

	leftWidth int    // fixed width in cells
	rightOn   bool   // editor visible?
}

const (
	leftWidthDefault = 32 // todo: read from yaml
)

func NewRootLayout(left tview.Primitive, right tview.Primitive) *RootLayout {
	status := tview.NewTextView().SetDynamicColors(true).
		SetText("[gray]Ctrl+B: Tree • Ctrl+E: Editor • Alt+-/Alt+= resize • F2 toggle editor • Ctrl+Q quit")

	leftBox := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(left, 0, 1, true)

	gutter := tview.NewTextView().SetDynamicColors(true)
	gutter.SetText("│") // vertical bar; you can repeat to style // todo: read from yaml
	gutter.SetTextColor(tcell.ColorPurple)

	rightPane := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(right, 0, 1, false)

	main := tview.NewFlex().
		AddItem(leftBox, leftWidthDefault, 0, true).  // fixed width
		AddItem(gutter, 1, 0, false).   // gutter 1 column
		AddItem(rightPane, 0, 1, false) // grows

	root := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(main, 0, 1, true).
		AddItem(status, 1, 0, false)

	return &RootLayout{
		Root: root, Main: main, LeftPane: leftBox,
		Gutter: gutter, RightPane: rightPane, Status: status,
		leftWidth: leftWidthDefault, rightOn: true,
	}
}

func (r *RootLayout) Primitive() tview.Primitive { return r.Root }

func (r *RootLayout) SetStatus(text string) {
	r.Status.SetText(text)
}

func (r *RootLayout) SetLeftWidth(n int) {
	if n < 0 { n = 0 }
	r.leftWidth = n
	r.rebuild()
}

func (r *RootLayout) GrowLeft(delta int)   { r.SetLeftWidth(r.leftWidth + delta) }
func (r *RootLayout) ShrinkLeft(delta int) { r.SetLeftWidth(r.leftWidth - delta) }

func (r *RootLayout) ToggleRight() {
	r.rightOn = !r.rightOn
	if !r.rightOn {
		// ?
	} else {
		// ?
	}
	r.rebuild()
}

func (r *RootLayout) rebuild() {
	// Rebuild Main flex with current leftWidth/rightOn
	r.Main.Clear()

	// left
	r.Main.AddItem(r.LeftPane, r.leftWidth, 0, true)
	// gutter (always shown; you can hide it if you want)
	r.Main.AddItem(r.Gutter, 1, 0, false)

	if r.rightOn {
		r.Main.AddItem(r.RightPane, 0, 1, false)
	}
}
