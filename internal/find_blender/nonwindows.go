//go:build !windows && !darwin

package find_blender

import (
	"os"

	"github.com/rs/zerolog/log"
)

// SPDX-License-Identifier: GPL-3.0-or-later

const (
	blenderExeName = "blender"

	// on linux systems, blender is installed using snap.
	// This means that the executable is stored in /snap/bin/<exe-name>. 
	defaultPath    = "/snap/bin/blender"
)

// fileAssociation isn't implemented on non-Windows platforms.

// TODO: impove fileAssociation function.
func fileAssociation() (string, error) {
	// TODO: find a better way to get the default path, such as
	// the one in the windows.go file. For now,
	// this is a TEMPORARY PATCH.
	if path := searchDefaultPaths(); len(path) != 0 {
		return path, nil
	}
	return "", ErrNotAvailable
}

// searchDefaultPaths search any available platform-specific default locations for Blender to be in.
// Returns the path of the blender executable, or an empty string if nothing is found.
func searchDefaultPaths() string {
	stat, err := os.Stat(defaultPath)

	switch {
	case os.IsNotExist(err):
		log.Warn().
			AnErr("cause", err).
			Str("path", defaultPath).
			Msg("default path does not exist, ignoring")
		return ""
	case err != nil:
		log.Warn().
			AnErr("cause", err).
			Str("path", defaultPath).
			Msg("could not check default path, ignoring")
		return ""
	case stat.IsDir():
		log.Warn().
			Str("path", defaultPath).
			Msg("expected Blender executable, but is a directory, ignoring")
		return ""
	}

	return defaultPath
}
