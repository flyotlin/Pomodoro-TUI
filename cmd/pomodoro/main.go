package main

import (
	"fmt"
	"os"
	"path/filepath"
	"pomodoro/internal/app"
	"pomodoro/internal/db"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gofrs/flock"
)

const lockFileName = "pomodoro.lock"

func main() {
	// 1. Resolve lock file path (in current directory or home)
	// For simplicity, let's use the current directory for now,
	// or better: a standard user data directory.
	// Given the request mentions "simple sqlite", keeping it local or XDG is fine.
	// Let's use XDG or local if simple. The user runs this as a tool.
	// Let's check environment or just generic relative to binary?
	// Best practice: ~/.pomodoro-tui/ or similar.

	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting home directory: %v\n", err)
		os.Exit(1)
	}

	appDir := filepath.Join(homeDir, ".pomodoro-tui")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating app directory: %v\n", err)
		os.Exit(1)
	}

	lockPath := filepath.Join(appDir, lockFileName)
	fileLock := flock.New(lockPath)

	locked, err := fileLock.TryLock()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error trying to acquire lock: %v\n", err)
		os.Exit(1)
	}

	if !locked {
		fmt.Println("Pomodoro TUI is already running.")
		// Ideally we might want to bring that window to front, but that's hard in terminal.
		// Just exiting is sufficient for requirement.
		os.Exit(0)
	}

	// Ensure we release lock on exit
	defer fileLock.Unlock()

	dbPath := filepath.Join(appDir, "pomodoro.db")
	database, err := db.InitDB(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing database: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	repo := db.NewRepository(database)
	_ = repo // Suppress unused error for now

	// Start Bubble Tea program
	model := app.NewModel(repo)
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}
