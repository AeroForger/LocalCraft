package platform

import (
	"os"
	"path/filepath"
	"runtime"
)

func DataDir() (string, error) {
	if runtime.GOOS == "windows" {
		appData := os.Getenv("APPDATA")
		if appData == "" {
			return "", os.ErrNotExist
		}
		return filepath.Join(appData, "LocalCraft"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".localcraft"), nil
}
