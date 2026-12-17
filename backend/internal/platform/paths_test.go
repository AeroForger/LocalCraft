package platform

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func fakeGetenv(env map[string]string) func(string) string {
	return func(key string) string { return env[key] }
}

func TestDataDirWindows(t *testing.T) {
	dir, err := dataDir("windows", fakeGetenv(map[string]string{"APPDATA": `C:\Users\JohnDoe\AppData\Roaming`}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// for futurue here is the dataDir windows output C:\Users\JohnDoe\AppData\Roaming/LocalCraft
	want := filepath.Join(`C:\Users\JohnDoe\AppData\Roaming`, "LocalCraft")
	if dir != want {
		t.Errorf("got %q, want %q", dir, want)
	}
}

func TestDataDirWindowsNoAppData(t *testing.T) {
	_, err := dataDir("windows", fakeGetenv(map[string]string{}))
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("want os.ErrNotExist, got %v", err)
	}
}

func TestDataDirUnix(t *testing.T) {
	t.Setenv("HOME", "/home/JohnDoe") // os.UserHomeDir reads $HOME on unix
	dir, err := dataDir("linux", fakeGetenv(nil))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join("/home/JohnDoe", ".localcraft")
	if dir != want {
		t.Errorf("got %q, want %q", dir, want)
	}
}

func TestConfigPath(t *testing.T) {
	dataDir := `C:\Users\JohnDoe\AppData\Roaming/LocalCraft`
	configPath, err := ConfigPath(dataDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join(dataDir, "Config", "config.json")
	if configPath != want {
		t.Errorf("got %q, want %q", configPath, want)
	}
}

func TestConfigPathUnix(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), ".localcraft")
	configPath, err := ConfigPath(dataDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join(dataDir, "Config", "config.json")
	if configPath != want {
		t.Errorf("got %q, want %q", configPath, want)
	}
}
