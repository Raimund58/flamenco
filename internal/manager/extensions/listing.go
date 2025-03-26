// Package extensions has web endpoints for acting like a Blender Extensions platform.
// See https://extensions.blender.org/ and https://developer.blender.org/docs/features/extensions/
package extensions

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"projects.blender.org/studio/flamenco/internal/appinfo"
	"projects.blender.org/studio/flamenco/pkg/website"
	"projects.blender.org/studio/flamenco/web"
)

type ListingResponse struct {
	Version   string         `json:"version"`
	Blocklist []string       `json:"blocklist"`
	Data      []ListingEntry `json:"data"`
}

type ListingEntry struct {
	ID                string   `json:"id"`
	SchemaVersion     string   `json:"schema_version"`
	Name              string   `json:"name"`
	Version           string   `json:"version"`
	Tagline           string   `json:"tagline"`
	ArchiveHash       string   `json:"archive_hash"`
	ArchiveSize       int      `json:"archive_size"`
	ArchiveURL        string   `json:"archive_url"`
	Type              string   `json:"type"`
	BlenderVersionMin string   `json:"blender_version_min"`
	Website           string   `json:"website"`
	Maintainer        string   `json:"maintainer"`
	License           []string `json:"license"`
	Tags              []string `json:"tags"`
}

// addonVersion returns a suitable version number for the Blender add-on.
// This API requires a three-digit (X.Y.Z) semantic version, while Flamenco
// typically only uses two (X.Y) as a short-hand for (X.Y.0).
func addonVersion() string {

	appVersion := appinfo.ApplicationVersion

	parts := strings.SplitN(appVersion, "-", 2)
	var version, suffix string
	switch len(parts) {
	case 0:
		panic(fmt.Sprintf("Version %q is empty?", appVersion))
	case 1:
		version = parts[0]
	case 2:
		version = parts[0]
		suffix = parts[1]
	default:
		panic(fmt.Sprintf("Version %q has too many `-`-delimited parts", appVersion))
	}

	versionParts := strings.Split(version, ".")
	switch len(versionParts) {
	case 0, 1:
		panic(fmt.Sprintf("Version %q has too few `.`-delimited parts", appVersion))
	case 2:
		versionParts = append(versionParts, "0")
	default:
		versionParts = versionParts[:3]
	}

	addonVersion := strings.Join(versionParts, ".")
	if suffix != "" {
		addonVersion = addonVersion + "-" + suffix
	}

	if appinfo.ShouldPresentGithash() {
		addonVersion = addonVersion + "+" + appinfo.ApplicationGitHash
	}

	return addonVersion

}

// ListingAPI acts as the listing of an extensions repository, only serving the self-hosted Flamenco add-on.
func ListingAPI(e echo.Context) error {

	// AddonPath returns the path to the Flamenco add-on ZIP file.
	servingPath := web.AddonPath()

	// instead of IP, we use the host and protocol from the request
	userHost := e.Request().Host
	userProtocol := strings.Split(e.Request().Proto, "/")[0]
	userIp := strings.ToLower(userProtocol) + "://" + userHost

	// FlamencoAddonMetaData returns the SHA256 sum and size of the Flamenco add-on ZIP file.
	metaData := web.AddonMetaData
	sum, size, err := metaData.Sum, metaData.Size, metaData.Error

	if err != nil {
		return e.JSON(http.StatusInternalServerError, "There is something wrong here")
	}

	flamencoAddon := ListingEntry{
		ID:                "flamenco",
		SchemaVersion:     "1.0.0",
		Name:              appinfo.FormattedApplicationInfo(),
		Version:           addonVersion(),
		Tagline:           fmt.Sprintf("%s client for Blender", appinfo.ApplicationName),
		ArchiveHash:       fmt.Sprintf("sha256:%s", sum),
		ArchiveSize:       size,
		ArchiveURL:        fmt.Sprintf("%s%s", userIp, servingPath),
		Type:              "add-on",
		BlenderVersionMin: "4.2.0", // TODO: get from some other place, for example the add-on's own files.
		Website:           website.MainURL,
		Maintainer:        fmt.Sprintf("%s Team", appinfo.ApplicationName),
		License:           []string{"SPDX:GPL-3.0-or-later"},
		Tags:              []string{"System"},
	}

	listing := ListingResponse{
		Version:   "v1",
		Blocklist: []string{},
		Data:      []ListingEntry{flamencoAddon},
	}
	return e.JSON(http.StatusOK, listing)
}
