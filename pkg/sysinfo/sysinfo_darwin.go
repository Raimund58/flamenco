package sysinfo

// SPDX-License-Identifier: GPL-3.0-or-later

import (
	"fmt"
	"os/exec"
	"strings"
)

// canSymlink always returns true, as symlinking on non-Windows platforms is not
// hard.
func canSymlink() (bool, error) {
	return true, nil
}

// This implementation is inspired by the go-sysinfo library
// (https://github.com/elastic/go-sysinfo/blob/main/providers/darwin/os.go)

func description() (string, error) {
	productVersion, err := getProductVersion()
	if err != nil {
		return "macOS", err
	}

	// Get kernel version
	kernelVersion, err := getKernelVersion()
	if err != nil {
		return fmt.Sprintf("macOS %s", productVersion), err
	}

	description := fmt.Sprintf("macOS %s (%s)", productVersion, kernelVersion)
	return description, nil
}

func getProductVersion() (string, error) {

	cmd := exec.Command("sw_vers", "-productVersion")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get Product version: %w", err)
	}

	macVersion := strings.TrimSpace(string(output))
	return macVersion, nil
}

func getKernelVersion() (string, error) {
	cmd := exec.Command("uname", "-r")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get kernel version: %w", err)
	}

	kernelVersion := strings.TrimSpace(string(output))
	return kernelVersion, nil
}
