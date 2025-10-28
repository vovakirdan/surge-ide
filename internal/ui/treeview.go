package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"surge-ide/internal/config"
	"surge-ide/internal/gitstatus"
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
	View           *tview.TreeView
	Root           *tview.TreeNode
	OnOpen         func(path string, isDir bool) // called on Enter on a node
	OnCreateFile   func(targetDir string)
	OnCreateFolder func(targetDir string)
	OnRename       func(path string, isDir bool)
	OnDelete       func(path string, isDir bool)
	Icons          IconSet
	Style          LabelStyle
	ShowLines      bool
	ShowHidden     bool
	gitEnabled     bool
	gitIcons       config.GitIcons
	gitStatus      map[string]gitstatus.State
	gitMu          sync.RWMutex
}

func (ft *FileTree) ApplyOptions() {
	ft.View.SetGraphics(ft.ShowLines)
}

// Renders node text with icon + color, based on type/expanded state.
func (ft *FileTree) renderNodeText(name string, fullPath string, isDir bool, expanded bool) string {
	parts := make([]string, 0, 3)
	indicator := ft.gitIndicator(fullPath)
	parts = append(parts, indicator)
	icon := ft.nodeIcon(isDir, expanded)
	parts = append(parts, tview.Escape(icon))
	parts = append(parts, tview.Escape(name))
	return fmt.Sprintf("%s%s %s", parts[1], parts[2], parts[0])
}

func (ft *FileTree) nodeIcon(isDir bool, expanded bool) string {
	switch {
	case isDir && expanded:
		return ft.Icons.DirOpen
	case isDir:
		return ft.Icons.DirClosed
	default:
		return ft.Icons.File
	}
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
		gitIcons:   cfg.Git.Icons,
		gitStatus:  make(map[string]gitstatus.State),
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

	case tcell.KeyCtrlH:
		ft.SetShowHidden(!ft.ShowHidden)
		return true
	case tcell.KeyDelete:
		return ft.handleDelete()
	}

	if ev.Key() == tcell.KeyRune {
		switch ev.Rune() {
		case 'n':
			return ft.handleCreateCommand(false)
		case 'N':
			return ft.handleCreateCommand(true)
		case 'r', 'R':
			return ft.handleRename()
		case 'd', 'D':
			return ft.handleDelete()
		default:
			return false
		}
	}

	return false
}

func (ft *FileTree) handleCreateCommand(makeDir bool) bool {
	targetDir := ft.currentDirForNewItem()
	if targetDir == "" {
		return true
	}
	if makeDir {
		if ft.OnCreateFolder != nil {
			ft.OnCreateFolder(targetDir)
		}
		return true
	}
	if ft.OnCreateFile != nil {
		ft.OnCreateFile(targetDir)
	}
	return true
}

func (ft *FileTree) handleRename() bool {
	path, isDir, ok := ft.currentSelection()
	if !ok || ft.isRoot(path) {
		return true
	}
	if ft.OnRename != nil {
		ft.OnRename(path, isDir)
	}
	return true
}

func (ft *FileTree) handleDelete() bool {
	path, isDir, ok := ft.currentSelection()
	if !ok || ft.isRoot(path) {
		return true
	}
	if ft.OnDelete != nil {
		ft.OnDelete(path, isDir)
	}
	return true
}

