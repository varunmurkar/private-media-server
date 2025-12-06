package installer

import (
	"fmt"

	"github.com/varun/mpd-installer/internal/util"
)

// InstallMPC installs the MPC command-line client
func InstallMPC() error {
	pm := util.DetectPackageManager()

	// Check if already installed
	if util.CommandExists("mpc") {
		return nil // Already installed
	}

	// Install based on package manager
	switch pm {
	case util.PackageManagerApt:
		return util.RunCommandSudo("apt", "install", "-y", "mpc")
	case util.PackageManagerPacman:
		return util.RunCommandSudo("pacman", "-S", "--noconfirm", "mpc")
	case util.PackageManagerDnf:
		return util.RunCommandSudo("dnf", "install", "-y", "mpc")
	case util.PackageManagerZypper:
		return util.RunCommandSudo("zypper", "install", "-y", "mpc")
	default:
		return fmt.Errorf("unsupported package manager")
	}
}
