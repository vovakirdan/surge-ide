package ui

import (
	"surge-ide/internal/config"

	"github.com/rivo/tview"
)

// RootLayout composes left tree + right editor + status bar.
type RootLayout struct {
	Root      *tview.Flex
	Main      *tview.Flex // left + gutter + right
	LeftPane  *tview.Flex
	RightPane *tview.Flex
	Status    *tview.TextView

	leftWidth     int // fixed width in cells
	prevLeftWidth int
	rightOn       bool // editor visible?
	statusOn      bool
}

func NewRootLayout(left tview.Primitive, right tview.Primitive, leftTitle, rightTitle string, cfg *config.Config) *RootLayout {
	status := tview.NewTextView().SetDynamicColors(true).
		SetText("[gray]Ctrl+B: Tree • Ctrl+E: Editor • Alt+-/Alt+= resize • F2 toggle editor • Ctrl+Q quit")

	leftBox := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(left, 0, 1, true)
	if leftTitle != "" {
		leftBox.SetBorder(true).SetTitle(leftTitle)
	} else {
		leftBox.SetBorder(true).SetTitle(" Files ")
	}

	rightPane := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(right, 0, 1, false)
	if rightTitle != "" {
		rightPane.SetBorder(true).SetTitle(rightTitle)
	} else {
		rightPane.SetBorder(true).SetTitle(" Editor ")
	}

	main := tview.NewFlex().
		AddItem(leftBox, cfg.Layout.LeftWidth, 0, true). // fixed width
		AddItem(rightPane, 0, 1, false)                  // grows

	root := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(main, 0, 1, true).
		AddItem(status, 1, 0, false)

	return &RootLayout{
		Root: root, Main: main, LeftPane: leftBox,
		RightPane: rightPane, Status: status,
		leftWidth: cfg.Layout.LeftWidth, prevLeftWidth: cfg.Layout.LeftWidth,
		rightOn: cfg.Layout.RightOn, statusOn: cfg.UI.ShowStatus,
	}
}

func (r *RootLayout) Primitive() tview.Primitive { return r.Root }

func (r *RootLayout) SetStatus(text string) {
	r.Status.SetText(text)
}

func (r *RootLayout) SetLeftWidth(n int) {
	if n < 0 {
		n = 0
	}
	// Пропускаем пересборку если значение не изменилось
	if r.leftWidth == n {
		return
	}
	r.leftWidth = n
	r.rebuild()
}

func (r *RootLayout) GrowLeft(delta int)   { r.SetLeftWidth(r.leftWidth + delta) }
func (r *RootLayout) ShrinkLeft(delta int) { r.SetLeftWidth(r.leftWidth - delta) }

func (r *RootLayout) ToggleRight() {
	r.rightOn = !r.rightOn
	if !r.rightOn {
		r.prevLeftWidth = r.leftWidth
	} else {
		if r.prevLeftWidth <= 0 {
			r.prevLeftWidth = r.leftWidth
		}
		r.leftWidth = r.prevLeftWidth
	}
	r.rebuild()
}

func (r *RootLayout) SetRightVisible(on bool) {
	if r.rightOn == on {
		return
	}
	r.ToggleRight()
}

func (r *RootLayout) RightVisible() bool {
	return r.rightOn
}

func (r *RootLayout) rebuild() {
	// Rebuild Main flex with current leftWidth/rightOn
	r.Main.Clear()

	if !r.rightOn {
		// left takes all space
		r.Main.AddItem(r.LeftPane, 0, 1, true)
		return
	}

	// left
	r.Main.AddItem(r.LeftPane, r.leftWidth, 0, true)

	r.Main.AddItem(r.RightPane, 0, 1, false)
}

func (r *RootLayout) EnableBorders(enabled bool) {
	r.LeftPane.SetBorder(enabled)
	r.RightPane.SetBorder(enabled)
}

func (r *RootLayout) ShowStatusBar(show bool) {
	if r.statusOn == show {
		return
	}
	r.statusOn = show
	if show {
		r.Root.AddItem(r.Status, 1, 0, false)
	} else {
		r.Root.RemoveItem(r.Status)
	}
}
