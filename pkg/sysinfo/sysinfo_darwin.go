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
		return "", fmt.Errorf("could not read system info file %s: %w", systemVersionPlist, err)
	}

	var plist PlistData
	if err := xml.Unmarshal(data, &plist); err != nil {
		return "", fmt.Errorf("could not read system info file %s: %w", systemVersionPlist, err)
	}

	var productName, productVersion, buildVersion string
	for i, key := range plist.Dict.Keys {
		if i >= len(plist.Dict.Strings) {
			break
		}
		switch key {
		case "ProductName":
			productName = plist.Dict.Strings[i]
		case "ProductVersion":
			productVersion = plist.Dict.Strings[i]
		case "ProductBuildVersion":
			buildVersion = plist.Dict.Strings[i]
		}
	}

	if productName == "" && productVersion == "" && buildVersion == "" {
		return "", fmt.Errorf("could not find any system information in %s", systemVersionPlist)
	}

	if productName == "" {
		productName = "macOS"
	}

	if productVersion != "" && buildVersion != "" {
		return fmt.Sprintf("%s %s (Build %s)", productName, productVersion, buildVersion), nil
	}

	if productVersion != "" {
		return fmt.Sprintf("%s %s", productName, productVersion), nil
	}

	return productName, nil
}