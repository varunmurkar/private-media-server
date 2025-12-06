package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/filepicker"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// DirectoryPickerModel wraps the filepicker for directory selection
type DirectoryPickerModel struct {
	filepicker   filepicker.Model
	selectedDirs []string
	currentType  string // "music", "videos", "podcasts"
	err          error
	quitting     bool
	done         bool
}

// NewDirectoryPicker creates a new directory picker
func NewDirectoryPicker() DirectoryPickerModel {
	fp := filepicker.New()
	fp.AllowedTypes = []string{} // Empty means directories only
	fp.DirAllowed = true
	fp.FileAllowed = false
	fp.ShowHidden = false
	fp.AutoHeight = false
	fp.Height = 15

	return DirectoryPickerModel{
		filepicker:   fp,
		selectedDirs: []string{},
		currentType:  "music",
	}
}

// Init initializes the directory picker
func (m DirectoryPickerModel) Init() tea.Cmd {
	return m.filepicker.Init()
}

// Update handles messages
func (m DirectoryPickerModel) Update(msg tea.Msg) (DirectoryPickerModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit

		case "enter":
			// Check if a directory is selected
			if m.filepicker.CurrentDirectory != "" {
				m.selectedDirs = append(m.selectedDirs, m.filepicker.CurrentDirectory)

				// Move to next type or finish
				switch m.currentType {
				case "music":
					m.currentType = "videos"
				case "videos":
					m.currentType = "podcasts"
				case "podcasts":
					m.done = true
					return m, tea.Quit
				}
			}

		case "s":
			// Skip current type
			switch m.currentType {
			case "music":
				m.currentType = "videos"
			case "videos":
				m.currentType = "podcasts"
			case "podcasts":
				m.done = true
				return m, tea.Quit
			}
		}
	}

	var cmd tea.Cmd
	m.filepicker, cmd = m.filepicker.Update(msg)

	// Check for selection
	if didSelect, path := m.filepicker.DidSelectFile(msg); didSelect {
		m.selectedDirs = append(m.selectedDirs, path)

		// Move to next type
		switch m.currentType {
		case "music":
			m.currentType = "videos"
		case "videos":
			m.currentType = "podcasts"
		case "podcasts":
			m.done = true
			return m, tea.Quit
		}
	}

	if didSelect, path := m.filepicker.DidSelectDisabledFile(msg); didSelect {
		m.err = fmt.Errorf("selected file is not a directory: %s", path)
	}

	return m, cmd
}

// View renders the directory picker
func (m DirectoryPickerModel) View() string {
	if m.quitting {
		return ""
	}

	var b strings.Builder

	// Title based on current type
	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#7C3AED")).
		Bold(true).
		Padding(1, 2)

	var title string
	switch m.currentType {
	case "music":
		title = "📁 Select Music Directory"
	case "videos":
		title = "🎬 Select Videos Directory"
	case "podcasts":
		title = "🎙️  Select Podcasts Directory"
	}

	b.WriteString(titleStyle.Render(title))
	b.WriteString("\n\n")

	// Show previously selected directories
	if len(m.selectedDirs) > 0 {
		selectedStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#10B981")).
			Padding(0, 2)

		b.WriteString(selectedStyle.Render("Selected directories:"))
		b.WriteString("\n")

		for i, dir := range m.selectedDirs {
			var label string
			switch i {
			case 0:
				label = "Music:   "
			case 1:
				label = "Videos:  "
			case 2:
				label = "Podcasts:"
			}
			b.WriteString(lipgloss.NewStyle().
				Foreground(lipgloss.Color("#6B7280")).
				Padding(0, 2).
				Render(fmt.Sprintf("  %s %s", label, dir)))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	// File picker
	b.WriteString(m.filepicker.View())
	b.WriteString("\n\n")

	// Help text
	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6B7280")).
		Italic(true)

	b.WriteString(helpStyle.Render("↑/↓ Navigate • Enter to select current directory • s to skip • q to quit"))
	b.WriteString("\n")

	if m.err != nil {
		errorStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#EF4444")).
			Bold(true)
		b.WriteString("\n")
		b.WriteString(errorStyle.Render(fmt.Sprintf("Error: %s", m.err)))
	}

	return b.String()
}

// GetSelectedDirs returns the selected directories
func (m DirectoryPickerModel) GetSelectedDirs() (music, videos, podcasts string) {
	if len(m.selectedDirs) > 0 {
		music = m.selectedDirs[0]
	}
	if len(m.selectedDirs) > 1 {
		videos = m.selectedDirs[1]
	}
	if len(m.selectedDirs) > 2 {
		podcasts = m.selectedDirs[2]
	}
	return
}

// IsDone returns whether the picker is done
func (m DirectoryPickerModel) IsDone() bool {
	return m.done
}
