package ui

import (
	"fmt"
	"os"
	"strings"
)

var (
	Reset   = "\033[0m"
	Bold    = "\033[1m"
	Dim     = "\033[2m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"
	BgRed   = "\033[41m"
	BgBlue  = "\033[44m"
)

func Banner() {
	fmt.Println()
	fmt.Printf("%s%s", Cyan, Bold)
	fmt.Println("  ██╗   ██╗ ██████╗ ██╗██████╗ ")
	fmt.Println("  ██║   ██║██╔═══██╗██║██╔══██╗")
	fmt.Println("  ██║   ██║██║   ██║██║██║  ██║")
	fmt.Println("  ╚██╗ ██╔╝██║   ██║██║██║  ██║")
	fmt.Println("   ╚████╔╝ ╚██████╔╝██║██████╔╝")
	fmt.Println("    ╚═══╝   ╚═════╝ ╚═╝╚═════╝ ")
	fmt.Printf("%s", Reset)
	fmt.Printf("%s%s  curiosity-driven offensive security toolkit%s\n\n", Dim, Magenta, Reset)
}

func Success(msg string) {
	fmt.Printf("%s%s ✓ %s%s\n", Green, Bold, msg, Reset)
}

func Error(msg string) {
	fmt.Printf("%s%s ✗ %s%s\n", Red, Bold, msg, Reset)
}

func Warn(msg string) {
	fmt.Printf("%s%s ⚠ %s%s\n", Yellow, Bold, msg, Reset)
}

func Info(msg string) {
	fmt.Printf("%s%s → %s%s\n", Cyan, Bold, msg, Reset)
}

func Title(msg string) {
	line := strings.Repeat("─", len(msg)+4)
	fmt.Printf("\n%s%s%s\n", Bold, line, Reset)
	fmt.Printf("%s  %s%s  %s\n", Bold, msg, Reset, Bold)
	fmt.Printf("%s%s%s\n\n", Bold, line, Reset)
}

func Star() string {
	return fmt.Sprintf("%s★%s", Yellow, Reset)
}

func Box(title, body string) {
	width := 58
	if len(title)+4 > width {
		width = len(title) + 4
	}
	inner := width - 4

	fmt.Printf("%s╭%s╮%s\n", Cyan, strings.Repeat("─", width-2), Reset)
	fmt.Printf("%s│ %s%s%s │%s\n", Cyan, Bold, padRight(title, inner), Cyan, Reset)
	fmt.Printf("%s├%s┤%s\n", Cyan, strings.Repeat("─", width-2), Reset)
	for _, line := range strings.Split(body, "\n") {
		for len(line) > inner {
			fmt.Printf("%s│ %s │%s\n", Cyan, line[:inner], Reset)
			line = line[inner:]
		}
		fmt.Printf("%s│ %s%s │%s\n", Cyan, line, strings.Repeat(" ", inner-len(line)), Reset)
	}
	fmt.Printf("%s╰%s╯%s\n", Cyan, strings.Repeat("─", width-2), Reset)
}

func padRight(s string, w int) string {
	if len(s) >= w {
		return s[:w]
	}
	return s + strings.Repeat(" ", w-len(s))
}

func MissingTool(name, description string, install map[string]string) {
	fmt.Println()
	Box("MISSING: "+name, fmt.Sprintf(
		"%s\n\nThis tool is not installed on your system.\n\n%sWhat it does:%s\n  %s\n\n%sHow to install:%s",
		description,
		Bold, Reset, description,
		Bold, Reset,
	))
	fmt.Println()
	osType := detectOS()
	if cmd, ok := pickInstall(install, osType); ok {
		fmt.Printf("%s  Recommended for %s:%s\n", Green, osType, Reset)
		fmt.Printf("  %s%s%s\n\n", Bold, cmd, Reset)
	} else {
		fmt.Printf("%s  Install options:%s\n", Yellow, Reset)
		for k, v := range install {
			fmt.Printf("    %s%-8s%s %s\n", Dim, k+":", Reset, v)
		}
		fmt.Println()
	}
	fmt.Printf("%s  After installing, run:%s  void tools doctor\n\n", Dim, Reset)
}

func detectOS() string {
	if _, err := os.Stat("/etc/arch-release"); err == nil {
		return "arch"
	}
	if data, err := os.ReadFile("/etc/os-release"); err == nil {
		s := string(data)
		if strings.Contains(s, "Fedora") {
			return "fedora"
		}
		if strings.Contains(s, "Debian") || strings.Contains(s, "Ubuntu") {
			return "debian"
		}
	}
	if strings.Contains(strings.ToLower(os.Getenv("OSTYPE")), "darwin") || fileExists("/usr/bin/sw_vers") {
		return "macos"
	}
	return "unknown"
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func pickInstall(install map[string]string, osType string) (string, bool) {
	order := []string{osType, "macos", "debian", "arch", "fedora", "go", "pip", "brew", "gem", "cargo", "git"}
	for _, k := range order {
		if v, ok := install[k]; ok {
			return v, true
		}
	}
	for _, v := range install {
		return v, true
	}
	return "", false
}

func Table(headers []string, rows [][]string) {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) && len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}
	if len(widths) > 0 && widths[0] > 40 {
		widths[0] = 40
	}

	fmt.Printf("%s", Bold)
	for i, h := range headers {
		fmt.Printf("%-*s  ", widths[i], h)
	}
	fmt.Printf("%s\n", Reset)

	for _, row := range rows {
		for i, cell := range row {
			if i >= len(widths) {
				break
			}
			if len(cell) > widths[i] {
				cell = cell[:widths[i]-3] + "..."
			}
			fmt.Printf("%-*s  ", widths[i], cell)
		}
		fmt.Println()
	}
}

var colorEnabled = true

func DisableColor() {
	colorEnabled = false
	Reset = ""
	Bold = ""
	Dim = ""
	Red = ""
	Green = ""
	Yellow = ""
	Blue = ""
	Magenta = ""
	Cyan = ""
	White = ""
	BgRed = ""
	BgBlue = ""
}

func CategoryHeader(emoji, name, desc string) {
	fmt.Printf("\n%s%s %s %s%s\n", Bold, emoji, name, Dim, desc+Reset)
	fmt.Printf("%s%s%s\n", Dim, strings.Repeat("─", 50), Reset)
}
