package fetcher

import (
	"fmt"
	"path/filepath"
)

func Run() error {
	var manifest VersionManifest
	if err := getJSON("https://piston-meta.mojang.com/mc/game/version_manifest_v2.json", &manifest); err != nil {
		return fmt.Errorf("fetch Minecraft versions: %w", err)
	}

	fmt.Println("Latest release:", manifest.Latest.Release)
	fmt.Println("Recent releases:", latestReleaseIDs(manifest.Versions, 5))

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
		return fmt.Errorf("fetch Java 21: %w", err)
	}
	if len(builds) > 0 {
		fmt.Println("Java:", builds[0].ReleaseName)
		fmt.Println("Download:", builds[0].Binary.Package.Link)
	}

	const versionID = "1.21.4"
	detailsURL, ok := findVersionURL(manifest, versionID)
	if !ok {
		return fmt.Errorf("Minecraft version not found: %s", versionID)
	}

	var details VersionDetails
	if err := getJSON(detailsURL, &details); err != nil {
		return fmt.Errorf("fetch details for Minecraft %s: %w", versionID, err)
	}

	jarPath := filepath.Join("servers", versionID, "server.jar")
	if err := downloadFile(details.Downloads.Server.URL, jarPath); err != nil {
		return fmt.Errorf("download Minecraft server %s: %w", versionID, err)
	}
	fmt.Println("Saved server jar to", jarPath)
	return nil
}

func latestReleaseIDs(versions []Version, limit int) []string {
	if limit <= 0 {
		return nil
	}

	releases := make([]string, 0, limit)
	for _, version := range versions {
		if version.Type != "release" {
			continue
		}
		releases = append(releases, version.ID)
		if len(releases) == limit {
			break
		}
	}
	return releases
}
