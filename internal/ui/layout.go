package ui

import "github.com/rivo/tview"

// RootLayout composes left tree + right editor + status bar.
type RootLayout struct {
	Root      *tview.Flex
	LeftPane  *tview.Flex
	RightPane *tview.Flex
	Status    *tview.TextView
}

func NewRootLayout(left tview.Primitive, right tview.Primitive) *RootLayout {
	status := tview.NewTextView().
		SetDynamicColors(true).
		SetText("[gray]mini-ide-go — Ctrl+B: Tree, Ctrl+E: Editor, Ctrl+Q: Quit")

	// Right pane can later be: tabs on top + editor view below.
	rightPane := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(right, 0, 1, false)

	main := tview.NewFlex().
		AddItem(left, 32, 0, true).     // fixed width for tree, focus on start
		AddItem(rightPane, 0, 1, false) // grow editor

	root := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(main, 0, 1, true).
		AddItem(status, 1, 0, false)

	return &RootLayout{
		Root:      root,
		LeftPane:  left.(*tview.Flex),
		RightPane: rightPane,
		Status:    status,
	}
}

func (r *RootLayout) Primitive() tview.Primitive { return r.Root }

func (r *RootLayout) SetStatus(text string) {
	r.Status.SetText(text)
}
