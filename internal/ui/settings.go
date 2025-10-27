package ui

import (
	"fmt"
	"strconv"

	"github.com/rivo/tview"
	"surge-ide/internal/config"
)

// SettingsScreen presents a simple form for editing a subset of Config.
// The caller is responsible for handling Apply/Close callbacks.
type SettingsScreen struct {
	form    *tview.Form
	root    *tview.Flex
	status  *tview.TextView
	cfg     *config.Config
	onApply func(*config.Config)
	onClose func()
}

func cloneConfig(cfg *config.Config) *config.Config {
	if cfg == nil {
		return nil
	}
	c := *cfg
	return &c
}

func NewSettingsScreen(cfg *config.Config, onApply func(*config.Config)) *SettingsScreen {
	s := &SettingsScreen{
		form:    tview.NewForm(),
		root:    tview.NewFlex().SetDirection(tview.FlexRow),
		status:  tview.NewTextView().SetDynamicColors(true),
		cfg:     cloneConfig(cfg),
		onApply: onApply,
	}
	s.build()
	s.root.AddItem(s.form, 0, 1, true)
	s.root.AddItem(s.status, 1, 0, false)
	s.setStatus("[gray]Enter: apply field • Tab: move • Esc: close")
	return s
}

func (s *SettingsScreen) build() {
	s.form.Clear(false)

	themeInput := tview.NewInputField().
		SetLabel("Theme").
		SetText(s.cfg.UI.Theme).
		SetFieldWidth(20).
		SetChangedFunc(func(text string) {
			s.cfg.UI.Theme = text
		})

	showStatus := tview.NewCheckbox().
		SetLabel("Show Status").
		SetChecked(s.cfg.UI.ShowStatus).
		SetChangedFunc(func(checked bool) {
			s.cfg.UI.ShowStatus = checked
		})

	leftWidth := tview.NewInputField().
		SetLabel("Left Width").
		SetText(fmt.Sprintf("%d", s.cfg.Layout.LeftWidth)).
		SetFieldWidth(6)
	leftWidth.SetAcceptanceFunc(func(text string, lastChar rune) bool {
		if lastChar == 0 {
			return true
		}
		if lastChar < '0' || lastChar > '9' {
			return false
		}
		return true
	})
	leftWidth.SetChangedFunc(func(text string) {
		if text == "" {
			s.cfg.Layout.LeftWidth = 0
			return
		}
		v, err := strconv.Atoi(text)
		if err != nil {
			s.setStatus("[red]Left width must be a number")
			return
		}
		s.cfg.Layout.LeftWidth = v
	})
	borders := tview.NewCheckbox().
		SetLabel("Borders").
		SetChecked(s.cfg.Layout.Borders).
		SetChangedFunc(func(checked bool) {
			s.cfg.Layout.Borders = checked
		})

	editorVisible := tview.NewCheckbox().
		SetLabel("Editor Visible").
		SetChecked(s.cfg.Layout.RightOn).
		SetChangedFunc(func(checked bool) {
			s.cfg.Layout.RightOn = checked
		})

	s.form.AddFormItem(themeInput)
	s.form.AddFormItem(showStatus)
	s.form.AddFormItem(leftWidth)
	s.form.AddFormItem(borders)
	s.form.AddFormItem(editorVisible)
	s.form.AddButton("Apply", func() {
		if s.onApply != nil {
			s.onApply(cloneConfig(s.cfg))
			s.setStatus("[green]Settings applied")
		}
	})
	s.form.AddButton("Close", func() {
		if s.onClose != nil {
			s.onClose()
		}
	})

	s.form.SetBorder(true).SetTitle(" Settings ")
	s.form.SetButtonsAlign(tview.AlignRight)
	s.form.SetCancelFunc(func() {
		if s.onClose != nil {
			s.onClose()
		}
	})
}

func (s *SettingsScreen) setStatus(msg string) {
	s.status.SetText(msg)
}

// Update refreshes the form values from the provided config.
func (s *SettingsScreen) Update(cfg *config.Config) {
	s.cfg = cloneConfig(cfg)
	s.build()
	s.setStatus("[gray]Enter: apply field • Tab: move • Esc: close")
}

func (s *SettingsScreen) SetOnClose(fn func()) {
	s.onClose = fn
}

func (s *SettingsScreen) Primitive() tview.Primitive { return s.root }

func (s *SettingsScreen) FocusTarget() tview.Primitive { return s.form }
