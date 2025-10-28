package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"surge-ide/internal/config"
	"surge-ide/internal/gitstatus"
	"surge-ide/internal/input"
	"surge-ide/internal/logging"
	"surge-ide/internal/ui"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// App wires tview.Application, layout and input routing.
type App struct {
	tv                  *tview.Application
	pages               *tview.Pages
	layout              *ui.RootLayout
	tree                *ui.FileTree
	editor              *ui.EditorView
	settings            *ui.SettingsScreen
	router              *input.Router
	logger              logging.Logger
	cfg                 *config.Config
	cfgPath             string
	statusFlash         time.Duration
	createFileDialog    *ui.InputDialog
	createFolderDialog  *ui.InputDialog
	renameDialog        *ui.InputDialog
	deleteDialog        *ui.ConfirmDialog
	renameTargetPath    string
	renameTargetIsDir   bool
	deleteTargetPath    string
	deleteTargetIsDir   bool
	overlayActive       bool
	overlayPrevFocus    tview.Primitive
	overlayPrevFocusID  input.FocusID
	overlayPage         string
	overlayPrevPage     string
	refreshTicker       *time.Ticker
	refreshStop         chan struct{}
	treeRefreshInterval time.Duration
	gitRoot             string
	gitEnabled          bool
}

const (
	pageMain         = "main"
	pageSettings     = "settings"
	pageCreateFile   = "create_file"
	pageCreateFolder = "create_folder"
	pageRename       = "rename"
	pageDelete       = "delete"
)

