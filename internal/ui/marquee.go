package ui

import (
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// Marquee renders a horizontally scrolling single-line text.
type Marquee struct {
	*tview.Box

	text   string
	gap    string
	offset int

	speed         time.Duration
	pauseDuration time.Duration
	pauseUntil    time.Time
	style         tcell.Style

	app     *tview.Application
	mu      sync.Mutex
	ticker  *time.Ticker
	stopCh  chan struct{}
	running bool
}

// NewMarquee creates a marquee with default settings.
func NewMarquee() *Marquee {
	return &Marquee{
		Box:           tview.NewBox(),
		gap:           "   •   ",
		speed:         250 * time.Millisecond,
		pauseDuration: 1800 * time.Millisecond,
		style:         tcell.StyleDefault,
	}
}

// AttachApp binds a tview.Application for scheduling redraws.
func (m *Marquee) AttachApp(app *tview.Application) {
	m.mu.Lock()
	m.app = app
	m.mu.Unlock()
}

// SetText replaces the marquee text (newlines converted to spaces) and resets the offset.
func (m *Marquee) SetText(s string) {
	m.mu.Lock()
	m.text = strings.ReplaceAll(s, "\n", " ")
	m.offset = 0
	m.pauseUntil = time.Time{}
	m.mu.Unlock()
}

// SetSpeed adjusts scrolling interval.
func (m *Marquee) SetSpeed(d time.Duration) {
	if d <= 0 {
		return
	}
	m.mu.Lock()
	m.speed = d
	running := m.running
	m.mu.Unlock()
	if running {
		m.Stop()
		m.Start()
	}
}

// SetStyle defines the style for rendered runes.
func (m *Marquee) SetStyle(s tcell.Style) {
	m.mu.Lock()
	m.style = s
	m.mu.Unlock()
}

// SetGap customises the separator between repetitions of the text.
func (m *Marquee) SetGap(g string) {
	m.mu.Lock()
	m.gap = g
	m.offset = 0
	m.pauseUntil = time.Time{}
	m.mu.Unlock()
}

// SetPause defines the pause duration applied each time the marquee completes one cycle.
func (m *Marquee) SetPause(d time.Duration) {
	if d < 0 {
		d = 0
	}
	m.mu.Lock()
	m.pauseDuration = d
	if d == 0 {
		m.pauseUntil = time.Time{}
	}
	m.mu.Unlock()
}

// Start activates scrolling; safe to call multiple times.
func (m *Marquee) Start() {
	m.mu.Lock()
	if m.app == nil || m.running {
		m.mu.Unlock()
		return
	}
	speed := m.speed
	if speed <= 0 {
		speed = 250 * time.Millisecond
	}
	stopCh := make(chan struct{})
	ticker := time.NewTicker(speed)
	m.ticker = ticker
	m.stopCh = stopCh
	m.running = true
	m.pauseUntil = time.Time{}
	m.mu.Unlock()

	go func() {
		for {
			select {
			case <-ticker.C:
				m.step()
			case <-stopCh:
				ticker.Stop()
				return
			}
		}
	}()

}

// Stop halts scrolling.
func (m *Marquee) Stop() {
	m.mu.Lock()
	if !m.running {
		m.mu.Unlock()
		return
	}
	stopCh := m.stopCh
	m.stopCh = nil
	m.running = false
	m.ticker = nil
	m.pauseUntil = time.Time{}
	m.mu.Unlock()

	if stopCh != nil {
		close(stopCh)
	}
}

func (m *Marquee) step() {
	m.mu.Lock()
	if !m.running {
		m.mu.Unlock()
		return
	}
	now := time.Now()
	if !m.pauseUntil.IsZero() {
		if now.Before(m.pauseUntil) {
			m.mu.Unlock()
			return
		}
		m.pauseUntil = time.Time{}
	}
	segmentLen := utf8.RuneCountInString(m.text + m.gap)
	if segmentLen == 0 {
		m.mu.Unlock()
		return
	}
	m.offset++
	if m.offset >= segmentLen {
		m.offset = 0
		if m.pauseDuration > 0 {
			m.pauseUntil = now.Add(m.pauseDuration)
		}
	}
	app := m.app
	m.mu.Unlock()
	if app != nil {
		app.QueueUpdateDraw(func() {})
	}
}

// Draw renders the marquee within its inner rectangle.
func (m *Marquee) Draw(screen tcell.Screen) {
	m.Box.DrawForSubclass(screen, m)
	x, y, w, h := m.GetInnerRect()
	if w <= 0 || h <= 0 {
		return
	}

	m.mu.Lock()
	txt := m.text
	offset := m.offset
	gap := m.gap
	style := m.style
	m.mu.Unlock()

	// Clear line if no text.
	if txt == "" {
		for col := 0; col < w; col++ {
			screen.SetContent(x+col, y, ' ', nil, style)
		}
		return
	}

	base := []rune(txt + gap)
	if len(base) == 0 {
		return
	}

	var runes []rune
	if len(base) < w {
		repeat := (w / len(base)) + 2
		runes = make([]rune, 0, len(base)*repeat)
		for i := 0; i < repeat; i++ {
			runes = append(runes, base...)
		}
	} else {
		runes = make([]rune, 0, len(base)*2)
		runes = append(runes, base...)
		runes = append(runes, base...)
	}
	if offset >= len(runes) {
		offset %= len(runes)
	}

	for i := 0; i < w; i++ {
		r := runes[(offset+i)%len(runes)]
		screen.SetContent(x+i, y, r, nil, style)
	}
}
