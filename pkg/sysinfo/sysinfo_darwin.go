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
		return "macOS", nil
	}
	var si SystemVersionInfo
	_, err = plist.Unmarshal(data, &si)
	if err != nil {
		return "macOS", fmt.Errorf("failed to decode plist: %w", err)
	}
	if si.ProductVersion == "" {
		return "macOS", fmt.Errorf("ProductVersion not found in plist")
	}

	if buildVersion != "" {
		return fmt.Sprintf("macOS %s (%s)", productVersion, buildVersion), nil
	}
	return fmt.Sprintf("macOS %s", productVersion), nil
}