func NewApp(lg logging.Logger, cfg *config.Config, cfgPath string) (*App, error) {
	tv := tview.NewApplication()
	pages := tview.NewPages()

	statusFlash := time.Duration(cfg.UI.StatusFlash) * time.Millisecond
	refreshInterval := time.Duration(cfg.Layout.Refresh) * time.Millisecond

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
		tv:                  tv,
		pages:               pages,
		layout:              layout,
		tree:                tree,
		editor:              ed,
		router:              r,
		logger:              lg,
		cfg:                 cfg,
		cfgPath:             cfgPath,
		statusFlash:         statusFlash,
		treeRefreshInterval: refreshInterval,
	}

	a.createFileDialog = ui.NewInputDialog(" New File ", "File name", "Create")
	a.createFolderDialog = ui.NewInputDialog(" New Folder ", "Folder name", "Create")
	a.renameDialog = ui.NewInputDialog(" Rename ", "New name", "Rename")
	a.deleteDialog = ui.NewConfirmDialog(" Delete ", "Delete", "Cancel")

	// Git integration setup.
	a.tree.SetGitOptions(false, cfg.Git.Icons)
	if cfg.Git.Enabled {
		if root, err := gitstatus.DetectRoot(cwd); err == nil {
			a.gitRoot = root
			a.gitEnabled = true
			a.tree.SetGitOptions(true, cfg.Git.Icons)
			a.updateGitStatus()
		}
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
		a.layout.SetStatusWithTimeout("[green]Opened: "+path, a.statusFlash)
	}
	tree.OnCreateFile = func(targetDir string) {
		a.showCreateFileDialog(targetDir)
	}
	tree.OnCreateFolder = func(targetDir string) {
		a.showCreateFolderDialog(targetDir)
	}
	tree.OnRename = func(path string, isDir bool) {
		a.showRenameDialog(path, isDir)
	}
	tree.OnDelete = func(path string, isDir bool) {
		a.showDeleteDialog(path, isDir)
	}

	// Register local handlers.
	r.Local[input.FocusTree] = tree
	r.Local[input.FocusEditor] = ed

	// Global commands (quit/focus switching).
	r.OnCommand = func(cmd string) {
		switch cmd {
		case "quit":
			a.stopTreeAutoRefresh()
			a.tv.Stop()
		case "focus_tree":
			a.router.Focused = input.FocusTree
			a.tv.SetFocus(tree.View)
			a.layout.SetStatusWithTimeout("[white]Focus → Tree", a.statusFlash)
		case "focus_editor":
			if !a.layout.RightVisible() {
				a.layout.ToggleRight()
			}
			a.router.Focused = input.FocusEditor
			a.tv.SetFocus(ed.FocusTarget())
			a.layout.SetStatusWithTimeout("[white]Focus → Editor", a.statusFlash)
		case "toggle_right":
			a.layout.ToggleRight()
			a.layout.SetStatusWithTimeout("[white]Toggle editor pane", a.statusFlash)
		case "left_shrink":
			a.layout.ShrinkLeft(2)
		case "left_grow":
			a.layout.GrowLeft(2)
		case "refresh_tree":
			a.manualRefreshTree()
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

	pages.AddPage(pageMain, layout.Primitive(), true, true)
	pages.AddPage(pageSettings, settings.Primitive(), true, false)
	pages.AddPage(pageCreateFile, a.createFileDialog.Primitive(), true, false)
	pages.AddPage(pageCreateFolder, a.createFolderDialog.Primitive(), true, false)
	pages.AddPage(pageRename, a.renameDialog.Primitive(), true, false)
	pages.AddPage(pageDelete, a.deleteDialog.Primitive(), true, false)

	a.startTreeAutoRefresh()

	return a, nil
}

// Run mounts the layout and starts the event loop.
func (a *App) Run() error {
	defer a.stopTreeAutoRefresh()
	a.router.Focused = input.FocusTree
	a.pages.SwitchToPage(pageMain)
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
	a.gitEnabled = cfg.Git.Enabled && a.gitRoot != ""
	a.tree.SetGitOptions(a.gitEnabled, cfg.Git.Icons)
	a.updateGitStatus()
	a.stopTreeAutoRefresh()
	a.treeRefreshInterval = time.Duration(cfg.Layout.Refresh) * time.Millisecond
	a.startTreeAutoRefresh()
}

func (a *App) showSettings() {
	a.settings.Update(a.cfg)
	a.pages.SwitchToPage(pageSettings)
	a.tv.SetFocus(a.settings.FocusTarget())
}

func (a *App) showMainLayout() {
	a.pages.SwitchToPage(pageMain)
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

func (a *App) showCreateFileDialog(baseDir string) {
	dlg := a.createFileDialog
	dlg.SetText("")
	dlg.SetLabel("File name")
	dlg.SetDoneFunc(func(name string) {
		fullPath, err := a.createFilesystemEntry(baseDir, name, false)
		if err != nil {
			a.layout.SetStatusWithTimeout("[red]"+err.Error(), 4*time.Second)
			return
		}
		a.layout.SetStatusWithTimeout("[green]File created: "+fullPath, a.statusFlash)
		a.hideDialog(pageCreateFile)
	})
	dlg.SetCancelFunc(func() {
		a.hideDialog(pageCreateFile)
	})
	a.showDialog(pageCreateFile, dlg.FocusTarget())
}

func (a *App) showCreateFolderDialog(baseDir string) {
	dlg := a.createFolderDialog
	dlg.SetText("")
	dlg.SetLabel("Folder name")
	dlg.SetDoneFunc(func(name string) {
		fullPath, err := a.createFilesystemEntry(baseDir, name, true)
		if err != nil {
			a.layout.SetStatusWithTimeout("[red]"+err.Error(), 4*time.Second)
			return
		}
		a.layout.SetStatusWithTimeout("[green]Folder created: "+fullPath, a.statusFlash)
		a.hideDialog(pageCreateFolder)
	})
	dlg.SetCancelFunc(func() {
		a.hideDialog(pageCreateFolder)
	})
	a.showDialog(pageCreateFolder, dlg.FocusTarget())
}

func (a *App) showRenameDialog(path string, isDir bool) {
	base := filepath.Base(path)
	dlg := a.renameDialog
	dlg.SetText(base)
	dlg.SetLabel("New name")
	a.renameTargetPath = path
	a.renameTargetIsDir = isDir
	dlg.SetDoneFunc(func(name string) {
		newPath, err := a.renameEntry(a.renameTargetPath, name)
		if err != nil {
			a.layout.SetStatusWithTimeout("[red]"+err.Error(), 4*time.Second)
			return
		}
		if newPath != "" {
			a.layout.SetStatusWithTimeout("[green]Renamed: "+newPath, a.statusFlash)
		} else {
			a.layout.SetStatusWithTimeout("[yellow]Name unchanged", 3*time.Second)
		}
		a.hideDialog(pageRename)
	})
	dlg.SetCancelFunc(func() {
		a.hideDialog(pageRename)
	})
	a.showDialog(pageRename, dlg.FocusTarget())
}

func (a *App) showDeleteDialog(path string, isDir bool) {
	base := filepath.Base(path)
	label := "file"
	if isDir {
		label = "folder"
	}
	a.deleteTargetPath = path
	a.deleteTargetIsDir = isDir
	a.deleteDialog.SetText(fmt.Sprintf("Delete %s %q?", label, base))
	a.deleteDialog.SetResultFunc(func(confirm bool) {
		if !confirm {
			a.hideDialog(pageDelete)
			return
		}
		if err := a.deleteEntry(a.deleteTargetPath, a.deleteTargetIsDir); err != nil {
			a.layout.SetStatusWithTimeout("[red]"+err.Error(), 4*time.Second)
			return
		}
		typeName := "File"
		if a.deleteTargetIsDir {
			typeName = "Folder"
		}
		a.layout.SetStatusWithTimeout(fmt.Sprintf("[green]%s deleted: %s", typeName, a.deleteTargetPath), a.statusFlash)
		a.hideDialog(pageDelete)
	})
	a.showDialog(pageDelete, a.deleteDialog.FocusTarget())
}

func (a *App) showDialog(pageName string, focus tview.Primitive) {
	a.overlayPrevFocus = a.tv.GetFocus()
	a.overlayPrevFocusID = a.router.Focused
	a.overlayPage = pageName
	if front, _ := a.pages.GetFrontPage(); front != "" {
		a.overlayPrevPage = front
	} else {
		a.overlayPrevPage = pageMain
	}
	a.overlayActive = true
	a.router.Focused = input.FocusDialog
	a.pages.ShowPage(pageName)
	a.tv.SetFocus(focus)
}

func (a *App) hideDialog(pageName string) {
	a.pages.HidePage(pageName)
	if a.overlayActive && a.overlayPage == pageName {
		targetFocus := a.overlayPrevFocus
		targetFocusID := a.overlayPrevFocusID
		if targetFocusID == "" {
			targetFocusID = input.FocusTree
		}
		if targetFocus == nil {
			switch targetFocusID {
			case input.FocusEditor:
				targetFocus = a.editor.FocusTarget()
			default:
				targetFocusID = input.FocusTree
				targetFocus = a.tree.View
			}
		}
		a.router.Focused = targetFocusID
		a.tv.SetFocus(targetFocus)
		a.overlayActive = false
		a.overlayPrevFocus = nil
		a.overlayPrevFocusID = ""
	} else {
		a.overlayActive = false
		a.overlayPrevFocus = nil
		a.overlayPrevFocusID = ""
		a.router.Focused = input.FocusTree
		a.tv.SetFocus(a.tree.View)
	}
	a.overlayPage = ""
	switchTo := a.overlayPrevPage
	if switchTo == "" {
		switchTo = pageMain
	}
	a.pages.SwitchToPage(switchTo)
	a.overlayPrevPage = ""
}

func (a *App) createFilesystemEntry(baseDir, name string, asDir bool) (string, error) {
	clean, err := a.validateEntryName(name)
	if err != nil {
		return "", err
	}

	fullPath := filepath.Join(baseDir, clean)
	if info, err := os.Stat(fullPath); err == nil {
		if info.IsDir() {
			return "", fmt.Errorf("directory %q already exists", fullPath)
		}
		return "", fmt.Errorf("file %q already exists", fullPath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}

	if asDir {
		if err := os.Mkdir(fullPath, 0o755); err != nil {
			return "", err
		}
	} else {
		file, err := os.OpenFile(fullPath, os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return "", err
		}
		defer file.Close()
	}

	a.tree.Refresh()
	a.tree.SelectPath(fullPath)
	a.updateGitStatus()
	return fullPath, nil
}

func (a *App) collectGitStatus() map[string]gitstatus.State {
	if !a.gitEnabled || a.gitRoot == "" {
		return nil
	}
	st, err := gitstatus.Collect(a.gitRoot)
	if err != nil {
		a.logger.WithError(err).Debug("git status failed")
		return nil
	}
	return st
}

func (a *App) updateGitStatus() {
	if !a.gitEnabled {
		a.tree.SetGitStatus(nil)
		return
	}
	if st := a.collectGitStatus(); st != nil {
		a.tree.SetGitStatus(st)
	}
}

func (a *App) queueTreeRefresh(status string) {
	if a.tv == nil || a.tree == nil {
		return
	}
	git := a.collectGitStatus()
	a.tv.QueueUpdateDraw(func() {
		if git != nil {
			a.tree.SetGitStatus(git)
		}
		a.tree.Refresh()
		if status != "" {
			a.layout.SetStatusWithTimeout(status, a.statusFlash)
		}
		if a.router.Focused == input.FocusTree {
			a.tv.SetFocus(a.tree.View)
		}
	})
}

func (a *App) manualRefreshTree() {
	if a.tree == nil {
		return
	}
	if git := a.collectGitStatus(); git != nil {
		a.tree.SetGitStatus(git)
	}
	a.tree.Refresh()
	if a.router.Focused == input.FocusTree {
		a.tv.SetFocus(a.tree.View)
	}
	a.layout.SetStatusWithTimeout("[white]Tree refreshed", a.statusFlash)
}

func (a *App) startTreeAutoRefresh() {
	if a.treeRefreshInterval <= 0 || a.refreshTicker != nil {
		return
	}
	a.refreshTicker = time.NewTicker(a.treeRefreshInterval)
	a.refreshStop = make(chan struct{})
	go func() {
		for {
			select {
			case <-a.refreshTicker.C:
				a.queueTreeRefresh("")
			case <-a.refreshStop:
				return
			}
		}
	}()
}

func (a *App) stopTreeAutoRefresh() {
	if a.refreshTicker != nil {
		a.refreshTicker.Stop()
		a.refreshTicker = nil
	}
	if a.refreshStop != nil {
		close(a.refreshStop)
		a.refreshStop = nil
	}
}

func (a *App) renameEntry(oldPath, newName string) (string, error) {
	clean, err := a.validateEntryName(newName)
	if err != nil {
		return "", err
	}

	dir := filepath.Dir(oldPath)
	newPath := filepath.Join(dir, clean)
	if filepath.Clean(newPath) == filepath.Clean(oldPath) {
		a.tree.Refresh()
		a.tree.SelectPath(newPath)
		a.updateGitStatus()
		return "", nil
	}

	if info, err := os.Stat(newPath); err == nil {
		if info.IsDir() {
			return "", fmt.Errorf("directory %q already exists", newPath)
		}
		return "", fmt.Errorf("file %q already exists", newPath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}

	if err := os.Rename(oldPath, newPath); err != nil {
		return "", err
	}

	a.tree.Refresh()
	a.tree.SelectPath(newPath)
	a.updateGitStatus()
	return newPath, nil
}

func (a *App) deleteEntry(path string, isDir bool) error {
	var err error
	if isDir {
		err = os.RemoveAll(path)
	} else {
		err = os.Remove(path)
	}
	if err != nil {
		return err
	}

	a.tree.Refresh()
	a.tree.SelectPath(filepath.Dir(path))
	a.updateGitStatus()
	return nil
}

func (a *App) validateEntryName(name string) (string, error) {
	clean := strings.TrimSpace(name)
	if clean == "" {
		return "", errors.New("name cannot be empty")
	}
	if clean == "." || clean == ".." {
		return "", fmt.Errorf("name %q is reserved", clean)
	}
	if strings.ContainsRune(clean, os.PathSeparator) {
		return "", fmt.Errorf("name cannot contain %q", string(os.PathSeparator))
	}
	if os.PathSeparator != '/' && strings.ContainsRune(clean, '/') {
		return "", fmt.Errorf("name cannot contain '/'")
	}
	return clean, nil
}
