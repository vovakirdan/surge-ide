package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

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
	View      *tview.TreeView
	Root      *tview.TreeNode
	OnOpen    func(path string, isDir bool) // called on Enter on a node
	Icons     IconSet
	Style     LabelStyle
	ShowLines bool
}

func (ft *FileTree) ApplyOptions() {
	ft.View.SetGraphics(ft.ShowLines)
}

// Renders node text with icon + color, based on type/expanded state.
func (ft *FileTree) renderNodeText(name string, fullPath string, isDir bool, expanded bool) string {
	switch {
	case isDir && expanded:
		return tview.Escape(fmt.Sprintf("%s %s", ft.Icons.DirOpen, name))
	case isDir:
		return tview.Escape(fmt.Sprintf("%s %s", ft.Icons.DirClosed, name))
	}
	return tview.Escape(fmt.Sprintf("%s %s", ft.Icons.File, name))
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
		ShowLines: true,
	}
	ft.ApplyOptions()

	// Initial populate.
	ft.populate(rootNode)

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

// Ensure it satisfies the interface at compile time (optional).
var _ input.LocalHandler = (*FileTree)(nil)
