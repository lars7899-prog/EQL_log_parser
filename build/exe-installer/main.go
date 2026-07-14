package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed payload/**
var payload embed.FS

const (
	appName = "EQL Log Parser"
	exeName = "EQL-Log-Parser.exe"
)

func main() {
	installDir, err := defaultInstallDir()
	if err != nil {
		fatal(err)
	}

	if err := installPayload(installDir); err != nil {
		fatal(err)
	}

	exePath := filepath.Join(installDir, exeName)
	if err := createShortcuts(exePath, installDir); err != nil {
		fmt.Fprintf(os.Stderr, "Installed, but shortcut creation failed: %v\n", err)
		fmt.Fprintf(os.Stderr, "Run the app from: %s\n", exePath)
		os.Exit(2)
	}

	fmt.Printf("%s installed successfully.\n", appName)
	fmt.Printf("Run it from the Desktop or Start Menu shortcut.\n")
}

func defaultInstallDir() (string, error) {
	base := os.Getenv("LOCALAPPDATA")
	if strings.TrimSpace(base) == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find user profile: %w", err)
		}
		base = filepath.Join(home, "AppData", "Local")
	}
	return filepath.Join(base, appName), nil
}

func installPayload(installDir string) error {
	return fs.WalkDir(payload, "payload", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}

		relative := strings.TrimPrefix(path, "payload/")
		relative = strings.TrimPrefix(relative, "payload\\")
		relative = strings.ReplaceAll(relative, "\\", "/")
		switch {
		case strings.HasPrefix(relative, "app/"):
			relative = strings.TrimPrefix(relative, "app/")
		case strings.HasPrefix(relative, "data/"):
		default:
			return nil
		}

		destination := filepath.Join(installDir, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
			return fmt.Errorf("create directory for %s: %w", destination, err)
		}

		contents, err := payload.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read embedded %s: %w", path, err)
		}
		if err := os.WriteFile(destination, contents, 0644); err != nil {
			return fmt.Errorf("write %s: %w", destination, err)
		}
		return nil
	})
}

func createShortcuts(exePath string, workingDir string) error {
	desktopShortcut, err := desktopShortcutPath()
	if err != nil {
		return err
	}
	startMenuShortcut, err := startMenuShortcutPath()
	if err != nil {
		return err
	}
	logPath := filepath.Join(workingDir, "install.log")
	scriptPath := filepath.Join(workingDir, "create-shortcuts.ps1")

	script := `
$target = $args[0]
$workingDir = $args[1]
$desktopShortcut = $args[2]
$startMenuShortcut = $args[3]
$name = $args[4]
$logPath = $args[5]
$shell = New-Object -ComObject WScript.Shell
$shortcutPaths = @(
    $desktopShortcut,
    $startMenuShortcut
)
foreach ($path in $shortcutPaths) {
    $parent = Split-Path -Parent $path
    if (-not (Test-Path -LiteralPath $parent)) {
        New-Item -ItemType Directory -Path $parent -Force | Out-Null
    }
    $shortcut = $shell.CreateShortcut($path)
    $shortcut.TargetPath = $target
    $shortcut.WorkingDirectory = $workingDir
    $shortcut.Description = $name
    $shortcut.Save()
    if (-not (Test-Path -LiteralPath $path)) {
        throw "Shortcut was not created: $path"
    }
}
@("Created shortcuts:", $desktopShortcut, $startMenuShortcut) | Set-Content -LiteralPath $logPath -Encoding UTF8
`
	if err := os.WriteFile(scriptPath, []byte(script), 0644); err != nil {
		return fmt.Errorf("write shortcut script: %w", err)
	}
	defer os.Remove(scriptPath)

	command := exec.Command(
		"powershell.exe",
		"-NoProfile",
		"-ExecutionPolicy",
		"Bypass",
		"-File",
		scriptPath,
		exePath,
		workingDir,
		desktopShortcut,
		startMenuShortcut,
		appName,
		logPath,
	)
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func desktopShortcutPath() (string, error) {
	if desktop := strings.TrimSpace(os.Getenv("USERPROFILE")); desktop != "" {
		return filepath.Join(desktop, "Desktop", appName+".lnk"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find desktop directory: %w", err)
	}
	return filepath.Join(home, "Desktop", appName+".lnk"), nil
}

func startMenuShortcutPath() (string, error) {
	appData := strings.TrimSpace(os.Getenv("APPDATA"))
	if appData == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find start menu directory: %w", err)
		}
		appData = filepath.Join(home, "AppData", "Roaming")
	}
	return filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", appName+".lnk"), nil
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "Install failed: %v\n", err)
	os.Exit(1)
}
