package sysinfo

// SPDX-License-Identifier: GPL-3.0-or-later

import (
	"encoding/xml"
	"fmt"
	"os"
)

const systemVersionPlist = "/System/Library/CoreServices/SystemVersion.plist"

type PlistData struct {
	XMLName xml.Name `xml:"plist"`
	Dict    Dict     `xml:"dict"`
}

type Dict struct {
	Keys    []string `xml:"key"`
	Strings []string `xml:"string"`
}

// canSymlink always returns true, as symlinking on non-Windows platforms is not hard.
func canSymlink() (bool, error) {
	return true, nil
}

func description() (string, error) {
	data, err := os.ReadFile(systemVersionPlist)
	if err != nil {
		return "macOS", fmt.Errorf("failed to read plist: %w", err)
	}

	var plist PlistData
	if err := xml.Unmarshal(data, &plist); err != nil {
		return "", fmt.Errorf("failed to parse plist: %w", err)
	}

	var productVersion, buildVersion string
	for i, key := range plist.Dict.Keys {
		if i < len(plist.Dict.Strings) {
			if key == "ProductVersion" {
				productVersion = plist.Dict.Strings[i]
			} else if key == "ProductBuildVersion" {
				buildVersion = plist.Dict.Strings[i]
			}
		}
	}

	if productVersion == "" {
		return "", fmt.Errorf("ProductVersion not found in plist")
	}

	if buildVersion != "" {
		return fmt.Sprintf("macOS %s (%s)", productVersion, buildVersion), nil
	}
	return fmt.Sprintf("macOS %s", productVersion), nil
}