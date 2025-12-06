package installer

import (
	"fmt"

	"github.com/varun/mpd-installer/internal/util"
)

// InstallTerminal installs Kitty or Ghostty if not present
func InstallTerminal(preference string) (string, error) {
	// Check what's already installed
	if util.CommandExists("kitty") {
		return "kitty", nil
	}
	if util.CommandExists("ghostty") {
		return "ghostty", nil
	}

	// Nothing installed, try to install based on preference
	pm := util.DetectPackageManager()

	if preference == "kitty" || preference == "auto" {
		if err := installKitty(pm); err == nil {
			return "kitty", nil
		}
	}

	if preference == "ghostty" || preference == "auto" {
		if err := installGhostty(pm); err == nil {
			return "ghostty", nil
		}
	}

	return "none", fmt.Errorf("could not install terminal emulator")
}

// installKitty installs Kitty terminal
func installKitty(pm util.PackageManager) error {
	switch pm {
	case util.PackageManagerApt:
		return util.RunCommandSudo("apt", "install", "-y", "kitty")
	case util.PackageManagerPacman:
		return util.RunCommandSudo("pacman", "-S", "--noconfirm", "kitty")
	case util.PackageManagerDnf:
		return util.RunCommandSudo("dnf", "install", "-y", "kitty")
	case util.PackageManagerZypper:
		return util.RunCommandSudo("zypper", "install", "-y", "kitty")
	default:
		return fmt.Errorf("unsupported package manager")
	}
}

// installGhostty installs Ghostty terminal
func installGhostty(pm util.PackageManager) error {
	// Ghostty is newer and may not be in all repos
	switch pm {
	case util.PackageManagerPacman:
		// Try AUR helpers
		if util.CommandExists("yay") {
			_, err := util.RunCommand("yay", "-S", "--noconfirm", "ghostty")
			return err
		}
		if util.CommandExists("paru") {
			_, err := util.RunCommand("paru", "-S", "--noconfirm", "ghostty")
			return err
		}
	}

	return fmt.Errorf("ghostty not available for this system")
}
