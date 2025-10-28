package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"surge-ide/internal/config"
	"surge-ide/internal/input"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type IconSet struct {
	DirClosed string
	DirOpen   string
	File      string
}

type LabelStyle struct {
	DirColor  tcell.Color
	FileColor tcell.Color
}

// FileTree is a thin wrapper around tview.TreeView with lazy expand.
// It implements input.LocalHandler for local key processing.
type FileTree struct {
	View       *tview.TreeView
	Root       *tview.TreeNode
	OnOpen     func(path string, isDir bool) // called on Enter on a node
	Icons      IconSet
	Style      LabelStyle
	ShowLines  bool
	ShowHidden bool
}

func (ft *FileTree) ApplyOptions() {
	ft.View.SetGraphics(ft.ShowLines)
}

// Renders node text with icon + color, based on type/expanded state.
func (ft *FileTree) renderNodeText(name string, fullPath string, isDir bool, expanded bool) string {
	decorate := func(icon string) string {
		if icon == "" {
			return name
		}
		return fmt.Sprintf("%s %s", icon, name)
	}

	switch {
	case isDir && expanded:
		return tview.Escape(decorate(ft.Icons.DirOpen))
	case isDir:
		return tview.Escape(decorate(ft.Icons.DirClosed))
	}
	return tview.Escape(decorate(ft.Icons.File))
}

func NewFileTree(startDir string, cfg *config.Config) *FileTree {
	// Показываем только имя директории в заголовке, а не полный путь
	rootName := filepath.Base(startDir)
	rootNode := tview.NewTreeNode(rootName).SetReference(startDir).SetExpanded(true)
	tv := tview.NewTreeView().SetRoot(rootNode).SetCurrentNode(rootNode)

	ft := &FileTree{
		View: tv,
		Root: rootNode,
		Icons: IconSet{
			DirClosed: config.DirectoryIcons[cfg.UI.DirectoryIcons]["dirClosed"],
			DirOpen:   config.DirectoryIcons[cfg.UI.DirectoryIcons]["dirOpen"],
			File:      config.DirectoryIcons[cfg.UI.DirectoryIcons]["file"],
		},
		Style: LabelStyle{
			DirColor:  tcell.ColorLightBlue,
			FileColor: tcell.ColorWhite,
		},
		ShowLines:  true,
		ShowHidden: cfg.UI.ShowHidden,
	}
	ft.ApplyOptions()

	// Initial populate.
	ft.populate(rootNode)
	ft.updateIconsForNode(rootNode)

	// Mouse is optional; keyboard first. Local input capture set later by App.
	tv.SetSelectedFunc(func(n *tview.TreeNode) {
		ref := n.GetReference()
		if ref == nil {
			return
		}
		path := ref.(string)
		info, err := os.Stat(path)
		if err != nil {
			return
		}
		if info.IsDir() {
			if n.IsExpanded() {
				// collapse
				n.SetExpanded(false)
				name := filepath.Base(path)
				n.SetText(ft.renderNodeText(name, path, true, false))
				return
			}
			// expand: populate FIRST, then expand (fixes “first click does nothing”)
			if len(n.GetChildren()) == 0 {
				ft.populate(n)
			}
			n.SetExpanded(true)
			name := filepath.Base(path)
			n.SetText(ft.renderNodeText(name, path, true, true))
			return
		}

		// file
		if ft.OnOpen != nil {
			ft.OnOpen(path, false)
		}
	})

	return ft
}

func (ft *FileTree) updateIconsForNode(node *tview.TreeNode) {
	if node == nil {
		return
	}
	ref := node.GetReference()
	path, ok := ref.(string)
	if !ok || path == "" {
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		return
	}
	name := filepath.Base(path)
	node.SetText(ft.renderNodeText(name, path, info.IsDir(), node.IsExpanded()))
}

func (ft *FileTree) refreshIconsRecursive(node *tview.TreeNode) {
	if node == nil {
		return
	}
	ft.updateIconsForNode(node)
	for _, child := range node.GetChildren() {
		ft.refreshIconsRecursive(child)
	}
}

