package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jonathangulliksen/lazytmux/internal/app"
)

func main() {
	// Handle CLI flags
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--version", "-v":
			fmt.Println("lazytmux v0.1.0")
			return
		case "--help", "-h":
			fmt.Println("lazytmux — a TUI for tmux and tmuxinator")
			fmt.Println()
			fmt.Println("Usage: lazytmux [flags]")
			fmt.Println()
			fmt.Println("Flags:")
			fmt.Println("  -h, --help     Show this help message")
			fmt.Println("  -v, --version  Show version")
			fmt.Println()
			fmt.Println("Keybindings:")
			fmt.Println("  tab        Switch panel")
			fmt.Println("  enter      Start config or attach to session")
			fmt.Println("  d          Stop/kill session")
			fmt.Println("  e          Edit config in $EDITOR")
			fmt.Println("  n          New tmuxinator config")
			fmt.Println("  /          Filter")
			fmt.Println("  ?          Toggle help")
			fmt.Println("  q          Quit")
			return
		}
	}

	// Write panics to a log file so we can debug crashes
	logPath := filepath.Join(os.TempDir(), "lazytmux.log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err == nil {
		defer logFile.Close()
		defer func() {
			if r := recover(); r != nil {
				fmt.Fprintf(logFile, "PANIC: %v\n\n%s\n", r, debug.Stack())
				fmt.Fprintf(os.Stderr, "lazytmux crashed. See %s for details.\n", logPath)
				os.Exit(1)
			}
		}()
	}

	model := app.New()

	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		if logFile != nil {
			fmt.Fprintf(logFile, "ERROR: %v\n", err)
		}
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
