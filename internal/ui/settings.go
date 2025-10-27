package ui

import (
    "fmt"

    "github.com/rivo/tview"
    "surge-ide/internal/config"
)

// SettingsScreen: simple form that edits a subset of Config.
// Later: validation, save-to-file, hot-apply.
type SettingsScreen struct {
    form *tview.Form
    cfg  *config.Config
    onApply func(*config.Config) // callback (App applies and persists)
    root *tview.Flex
}

func NewSettingsScreen(cfg *config.Config, onApply func(*config.Config)) *SettingsScreen {
    s := &SettingsScreen{
        form: tview.NewForm(),
        cfg: cfg,
        onApply: onApply,
        root: tview.NewFlex().SetDirection(tview.FlexRow),
    }
    s.form.
        AddInputField("Theme", cfg.UI.Theme, 20, nil, func(text string){ s.cfg.UI.Theme = text }).
        AddCheckbox("Show Status", cfg.UI.ShowStatus, func(b bool){ s.cfg.UI.ShowStatus = b }).
        AddInputField("Left Width", fmt.Sprintf("%d", cfg.Layout.LeftWidth), 6, nil,
            func(text string){ /* TODO: parse to int; update s.cfg.Layout.LeftWidth */ }).
        AddCheckbox("Borders", cfg.Layout.Borders, func(b bool){ s.cfg.Layout.Borders = b }).
        AddCheckbox("Editor Visible", cfg.Layout.RightOn, func(b bool){ s.cfg.Layout.RightOn = b }).
        AddButton("Apply", func(){
            if s.onApply != nil { s.onApply(s.cfg) }
        }).
        AddButton("Close", func(){ /* App switches screen away */ })

    s.form.SetBorder(true).SetTitle(" Settings ")
    s.root.AddItem(s.form, 0, 1, true)
    return s
}

func (s *SettingsScreen) Primitive() tview.Primitive { return s.root }
