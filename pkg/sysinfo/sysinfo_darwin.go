package sysinfo

// SPDX-License-Identifier: GPL-3.0-or-later

// This implementation is inspired by the go-sysinfo library (https://github.com/elastic/go-sysinfo/blob/main/providers/darwin/os.go)

import (
	"fmt"
	"os"

	"howett.net/plist"
)

const systemVersionPlist = "/System/Library/CoreServices/SystemVersion.plist"

type SystemVersionInfo struct {
	ProductVersion      string `plist:"ProductVersion"`
	ProductBuildVersion string `plist:"ProductBuildVersion"`
}

// canSymlink always returns true, as symlinking on non-Windows platforms is not
// hard.
func canSymlink() (bool, error) {
	return true, nil
}

func description() (string, error) {
	data, err := os.ReadFile(systemVersionPlist)
	if err != nil {
		return "macOS", fmt.Errorf("failed to read plist: %w", err)
	}
	var si SystemVersionInfo
	_, err = plist.Unmarshal(data, &si)
	if err != nil {
		return "macOS", fmt.Errorf("failed to decode plist: %w", err)
	}
	if si.ProductVersion == "" {
		return "macOS", fmt.Errorf("ProductVersion not found in plist")
	}
	if si.ProductBuildVersion != "" {
		return fmt.Sprintf("macOS %s (%s)", si.ProductVersion, si.ProductBuildVersion), nil
	}
	return fmt.Sprintf("macOS %s", si.ProductVersion), nil
}
