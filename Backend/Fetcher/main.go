package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

var client = &http.Client{Timeout: 15 * time.Second}

// Mojang version manifest
type VersionManifest struct {
	Latest struct {
		Release  string `json:"release"`
		Snapshot string `json:"snapshot"`
	} `json:"latest"`
	Versions []struct {
		ID   string `json:"id"`
		Type string `json:"type"`
		URL  string `json:"url"`
	} `json:"versions"`
}

func getJSON(url string, target any) error {
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", "Github.com/AeroForger/LocalCraft")

	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(response.Body)
		return fmt.Errorf("%s returned %d: %s", url, response.StatusCode, body)
	}
	return json.NewDecoder(response.Body).Decode(target)
}

func main() {
	// 1. Minecraft versions
	var manifest VersionManifest
	if err := getJSON("https://piston-meta.mojang.com/mc/game/version_manifest_v2.json", &manifest); err != nil {
		panic(err)
	}
	fmt.Println("Latest release:", manifest.Latest.Release)
	var releases []string
	for _, v := range manifest.Versions {
		if v.Type == "release" {
			releases = append(releases, v.ID)
			if len(releases) == 5 {
				break
			}
		}
	}
	fmt.Println("Recent releases:", releases)

	// 2. Java 21 from Adoptium (returns a list of builds)
	var builds []struct {
		Binary struct {
			ImageType string `json:"image_type"`
			Package   struct {
				Link string `json:"link"`
				Name string `json:"name"`
			} `json:"package"`
		} `json:"binary"`
		ReleaseName string `json:"release_name"`
	}
	adoptiumURL := "https://api.adoptium.net/v3/assets/latest/21/hotspot?architecture=x64&os=linux&image_type=jdk"
	if err := getJSON(adoptiumURL, &builds); err != nil {
		panic(err)
	}
	if len(builds) > 0 {
		fmt.Println("Java:", builds[0].ReleaseName)
		fmt.Println("Download:", builds[0].Binary.Package.Link)
	}
}
