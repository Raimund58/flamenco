package sysinfo

// SPDX-License-Identifier: GPL-3.0-or-later

import (
	"fmt"

	"github.com/elastic/go-sysinfo"
)

// canSymlink always returns true, as symlinking on non-Windows platforms is not
// hard.
func canSymlink() (bool, error) {
    return true, nil
}

func description() (string, error) {
    host, err := sysinfo.Host()
    if err != nil {
        return "macOS", err
    }
    
    si := host.Info()
    description := fmt.Sprintf("macOS %s (%s)", 
        si.OS.Version,
        si.KernelVersion)
    
    return description, nil
}