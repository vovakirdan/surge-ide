package app

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"surge-ide/internal/config"
	"surge-ide/internal/input"
	"surge-ide/internal/logging"
	"surge-ide/internal/ui"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// App wires tview.Application, layout and input routing.
type App struct {
	tv       *tview.Application
	pages    *tview.Pages
	layout   *ui.RootLayout
	tree     *ui.FileTree
	editor   *ui.EditorView
	settings *ui.SettingsScreen
	router   *input.Router
	logger   logging.Logger
	cfg      *config.Config
	cfgPath  string
}

func NewApp(lg logging.Logger, cfg *config.Config, cfgPath string) (*App, error) {
	tv := tview.NewApplication()
	pages := tview.NewPages()

	statusFlash := time.Duration(cfg.UI.StatusFlash) * time.Millisecond

	// Left: file tree rooted at current working directory.
	cwd, _ := os.Getwd()
	tree := ui.NewFileTree(cwd, cfg)

	// Extract only the last folder name from cwd for title
	lastFolder := cwd
	if base := filepath.Base(cwd); base != "." && base != "/" && base != "" {
		lastFolder = base
	}

	// Right: editor placeholder.
	ed := NewEditor()

	layout := ui.NewRootLayout(wrapLeft(tree), ed.Primitive(), fmt.Sprintf(" %s ", lastFolder), " Editor ", cfg)
	layout.SetApplication(tv)

	r := input.NewRouter()
	a := &App{
		tv:      tv,
		pages:   pages,
		layout:  layout,
		tree:    tree,
		editor:  ed,
		router:  r,
		logger:  lg,
		cfg:     cfg,
		cfgPath: cfgPath,
	}

	ed.SetStatusHandler(func(msg string, d time.Duration) {
		a.layout.SetStatusWithTimeout(msg, d)
	})

	settings := ui.NewSettingsScreen(cfg, a.applySettings)
	settings.SetOnClose(func() {
		a.showMainLayout()
	})
	a.settings = settings

	// Wire open from tree → (later) open buffer in editor; for now just status.
	tree.OnOpen = func(path string, isDir bool) {
		if err := a.editor.OpenFile(path); err != nil {
			a.layout.SetStatusWithTimeout("[red]"+err.Error(), 4*time.Second)
			return
		}
		if !a.layout.RightVisible() {
			a.layout.ToggleRight()
		}
		if a.router.Focused != input.FocusEditor {
			a.router.Focused = input.FocusEditor
		}
		a.tv.SetFocus(a.editor.FocusTarget())
		a.layout.SetStatusWithTimeout("[green]Opened: "+path, statusFlash)
	}

	// Register local handlers.
	r.Local[input.FocusTree] = tree
	r.Local[input.FocusEditor] = ed

	// Global commands (quit/focus switching).
	r.OnCommand = func(cmd string) {
		switch cmd {
		case "quit":
			a.tv.Stop()
		case "focus_tree":
			a.router.Focused = input.FocusTree
			a.tv.SetFocus(tree.View)
			a.layout.SetStatusWithTimeout("[white]Focus → Tree", statusFlash)
		case "focus_editor":
			if !a.layout.RightVisible() {
				a.layout.ToggleRight()
			}
			a.router.Focused = input.FocusEditor
			a.tv.SetFocus(ed.FocusTarget())
			a.layout.SetStatusWithTimeout("[white]Focus → Editor", statusFlash)
		case "toggle_right":
			a.layout.ToggleRight()
			a.layout.SetStatusWithTimeout("[white]Toggle editor pane", statusFlash)
		case "left_shrink":
			a.layout.ShrinkLeft(2)
		case "left_grow":
			a.layout.GrowLeft(2)
		case "toggle_hidden":
			a.toggleShowHidden()
		case "open_settings":
			a.showSettings()
		}
	}

	// Global input capture (first).
	tv.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		return r.GlobalCapture(ev)
	})

	// Local capture on the focused primitive (second).
	// We attach the same hook to both panes; only the focused one will act.
	tree.View.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey { return r.LocalCapture(ev) })
	if root, ok := ed.Primitive().(*tview.Flex); ok {
		root.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey { return r.LocalCapture(ev) })
	}
	if ta, ok := ed.FocusTarget().(*tview.TextArea); ok {
		ta.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey { return r.LocalCapture(ev) })
	}

	pages.AddPage("main", layout.Primitive(), true, true)
	pages.AddPage("settings", settings.Primitive(), true, false)

	return a, nil
}

// Run mounts the layout and starts the event loop.
func (a *App) Run() error {
	a.router.Focused = input.FocusTree
	a.pages.SwitchToPage("main")
	a.tv.SetRoot(a.pages, true)
	a.tv.SetFocus(a.tree.View)
	a.logger.Info("Application started successfully")
	return a.tv.Run()
}

// ----- helpers for step 1 -----

// wrapLeft packs the tree into a Flex to match RootLayout expectations.
func wrapLeft(tree *ui.FileTree) *tview.Flex {
	return tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(tree.View, 0, 1, true)
}

func NewEditor() *ui.EditorView {
	return ui.NewEditorView()
}

func (a *App) applySettings(cfg *config.Config) {
	if cfg == nil {
		return
	}
	*a.cfg = *cfg

	if err := config.Save(a.cfgPath, a.cfg); err != nil {
		a.logger.WithError(err).Error("failed to save config")
		a.layout.SetStatusWithTimeout("[red]Failed to save settings", 4*time.Second)
	} else {
		a.layout.SetStatusWithTimeout("[green]Settings applied", 3*time.Second)
	}

	a.layout.ApplyConfig(cfg)
	a.tree.ApplyConfig(cfg)
}

func (a *App) showSettings() {
	a.settings.Update(a.cfg)
	a.pages.SwitchToPage("settings")
	a.tv.SetFocus(a.settings.FocusTarget())
}

func (a *App) showMainLayout() {
	a.pages.SwitchToPage("main")
	a.router.Focused = input.FocusTree
	a.tv.SetFocus(a.tree.View)
}

func (a *App) toggleShowHidden() {
	newState := !a.cfg.UI.ShowHidden
	a.cfg.UI.ShowHidden = newState
	a.tree.SetShowHidden(newState)

	if err := config.Save(a.cfgPath, a.cfg); err != nil {
		a.logger.WithError(err).Error("failed to save config")
		a.layout.SetStatusWithTimeout("[red]Failed to save setting: show hidden", 4*time.Second)
		return
	}
}