func (ft *FileTree) currentDirForNewItem() string {
	cur := ft.View.GetCurrentNode()
	if cur == nil {
		return ""
	}
	ref := cur.GetReference()
	path, ok := ref.(string)
	if !ok || path == "" {
		return ""
	}
	info, err := os.Stat(path)
	if err != nil {
		return ""
	}
	if info.IsDir() {
		return path
	}
	return filepath.Dir(path)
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
	expanded := ft.collectExpandedDirs()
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

	if len(expanded) > 0 {
		rootPath, _ := ft.Root.GetReference().(string)
		paths := make([]string, 0, len(expanded))
		for p := range expanded {
			if p != "" {
				paths = append(paths, p)
			}
		}
		sort.Slice(paths, func(i, j int) bool {
			li := len(paths[i])
			lj := len(paths[j])
			if li == lj {
				return paths[i] < paths[j]
			}
			return li < lj
		})
		for _, p := range paths {
			if rootPath != "" && filepath.Clean(p) == filepath.Clean(rootPath) {
				continue
			}
			if node := ft.ensureExpanded(p); node != nil {
				node.SetExpanded(true)
			}
		}
	}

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

// Refresh repopulates the tree while preserving the current selection.
func (ft *FileTree) Refresh() {
	ft.reloadPreserveSelection()
}

// SelectPath attempts to locate and focus the node for the provided path.
func (ft *FileTree) SelectPath(path string) {
	node := ft.expandPath(path)
	if node == nil {
		return
	}
	ft.View.SetCurrentNode(node)
}

func (ft *FileTree) SetGitOptions(enabled bool, icons config.GitIcons) {
	ft.gitMu.Lock()
	ft.gitEnabled = enabled
	ft.gitIcons = icons
	if !enabled {
		ft.gitStatus = nil
	}
	ft.gitMu.Unlock()
	ft.refreshIconsRecursive(ft.Root)
}

func (ft *FileTree) SetGitStatus(status map[string]gitstatus.State) {
	ft.gitMu.Lock()
	if !ft.gitEnabled || status == nil {
		ft.gitStatus = nil
		ft.gitMu.Unlock()
		ft.refreshIconsRecursive(ft.Root)
		return
	}

	newMap := make(map[string]gitstatus.State, len(status))
	for path, st := range status {
		newMap[filepath.Clean(path)] = st
	}
	ft.gitStatus = newMap
	ft.gitMu.Unlock()
	ft.refreshIconsRecursive(ft.Root)
}

func (ft *FileTree) gitIndicator(path string) string {
	ft.gitMu.RLock()
	enabled := ft.gitEnabled
	icons := ft.gitIcons
	status := ft.gitStatus[filepath.Clean(path)]
	ft.gitMu.RUnlock()
	if !enabled || status == gitstatus.StateNone {
		return ""
	}
	if status&gitstatus.StateModified != 0 && icons.Modified != "" {
		return icons.Modified
	}
	if status&gitstatus.StateAdded != 0 && icons.Added != "" {
		return icons.Added
	}
	return ""
}

func (ft *FileTree) currentSelection() (string, bool, bool) {
	cur := ft.View.GetCurrentNode()
	if cur == nil {
		return "", false, false
	}
	ref := cur.GetReference()
	path, ok := ref.(string)
	if !ok || path == "" {
		return "", false, false
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", false, false
	}
	return path, info.IsDir(), true
}

func (ft *FileTree) expandPath(path string) *tview.TreeNode {
	if ft.Root == nil || path == "" {
		return nil
	}
	rootRef, ok := ft.Root.GetReference().(string)
	if !ok || rootRef == "" {
		return nil
	}
	target := filepath.Clean(path)
	if target == rootRef {
		return ft.Root
	}
	if !strings.HasPrefix(target, rootRef) {
		return nil
	}

	if node := ft.findNodeByReference(ft.Root, target); node != nil {
		return node
	}

	rel, err := filepath.Rel(rootRef, target)
	if err != nil {
		return nil
	}

	current := ft.Root
	curPath := rootRef
	parts := strings.Split(rel, string(os.PathSeparator))
	for idx, part := range parts {
		if part == "" || part == "." {
			continue
		}
		curPath = filepath.Join(curPath, part)
		child := ft.findImmediateChild(current, curPath)
		if child == nil {
			ft.populate(current)
			child = ft.findImmediateChild(current, curPath)
			if child == nil {
				return nil
			}
		}
		if idx < len(parts)-1 {
			if len(child.GetChildren()) == 0 {
				ft.populate(child)
			}
			child.SetExpanded(true)
		}
		current = child
	}
	return current
}

func (ft *FileTree) findImmediateChild(parent *tview.TreeNode, path string) *tview.TreeNode {
	if parent == nil {
		return nil
	}
	for _, child := range parent.GetChildren() {
		if ref := child.GetReference(); ref != nil {
			if p, ok := ref.(string); ok && p == path {
				return child
			}
		}
	}
	return nil
}

func (ft *FileTree) isRoot(path string) bool {
	if ft.Root == nil {
		return false
	}
	if ref := ft.Root.GetReference(); ref != nil {
		if rootPath, ok := ref.(string); ok {
			return filepath.Clean(rootPath) == filepath.Clean(path)
		}
	}
	return false
}

func (ft *FileTree) collectExpandedDirs() map[string]struct{} {
	result := make(map[string]struct{})
	var walk func(node *tview.TreeNode)
	walk = func(node *tview.TreeNode) {
		if node == nil {
			return
		}
		if node.IsExpanded() {
			if ref := node.GetReference(); ref != nil {
				if p, ok := ref.(string); ok && p != "" {
					result[p] = struct{}{}
				}
			}
		}
		for _, child := range node.GetChildren() {
			walk(child)
		}
	}
	walk(ft.Root)
	return result
}

func (ft *FileTree) ensureExpanded(path string) *tview.TreeNode {
	node := ft.expandPath(path)
	if node == nil {
		return nil
	}
	if len(node.GetChildren()) == 0 {
		ft.populate(node)
	}
	node.SetExpanded(true)
	ft.updateIconsForNode(node)
	return node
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
	ft.SetGitOptions(ft.gitEnabled, cfg.Git.Icons)
}

// Ensure it satisfies the interface at compile time (optional).
var _ input.LocalHandler = (*FileTree)(nil)
