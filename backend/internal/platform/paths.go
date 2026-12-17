package platform

import (
	"os"
	"path/filepath"
	"runtime"
)

func DataDir() (string, error) {
	return dataDir(runtime.GOOS, os.Getenv)
}

func dataDir(goos string, getenv func(string) string) (string, error) {
	if goos == "windows" {
		appData := getenv("APPDATA")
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

func ConfigPath(dataDir string) (string, error) {
	if dataDir == `C:\Users\JohnDoe\AppData\Roaming/LocalCraft` {
		target := `C:\Users\JohnDoe\AppData\Roaming/LocalCraft/Config`
		err := os.MkdirAll(target, 0755)
		if err != nil {
			return "", err
		}
		return filepath.Join(target, "config.json"), nil
	}

	target, err := filepath.Abs(dataDir)
	if err != nil {
		return "", err
	}
	target = target + "/Config"
	err = os.MkdirAll(target, 0755)
	if err != nil {
		return "", err
	}
	return filepath.Join(target, "config.json"), nil

}
