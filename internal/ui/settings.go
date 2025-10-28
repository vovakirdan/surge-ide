package ui

import (
	"fmt"
	"slices"
	"strconv"

	"surge-ide/internal/config"

	"github.com/rivo/tview"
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
	s.form.Clear(true)

	themeIndex := slices.Index(config.Themes, s.cfg.UI.Theme)
	if themeIndex < 0 && len(config.Themes) > 0 {
		themeIndex = 0
		s.cfg.UI.Theme = config.Themes[0]
	}

	themeInput := tview.NewDropDown().
		SetLabel("Theme").
		SetOptions(config.Themes, nil).
		SetFieldWidth(20).
		SetCurrentOption(themeIndex).
		SetSelectedFunc(func(text string, index int) {
			s.cfg.UI.Theme = text
		})

	directoryIconsKeys := config.GetDirectoryIconsKeys()
	dirIdx := slices.Index(directoryIconsKeys, s.cfg.UI.DirectoryIcons)
	if dirIdx < 0 && len(directoryIconsKeys) > 0 {
		dirIdx = 0
		s.cfg.UI.DirectoryIcons = directoryIconsKeys[0]
	}

	directoryIconsInput := tview.NewDropDown().
		SetLabel("Directory Icons").
		SetOptions(directoryIconsKeys, nil).
		SetFieldWidth(20).
		SetCurrentOption(dirIdx).
		SetSelectedFunc(func(text string, index int) {
			s.cfg.UI.DirectoryIcons = text
		})

	showStatus := tview.NewCheckbox().
		SetLabel("Show Status").
		SetChecked(s.cfg.UI.ShowStatus).
		SetChangedFunc(func(checked bool) {
			s.cfg.UI.ShowStatus = checked
		})

	showHidden := tview.NewCheckbox().
		SetLabel("Show Hidden").
		SetChecked(s.cfg.UI.ShowHidden).
		SetChangedFunc(func(checked bool) {
			s.cfg.UI.ShowHidden = checked
		})

	gitEnabled := tview.NewCheckbox().
		SetLabel("Git Indicators").
		SetChecked(s.cfg.Git.Enabled).
		SetChangedFunc(func(checked bool) {
			s.cfg.Git.Enabled = checked
		})

	gitAdded := tview.NewInputField().
		SetLabel("Git Added Icon").
		SetText(s.cfg.Git.Icons.Added).
		SetFieldWidth(12).
		SetChangedFunc(func(text string) {
			s.cfg.Git.Icons.Added = text
		})

	gitModified := tview.NewInputField().
		SetLabel("Git Modified Icon").
		SetText(s.cfg.Git.Icons.Modified).
		SetFieldWidth(12).
		SetChangedFunc(func(text string) {
			s.cfg.Git.Icons.Modified = text
		})

	leftWidth := tview.NewInputField().
		SetLabel("Left Width").
		SetText(fmt.Sprintf("%d", s.cfg.Layout.LeftWidth)).
		SetFieldWidth(6).
		SetAcceptanceFunc(tview.InputFieldInteger).
		SetChangedFunc(func(text string) {
			v, err := strconv.Atoi(text)
			if err != nil {
				s.setStatus("[red]Left width must be a number")
				return
			}
			s.cfg.Layout.LeftWidth = v
		})

	refresh := tview.NewInputField().
		SetLabel("Refresh").
		SetText(fmt.Sprintf("%d", s.cfg.Layout.Refresh)).
		SetFieldWidth(6).
		SetAcceptanceFunc(tview.InputFieldInteger).
		SetChangedFunc(func(text string) {
			v, err := strconv.Atoi(text)
			if err != nil {
				s.setStatus("[red]Refresh must be a number")
				return
			}
			s.cfg.Layout.Refresh = v
		})

	editorVisible := tview.NewCheckbox().
		SetLabel("Editor Visible").
		SetChecked(s.cfg.Layout.RightOn).
		SetChangedFunc(func(checked bool) {
			s.cfg.Layout.RightOn = checked
		})

	// todo: add keybindings

	s.form.AddFormItem(themeInput)
	s.form.AddFormItem(directoryIconsInput)
	s.form.AddFormItem(showStatus)
	s.form.AddFormItem(showHidden)
	s.form.AddFormItem(gitEnabled)
	s.form.AddFormItem(gitAdded)
	s.form.AddFormItem(gitModified)
	s.form.AddFormItem(leftWidth)
	s.form.AddFormItem(editorVisible)
	s.form.AddFormItem(refresh)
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
