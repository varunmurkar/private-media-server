package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	// Check for dashboard flag
	if len(os.Args) > 1 && os.Args[1] == "--dashboard" {
		// TODO: Launch dashboard mode
		fmt.Println("Dashboard mode - coming soon!")
		return
	}

	// Initialize the main TUI program
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}
