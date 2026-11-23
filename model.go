package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/varun/mpd-installer/internal/ui"
)

// Screen represents different views in the TUI
type Screen int

const (
	ScreenWelcome Screen = iota
	ScreenDirectorySelection
	ScreenFeatureSelection
	ScreenConfiguration
	ScreenInstallation
	ScreenDashboard
	ScreenComplete
)

// Model represents the application state
type Model struct {
	screen Screen
	width  int
	height int

	// User selections
	musicDir   string
	videoDir   string
	podcastDir string

	// Directory picker
	dirPicker      ui.DirectoryPickerModel
	usingDirPicker bool

	// Feature flags
	enableWebUI         bool
	enableEasyEffects   bool
	enableNetworkAccess bool

	// Configuration choices
	terminal     string // "kitty", "ghostty", or "auto"
	audioBackend string // "pulseaudio", "pipewire", "alsa", or "auto"
	webUIChoice  string // "mympd" or "rompr"

	// Installation state
	installProgress float64
	installStatus   string
	installError    error

	// Dashboard state
	dashboardTab int

	// UI state
	cursor int
	err    error
}

// initialModel creates the initial model
func initialModel() Model {
	return Model{
		screen:         ScreenWelcome,
		musicDir:       "",
		videoDir:       "",
		podcastDir:     "",
		terminal:       "auto",
		audioBackend:   "auto",
		webUIChoice:    "mympd",
		cursor:         0,
		usingDirPicker: false,
	}
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// If using directory picker, delegate to it
	if m.usingDirPicker {
		var cmd tea.Cmd
		m.dirPicker, cmd = m.dirPicker.Update(msg)

		// Check if picker is done
		if m.dirPicker.IsDone() {
			// Get selected directories
			m.musicDir, m.videoDir, m.podcastDir = m.dirPicker.GetSelectedDirs()
			m.usingDirPicker = false
			m.screen = ScreenFeatureSelection
			m.cursor = 0
		}

		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			// Allow quit from welcome and complete screens
			if m.screen == ScreenWelcome || m.screen == ScreenComplete {
				return m, tea.Quit
			}

		case "esc":
			// Go back to previous screen
			if m.screen > ScreenWelcome {
				m.screen--
				m.cursor = 0
			}

		case "enter":
			return m.handleEnter()

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			m.cursor++

		case " ", "space":
			// Toggle feature selection
			if m.screen == ScreenFeatureSelection {
				switch m.cursor {
				case 0:
					m.enableWebUI = !m.enableWebUI
				case 1:
					m.enableEasyEffects = !m.enableEasyEffects
				case 2:
					m.enableNetworkAccess = !m.enableNetworkAccess
				}
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}

	return m, nil
}

// handleEnter processes the enter key based on current screen
func (m Model) handleEnter() (tea.Model, tea.Cmd) {
	switch m.screen {
	case ScreenWelcome:
		// Initialize and launch directory picker
		m.dirPicker = ui.NewDirectoryPicker()
		m.usingDirPicker = true
		m.screen = ScreenDirectorySelection
		return m, m.dirPicker.Init()

	case ScreenDirectorySelection:
		// This is handled by the directory picker now
		// Just in case we get here without the picker
		m.screen = ScreenFeatureSelection
		m.cursor = 0

	case ScreenFeatureSelection:
		// TODO: Implement feature selection
		m.screen = ScreenConfiguration
		m.cursor = 0

	case ScreenConfiguration:
		// TODO: Implement configuration
		m.screen = ScreenInstallation
		m.cursor = 0

	case ScreenInstallation:
		// TODO: Start installation
		m.screen = ScreenDashboard
		m.cursor = 0

	case ScreenDashboard:
		// TODO: Handle dashboard actions

	case ScreenComplete:
		return m, tea.Quit
	}

	return m, nil
}

// View renders the UI
func (m Model) View() string {
	switch m.screen {
	case ScreenWelcome:
		return m.viewWelcome()
	case ScreenDirectorySelection:
		return m.viewDirectorySelection()
	case ScreenFeatureSelection:
		return m.viewFeatureSelection()
	case ScreenConfiguration:
		return m.viewConfiguration()
	case ScreenInstallation:
		return m.viewInstallation()
	case ScreenDashboard:
		return m.viewDashboard()
	case ScreenComplete:
		return m.viewComplete()
	default:
		return "Unknown screen"
	}
}

// viewWelcome renders the welcome screen
func (m Model) viewWelcome() string {
	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(renderTitle("🎵 MPD/MPC/RMPC Installer & Configurator"))
	b.WriteString("\n\n")
	b.WriteString(renderSubtitle("A Spotify-like music server for your local library"))
	b.WriteString("\n\n")

	features := []string{
		"✓ Gapless playback & crossfade",
		"✓ Album art & synchronized lyrics",
		"✓ Multi-format support (FLAC, MP3, Opus, etc.)",
		"✓ Network streaming & multi-client sync",
		"✓ EasyEffects audio processing",
		"✓ Web interface for remote control",
	}

	box := boxStyle.Render(strings.Join(features, "\n"))
	b.WriteString(box)
	b.WriteString("\n\n")

	b.WriteString(renderHelp("Press Enter to begin • Press q to quit"))
	b.WriteString("\n")

	return b.String()
}

// viewDirectorySelection renders the directory selection screen
func (m Model) viewDirectorySelection() string {
	var b strings.Builder

	// Background content
	b.WriteString("\n")
	b.WriteString(renderTitle("📁 Directory Selection"))
	b.WriteString("\n\n")
	b.WriteString(renderSubtitle("Choose folders to monitor for music, videos, and podcasts"))
	b.WriteString("\n\n")

	// Show selected directories if any
	if m.musicDir != "" || m.videoDir != "" || m.podcastDir != "" {
		var dirs []string
		if m.musicDir != "" {
			dirs = append(dirs, fmt.Sprintf("Music:    %s", m.musicDir))
		}
		if m.videoDir != "" {
			dirs = append(dirs, fmt.Sprintf("Videos:   %s", m.videoDir))
		}
		if m.podcastDir != "" {
			dirs = append(dirs, fmt.Sprintf("Podcasts: %s", m.podcastDir))
		}

		if len(dirs) > 0 {
			b.WriteString(boxStyle.Render(strings.Join(dirs, "\n")))
			b.WriteString("\n\n")
		}
	}

	if !m.usingDirPicker {
		b.WriteString(renderHelp("Press Enter to select directories"))
		b.WriteString("\n")
	}

	background := b.String()

	// If using directory picker, overlay it on top
	if m.usingDirPicker {
		// Center the modal
		modal := m.dirPicker.View()

		// Simple overlay - show background with modal on top
		return background + "\n" + modal
	}

	return background
}

// viewFeatureSelection renders the feature selection screen
func (m Model) viewFeatureSelection() string {
	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(renderTitle("⚙️  Select Optional Features"))
	b.WriteString("\n\n")

	options := []struct {
		name        string
		description string
		enabled     *bool
	}{
		{"Web Interface (myMPD/Rompr)", "Browser-based control", &m.enableWebUI},
		{"EasyEffects", "Advanced audio processing with IRS files", &m.enableEasyEffects},
		{"Network Access", "Allow remote clients to connect", &m.enableNetworkAccess},
	}

	for i, opt := range options {
		checkbox := "[ ]"
		if *opt.enabled {
			checkbox = "[✓]"
		}

		style := listItemStyle
		if i == m.cursor {
			style = selectedItemStyle
		}

		b.WriteString(style.Render(fmt.Sprintf("%s %s", checkbox, opt.name)))
		b.WriteString("\n")
		b.WriteString(mutedStyle.Render(fmt.Sprintf("    %s", opt.description)))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(renderHelp("↑/↓ Navigate • Space to toggle • Enter to continue • Esc to go back"))
	b.WriteString("\n")

	return b.String()
}

// viewConfiguration renders the configuration screen
func (m Model) viewConfiguration() string {
	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(renderTitle("🔧 Configuration"))
	b.WriteString("\n\n")
	b.WriteString(renderSubtitle("Auto-detecting system settings..."))
	b.WriteString("\n\n")

	configs := []string{
		fmt.Sprintf("Terminal: %s", m.terminal),
		fmt.Sprintf("Audio Backend: %s", m.audioBackend),
		fmt.Sprintf("Package Manager: auto-detect"),
	}

	if m.enableWebUI {
		configs = append(configs, fmt.Sprintf("Web UI: %s", m.webUIChoice))
	}

	b.WriteString(boxStyle.Render(strings.Join(configs, "\n")))
	b.WriteString("\n\n")

	b.WriteString(renderHelp("Press Enter to start installation • Press Esc to go back"))
	b.WriteString("\n")

	return b.String()
}

// viewInstallation renders the installation progress screen
func (m Model) viewInstallation() string {
	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(renderTitle("📦 Installing Packages"))
	b.WriteString("\n\n")

	// Progress bar
	progress := int(m.installProgress * 40)
	bar := strings.Repeat("█", progress) + strings.Repeat("░", 40-progress)
	b.WriteString(progressBarStyle.Render(bar))
	b.WriteString(fmt.Sprintf(" %.0f%%\n\n", m.installProgress*100))

	// Status
	if m.installError != nil {
		b.WriteString(renderError(m.installError.Error()))
	} else {
		b.WriteString(mutedStyle.Render(m.installStatus))
	}
	b.WriteString("\n\n")

	b.WriteString(renderHelp("Please wait..."))
	b.WriteString("\n")

	return b.String()
}

// viewDashboard renders the post-installation dashboard
func (m Model) viewDashboard() string {
	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(renderTitle("📊 Dashboard"))
	b.WriteString("\n\n")

	// Service status
	b.WriteString(renderSubtitle("Service Status"))
	b.WriteString("\n")
	b.WriteString(boxStyle.Render(
		renderSuccess("MPD: Running") + "\n" +
			mutedStyle.Render("Uptime: 0m") + "\n" +
			mutedStyle.Render("Connections: 0"),
	))
	b.WriteString("\n\n")

	// Quick actions
	b.WriteString(renderSubtitle("Quick Actions"))
	b.WriteString("\n")
	actions := []string{
		"⚙️  Edit Configurations",
		"🔄 Restart Services",
		"📊 Update Database",
		"💾 Backup Config",
		"🎵 Open RMPC",
		"🌐 Open Web UI",
		"✏️  Edit Metadata",
	}

	for i, action := range actions {
		style := listItemStyle
		if i == m.cursor {
			style = selectedItemStyle
		}
		b.WriteString(style.Render(action))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(renderHelp("↑/↓ Navigate • Enter to select • q to quit"))
	b.WriteString("\n")

	return b.String()
}

// viewComplete renders the completion screen
func (m Model) viewComplete() string {
	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(renderTitle("✅ Installation Complete!"))
	b.WriteString("\n\n")

	b.WriteString(boxStyle.Render(
		"Your MPD/MPC/RMPC setup is ready!\n\n" +
			"Next steps:\n" +
			"  • Run 'rmpc' to start the music player\n" +
			"  • Run './mpd-installer --dashboard' to manage your setup\n" +
			"  • Check service status: systemctl --user status mpd",
	))
	b.WriteString("\n\n")

	b.WriteString(renderHelp("Press q to exit"))
	b.WriteString("\n")

	return b.String()
}
