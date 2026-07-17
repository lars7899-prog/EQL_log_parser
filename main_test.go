package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseLaunchModeDPSOverlay(t *testing.T) {
	mode := parseLaunchMode([]string{
		"--dps-overlay",
		"--log-path", `C:\Games\EverQuest Legends\Logs\eqlog_Test.txt`,
		"--after-raw-line-id", "417",
		"--overlay-control-file", `C:\Temp\eql-overlay.reset`,
		"--live-session",
	})
	if !mode.Overlay {
		t.Fatal("Overlay = false, want true")
	}
	if mode.LogPath != `C:\Games\EverQuest Legends\Logs\eqlog_Test.txt` {
		t.Fatalf("LogPath = %q", mode.LogPath)
	}
	if mode.AfterRawLineID != 417 {
		t.Fatalf("AfterRawLineID = %d, want 417", mode.AfterRawLineID)
	}
	if mode.ControlFile != `C:\Temp\eql-overlay.reset` {
		t.Fatalf("ControlFile = %q", mode.ControlFile)
	}
	if !mode.LiveSession {
		t.Fatal("LiveSession = false, want true")
	}
}

func TestRequestDPSOverlaySessionResetWritesControlFile(t *testing.T) {
	controlFile := filepath.Join(t.TempDir(), "overlay.reset")
	app := NewAppWithLaunchMode(LaunchMode{Overlay: true, ControlFile: controlFile, LiveSession: true})
	if err := app.RequestDPSOverlaySessionReset(); err != nil {
		t.Fatalf("RequestDPSOverlaySessionReset() error = %v", err)
	}
	if data, err := os.ReadFile(controlFile); err != nil || len(data) == 0 {
		t.Fatalf("control request data = %q, error = %v", data, err)
	}
}

func TestParseLaunchModeIgnoresInvalidRawLineID(t *testing.T) {
	mode := parseLaunchMode([]string{"--dps-overlay", "--after-raw-line-id", "invalid"})
	if mode.AfterRawLineID != 0 {
		t.Fatalf("AfterRawLineID = %d, want 0", mode.AfterRawLineID)
	}
}
