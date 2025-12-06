package util

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// PackageManager represents different package managers
type PackageManager string

const (
	PackageManagerApt     PackageManager = "apt"
	PackageManagerPacman  PackageManager = "pacman"
	PackageManagerDnf     PackageManager = "dnf"
	PackageManagerZypper  PackageManager = "zypper"
	PackageManagerUnknown PackageManager = "unknown"
)

// AudioBackend represents different audio backends
type AudioBackend string

const (
	AudioBackendPulseAudio AudioBackend = "pulseaudio"
	AudioBackendPipeWire   AudioBackend = "pipewire"
	AudioBackendALSA       AudioBackend = "alsa"
	AudioBackendUnknown    AudioBackend = "unknown"
)

// DetectPackageManager auto-detects the system's package manager
func DetectPackageManager() PackageManager {
	// Check for package manager commands
	managers := []struct {
		cmd PackageManager
		bin string
	}{
		{PackageManagerApt, "apt"},
		{PackageManagerPacman, "pacman"},
		{PackageManagerDnf, "dnf"},
		{PackageManagerZypper, "zypper"},
	}

	for _, m := range managers {
		if _, err := exec.LookPath(m.bin); err == nil {
			return m.cmd
		}
	}

	return PackageManagerUnknown
}

// DetectAudioBackend auto-detects the active audio backend
func DetectAudioBackend() AudioBackend {
	// Check for PipeWire
	if _, err := exec.LookPath("pipewire"); err == nil {
		// Check if pipewire is actually running
		cmd := exec.Command("pgrep", "-x", "pipewire")
		if err := cmd.Run(); err == nil {
			return AudioBackendPipeWire
		}
	}

	// Check for PulseAudio
	if _, err := exec.LookPath("pulseaudio"); err == nil {
		cmd := exec.Command("pgrep", "-x", "pulseaudio")
		if err := cmd.Run(); err == nil {
			return AudioBackendPulseAudio
		}
	}

	// Default to ALSA
	return AudioBackendALSA
}

// DetectTerminal checks for Kitty or Ghostty terminal emulators
func DetectTerminal() string {
	// Check TERM environment variable
	term := os.Getenv("TERM")
	if strings.Contains(term, "kitty") {
		return "kitty"
	}

	// Check for ghostty
	if _, err := exec.LookPath("ghostty"); err == nil {
		return "ghostty"
	}

	// Check for kitty
	if _, err := exec.LookPath("kitty"); err == nil {
		return "kitty"
	}

	return "none"
}

// RunCommand executes a command and returns output
func RunCommand(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

// RunCommandSudo executes a command with sudo
func RunCommandSudo(name string, args ...string) error {
	fullArgs := append([]string{name}, args...)
	cmd := exec.Command("sudo", fullArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// CommandExists checks if a command exists in PATH
func CommandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// EnsureDir creates a directory if it doesn't exist
func EnsureDir(path string) error {
	return os.MkdirAll(path, 0755)
}

// GetConfigDir returns the user's config directory
func GetConfigDir() string {
	if configHome := os.Getenv("XDG_CONFIG_HOME"); configHome != "" {
		return configHome
	}
	home, _ := os.UserHomeDir()
	return fmt.Sprintf("%s/.config", home)
}

// GetHomeDir returns the user's home directory
func GetHomeDir() string {
	home, _ := os.UserHomeDir()
	return home
}

// IsSystemdAvailable checks if systemd is available
func IsSystemdAvailable() bool {
	return CommandExists("systemctl")
}

// EnableUserService enables and starts a systemd user service
func EnableUserService(serviceName string) error {
	// Enable service
	if _, err := RunCommand("systemctl", "--user", "enable", serviceName); err != nil {
		return fmt.Errorf("failed to enable %s: %w", serviceName, err)
	}

	// Start service
	if _, err := RunCommand("systemctl", "--user", "start", serviceName); err != nil {
		return fmt.Errorf("failed to start %s: %w", serviceName, err)
	}

	return nil
}

// GetServiceStatus returns the status of a systemd user service
func GetServiceStatus(serviceName string) (string, error) {
	output, err := RunCommand("systemctl", "--user", "is-active", serviceName)
	return strings.TrimSpace(output), err
}
