package sysinfo

// SPDX-License-Identifier: GPL-3.0-or-later

import (
	"fmt"

	"golang.org/x/sys/windows/registry"
)

// canSymlink tries to determine whether the running system can use symbolic
// links, based on information from the Windows registry.
func canSymlink() (bool, error) {
	editionID, err := windowsEditionID()
	if err != nil {
		return false, fmt.Errorf("determining edition of Windows: %w", err)
	}

	switch editionID {
	case "Core":
		return isDeveloperModeActive(), nil
	default:
		// Other editions of Windows 10 need the `SeCreateSymbolicLinkPrivilege`
		// security policy enabled. I don't now how to check for this though. See
		// for more info:
		// https://learn.microsoft.com/en-us/windows/security/threat-protection/security-policy-settings/create-symbolic-links
		return true, nil
	}
}

func description() (string, error) {
	productName, err := registryReadString(
		`SOFTWARE\Microsoft\Windows NT\CurrentVersion`,
		"ProductName",
	)
	if err != nil {
		return "", err
	}

	editionID, err := windowsEditionID()
	if err != nil {
		return "", err
	}

	description := fmt.Sprintf("%s (%s)", productName, editionID)
	return description, nil
}

func windowsEditionID() (string, error) {
	// Values seen so far:
	// - "Professional"
	// - "Core"
	return registryReadString(
		`SOFTWARE\Microsoft\Windows NT\CurrentVersion`,
		"EditionID",
	)
}

func registryReadString(keyPath, valueName string) (string, error) {
	regkey, err := registry.OpenKey(
		registry.LOCAL_MACHINE,
		keyPath,
		registry.QUERY_VALUE)
	if err != nil {
		return "", fmt.Errorf("opening registry key %q: %w", keyPath, err)
	}
	defer regkey.Close()

	value, _, err := regkey.GetStringValue(valueName)
	if err != nil {
		return "", fmt.Errorf("reading registry key %q: %w", valueName, err)
	}

	return value, nil
}

// isDeveloperModeActive checks whether or not the developer mode is active on Windows 10.
// Returns false for prior Windows versions.
// see https://docs.microsoft.com/en-us/windows/uwp/get-started/enable-your-device-for-development
// Copied from https://github.com/golang/go/pull/24307/files
func isDeveloperModeActive() bool {
	key, err := registry.OpenKey(
		registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Windows\CurrentVersion\AppModelUnlock`,
		registry.READ)
	if err != nil {
		return false
	}

	val, _, err := key.GetIntegerValue("AllowDevelopmentWithoutDevLicense")
	if err != nil {
		return false
	}

	return val != 0
}
