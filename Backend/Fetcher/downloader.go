package fetcher

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

func findVersionURL(manifest VersionManifest, id string) (string, bool) {
	for _, version := range manifest.Versions {
		if version.ID == id {
			return version.URL, true
		}
	}
	return "", false
}

func downloadFile(url, destPath string) error {
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", "LocalCraft/0.1 AeroForger")

	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s returned %d", url, response.StatusCode)
	}

	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return err
	}
	file, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, response.Body)
	return err
}
