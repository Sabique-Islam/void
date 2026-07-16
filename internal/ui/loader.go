package ui

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

const loaderWidth = 28

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// ScanLoader shows a live spinner + progress bar while scanning tools.
type ScanLoader struct {
	label   string
	total   int
	current int
	tool    string
	frame   int
	active  bool
	tty     bool
	mu      sync.Mutex
	stop    chan struct{}
	done    chan struct{}
}

// NewScanLoader creates a loader. Call Start, then Update per item, then Finish.
func NewScanLoader(label string, total int) *ScanLoader {
	tty := isTTY(os.Stdout)
	return &ScanLoader{
		label: label,
		total: total,
		tty:   tty,
		stop:  make(chan struct{}),
		done:  make(chan struct{}),
	}
}

func isTTY(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && (fi.Mode()&os.ModeCharDevice) != 0
}

// Start begins the background spinner animation.
func (l *ScanLoader) Start() {
	if !l.tty || l.total == 0 {
		if l.total > 0 {
			fmt.Printf("%s%s…%s scanning %d tools\n", Dim, l.label, Reset, l.total)
		}
		return
	}
	l.active = true
	go l.spin()
}

func (l *ScanLoader) spin() {
	ticker := time.NewTicker(80 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-l.stop:
			close(l.done)
			return
		case <-ticker.C:
			l.mu.Lock()
			if l.active {
				l.frame = (l.frame + 1) % len(spinnerFrames)
				l.renderLocked()
			}
			l.mu.Unlock()
		}
	}
}

// Update advances progress and sets the tool currently being checked.
func (l *ScanLoader) Update(tool string, index int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.tool = tool
	l.current = index
	if l.tty && l.active {
		l.renderLocked()
	}
}

func (l *ScanLoader) renderLocked() {
	if !l.tty {
		return
	}
	bar := progressBar(l.current, l.total, loaderWidth)
	pct := 0
	if l.total > 0 {
		pct = (l.current * 100) / l.total
	}
	tool := truncate(toolDisplay(l.tool), 22)
	line := fmt.Sprintf(
		"  %s%s%s %s %s[%s]%s %3d%%  %s%3d/%d%s  %s%s%s",
		Cyan, spinnerFrames[l.frame], Reset,
		l.label,
		Dim, bar, Reset,
		pct,
		Bold, l.current, l.total, Reset,
		Dim, tool, Reset,
	)
	// Clear line and rewrite
	fmt.Printf("\r\033[2K%s", line)
}

func toolDisplay(name string) string {
	if name == "" {
		return "…"
	}
	return name
}

func progressBar(current, total, width int) string {
	if total <= 0 {
		return Dim + strings.Repeat("░", width) + Reset
	}
	filled := (current * width) / total
	if filled > width {
		filled = width
	}
	empty := width - filled
	return Green + strings.Repeat("█", filled) + Reset + Dim + strings.Repeat("░", empty) + Reset
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}

// Finish stops the spinner and clears the loader line.
func (l *ScanLoader) Finish() {
	l.mu.Lock()
	l.active = false
	l.current = l.total
	l.tool = "done"
	l.mu.Unlock()

	if !l.tty {
		fmt.Println()
		return
	}

	close(l.stop)
	<-l.done
	// Final 100% flash then clear
	l.mu.Lock()
	l.renderLocked()
	l.mu.Unlock()
	fmt.Print("\r\033[2K")
}