// populate lists directory content once (lazy) and appends child nodes.
func (ft *FileTree) populate(parent *tview.TreeNode) {
	dirPath := parent.GetReference().(string)
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return
	}
	// Sort: dirs first, then files.
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir() != entries[j].IsDir() {
			return entries[i].IsDir()
		}
		return entries[i].Name() < entries[j].Name()
	})

	for _, e := range entries {
		if !ft.ShowHidden && strings.HasPrefix(e.Name(), ".") {
			continue
		}
		childPath := filepath.Join(dirPath, e.Name())
		isDir := e.IsDir()

		label := ft.renderNodeText(e.Name(), childPath, isDir, false)
		child := tview.NewTreeNode(label).
			SetReference(childPath).
			SetSelectable(true).
			SetExpanded(false) // start collapsed; expand explicitly on demand

		if isDir {
			child.SetColor(ft.Style.DirColor)
		} else {
			child.SetColor(ft.Style.FileColor)
		}
		parent.AddChild(child)
	}
}

// HandleKey implements input.LocalHandler.
// Here we consume only a couple of keys as an example.
func (ft *FileTree) HandleKey(ev *tcell.EventKey) bool {
	switch ev.Key() {
	case tcell.KeyEnter, tcell.KeyRune:
		if ev.Key() == tcell.KeyRune && ev.Rune() != ' ' {
			break
		}
		if cur := ft.View.GetCurrentNode(); cur != nil {
			// вызываем SelectedFunc напрямую, чтобы поведение было единым
			if sel := ft.View.GetSelectedFunc(); sel != nil {
				sel(cur)
				return true
			}
		}
		return false

	case tcell.KeyLeft:
		if cur := ft.View.GetCurrentNode(); cur != nil && cur.IsExpanded() {
			cur.SetExpanded(false)
			// обновим иконку
			if ref := cur.GetReference(); ref != nil {
				name := filepath.Base(ref.(string))
				cur.SetText(ft.renderNodeText(name, ref.(string), true, false))
			}
			return true
		}

	case tcell.KeyRight:
		if cur := ft.View.GetCurrentNode(); cur != nil {
			if !cur.IsExpanded() {
				if ref := cur.GetReference(); ref != nil {
					// populate BEFORE expand (на случай “первого клика”)
					if len(cur.GetChildren()) == 0 {
						ft.populate(cur)
					}
					cur.SetExpanded(true)
					name := filepath.Base(ref.(string))
					cur.SetText(ft.renderNodeText(name, ref.(string), true, true))
				}
			}
			return true
		}
	}
	return false
}

func (ft *FileTree) findNodeByReference(node *tview.TreeNode, path string) *tview.TreeNode {
	if node == nil {
		return nil
	}
	if ref := node.GetReference(); ref != nil {
		if p, ok := ref.(string); ok && p == path {
			return node
		}
	}
	for _, child := range node.GetChildren() {
		if found := ft.findNodeByReference(child, path); found != nil {
			return found
		}
	}
	return nil
}

func (ft *FileTree) reloadPreserveSelection() {
	if ft.Root == nil {
		return
	}
	var currentPath string
	if cur := ft.View.GetCurrentNode(); cur != nil && cur.GetReference() != nil {
		if p, ok := cur.GetReference().(string); ok {
			currentPath = p
		}
	}
	ft.Root.ClearChildren()
	ft.populate(ft.Root)
	ft.updateIconsForNode(ft.Root)
	ft.Root.SetExpanded(true)
	if currentPath != "" {
		if node := ft.findNodeByReference(ft.Root, currentPath); node != nil {
			ft.View.SetCurrentNode(node)
		} else {
			ft.View.SetCurrentNode(ft.Root)
		}
	}
}

func (ft *FileTree) SetShowHidden(show bool) {
	if ft.ShowHidden == show {
		return
	}
	ft.ShowHidden = show
	ft.reloadPreserveSelection()
}

func (ft *FileTree) ApplyConfig(cfg *config.Config) {
	if cfg == nil {
		return
	}
	iconSet, ok := config.DirectoryIcons[cfg.UI.DirectoryIcons]
	if !ok {
		return
	}
	ft.Icons = IconSet{
		DirClosed: iconSet["dirClosed"],
		DirOpen:   iconSet["dirOpen"],
		File:      iconSet["file"],
	}
	reload := ft.ShowHidden != cfg.UI.ShowHidden
	ft.ShowHidden = cfg.UI.ShowHidden
	if reload {
		ft.reloadPreserveSelection()
	} else {
		ft.refreshIconsRecursive(ft.Root)
	}
}

// Ensure it satisfies the interface at compile time (optional).
var _ input.LocalHandler = (*FileTree)(nil)
