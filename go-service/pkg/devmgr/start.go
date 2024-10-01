package devmgr

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// LaunchProgram attempts to start an application by querying the registry and using cmd start.
func LaunchProgram(programName string) error {
	// First check if it is a system or built-in app
	err := launchSpecialApp(programName)
	if err == nil {
		return nil
	}

	// If it's not a built-in app, search in the registry for installed apps
	appPath, err := findProgramInRegistry(programName)
	if err != nil {
		// If not found in the registry, try to launch directly using cmd start
		cmd := exec.Command("cmd", "/C", "start", programName)
		err := cmd.Run()
		if err != nil {
			return fmt.Errorf("failed to launch program: %s", err)
		}
		return nil
	}

	// If found in the registry, launch the program using its full path
	cmd := exec.Command(appPath)
	err = cmd.Start()
	if err != nil {
		return fmt.Errorf("failed to launch program from registry: %s", err)
	}
	return nil
}

// launchSpecialApp handles launching built-in system apps like Edge, Settings, etc.
func launchSpecialApp(programName string) error {
	switch strings.ToLower(programName) {
	case "edge", "microsoft edge":
		return exec.Command("cmd", "/C", "start", "microsoft-edge:").Run()
	case "settings":
		return exec.Command("cmd", "/C", "start", "ms-settings:").Run()
	default:
		return errors.New("not a special app")
	}
}

// findProgramInRegistry searches the Windows registry for installed programs by name.
func findProgramInRegistry(programName string) (string, error) {
	// Open the registry key where installed programs are listed
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths`, registry.READ)
	if err != nil {
		return "", err
	}
	defer key.Close()

	// Open the subkey corresponding to the program name
	subKeyPath := programName + ".exe"
	subKey, err := registry.OpenKey(key, subKeyPath, registry.READ)
	if err != nil {
		return "", errors.New("program not found in registry")
	}
	defer subKey.Close()

	// Retrieve the path of the executable
	appPath, _, err := subKey.GetStringValue("")
	if err != nil {
		return "", errors.New("failed to retrieve program path from registry")
	}

	return appPath, nil
}
