package ui

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// Tab представляет одну вкладку редактора.
type Tab struct {
	Title string // short title (filename)
	Path  string // full path (unique id)
	Dirty bool   // unsaved changes marker
}

// TabsBar отвечает за рендер строки вкладок и навигацию по ним.
type TabsBar struct {
	View      *tview.TextView
	tabs      []Tab
	activeIdx int

	OnSelect func(idx int) // переключение активной вкладки
	OnClose  func(idx int) // закрытие вкладки
}

func NewTabsBar() *TabsBar {
	tv := tview.NewTextView().
		SetDynamicColors(true).
		SetRegions(true). // используем регионы для кликов/переходов позже
		SetScrollable(false)
	tb := &TabsBar{View: tv}
	tb.render()
	return tb
}

func (tb *TabsBar) SetTabs(tabs []Tab, active int) {
	tb.tabs = tabs
	if active < 0 && len(tabs) > 0 {
		active = 0
	}
	if active >= len(tabs) && len(tabs) > 0 {
		active = len(tabs) - 1
	}
	tb.activeIdx = active
	tb.render()
}

func (tb *TabsBar) Active() int { return tb.activeIdx }

func (tb *TabsBar) render() {
	if len(tb.tabs) == 0 {
		tb.View.SetText("[gray]No files opened")
		return
	}
	var parts []string
	for i, t := range tb.tabs {
		title := t.Title
		if t.Dirty {
			title += "*"
		}
		if i == tb.activeIdx {
			parts = append(parts, fmt.Sprintf("[black:white] %s [white:-]", title))
		} else {
			parts = append(parts, fmt.Sprintf(" %s ", title))
		}
	}
	tb.View.SetText(strings.Join(parts, "│"))
}

// HandleKey: переключение и закрытие (вешай в EditorView.HandleKey при фокусе на Tabs)
func (tb *TabsBar) HandleKey(ev *tcell.EventKey) bool {
	// Alt+[ / Alt+] листать, Ctrl+W закрыть активную
	switch {
	case ev.Key() == tcell.KeyRune && ev.Modifiers()&tcell.ModAlt != 0 && ev.Rune() == '[':
		if tb.OnSelect != nil {
			tb.OnSelect(tb.activeIdx - 1)
		}
		return true
	case ev.Key() == tcell.KeyRune && ev.Modifiers()&tcell.ModAlt != 0 && ev.Rune() == ']':
		if tb.OnSelect != nil {
			tb.OnSelect(tb.activeIdx + 1)
		}
		return true
	case ev.Key() == tcell.KeyCtrlW:
		if tb.OnClose != nil {
			tb.OnClose(tb.activeIdx)
		}
		return true
	}
	return false
}
