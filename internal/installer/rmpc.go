package installer

import (
	"fmt"
	"path/filepath"

	"github.com/varun/mpd-installer/internal/util"
)

// InstallRMPC installs RMPC (Rusty Music Player Client)
func InstallRMPC() error {
	pm := util.DetectPackageManager()

	// Check if already installed
	if util.CommandExists("rmpc") {
		return nil // Already installed
	}

	// Try to install from package manager first
	var err error
	switch pm {
	case util.PackageManagerPacman:
		// RMPC is available in AUR for Arch
		if util.CommandExists("yay") {
			if _, err = util.RunCommand("yay", "-S", "--noconfirm", "rmpc"); err == nil {
				return nil
			}
		}
		if util.CommandExists("paru") {
			if _, err = util.RunCommand("paru", "-S", "--noconfirm", "rmpc"); err == nil {
				return nil
			}
		}
	}

	// If package manager installation failed, try cargo
	if util.CommandExists("cargo") {
		return installRMPCFromCargo()
	}

	return fmt.Errorf("RMPC not available via package manager and cargo not found. Please install cargo or download RMPC binary manually")
}

// installRMPCFromCargo installs RMPC using cargo
func installRMPCFromCargo() error {
	fmt.Println("Installing RMPC from source using cargo (this may take a few minutes)...")
	_, err := util.RunCommand("cargo", "install", "rmpc")
	return err
}

// SetupRMPCDirectories creates necessary RMPC directories
func SetupRMPCDirectories() error {
	configDir := util.GetConfigDir()
	rmpcDir := filepath.Join(configDir, "rmpc")

	if err := util.EnsureDir(rmpcDir); err != nil {
		return fmt.Errorf("failed to create RMPC directory: %w", err)
	}

	return nil
}

// IsRMPCInstalled checks if RMPC is installed
func IsRMPCInstalled() bool {
	return util.CommandExists("rmpc")
}
