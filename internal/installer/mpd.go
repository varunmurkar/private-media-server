package installer

import (
	"fmt"
	"path/filepath"

	"github.com/varun/mpd-installer/internal/util"
)

// InstallMPD installs and configures MPD
func InstallMPD() error {
	pm := util.DetectPackageManager()

	// Check if already installed
	if util.CommandExists("mpd") {
		return nil // Already installed
	}

	// Install based on package manager
	switch pm {
	case util.PackageManagerApt:
		return util.RunCommandSudo("apt", "install", "-y", "mpd")
	case util.PackageManagerPacman:
		return util.RunCommandSudo("pacman", "-S", "--noconfirm", "mpd")
	case util.PackageManagerDnf:
		return util.RunCommandSudo("dnf", "install", "-y", "mpd")
	case util.PackageManagerZypper:
		return util.RunCommandSudo("zypper", "install", "-y", "mpd")
	default:
		return fmt.Errorf("unsupported package manager")
	}
}

// SetupMPDDirectories creates necessary MPD directories
func SetupMPDDirectories() error {
	configDir := util.GetConfigDir()
	mpdDir := filepath.Join(configDir, "mpd")

	dirs := []string{
		mpdDir,
		filepath.Join(mpdDir, "playlists"),
	}

	for _, dir := range dirs {
		if err := util.EnsureDir(dir); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	return nil
}

// StartMPDService enables and starts the MPD user service
func StartMPDService() error {
	if !util.IsSystemdAvailable() {
		return fmt.Errorf("systemd not available")
	}

	// Create systemd user directory if it doesn't exist
	systemdDir := filepath.Join(util.GetConfigDir(), "systemd", "user")
	if err := util.EnsureDir(systemdDir); err != nil {
		return err
	}

	// Enable and start MPD service
	return util.EnableUserService("mpd.service")
}

// GetMPDStatus returns the current status of MPD
func GetMPDStatus() (string, error) {
	return util.GetServiceStatus("mpd.service")
}
