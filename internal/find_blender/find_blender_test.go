package find_blender

// SPDX-License-Identifier: GPL-3.0-or-later

import (
	"context"
	"flag"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
)

var withBlender = flag.Bool("withBlender", false, "run test that requires Blender to be installed")

func TestGetBlenderVersion(t *testing.T) {
	if !*withBlender {
		t.Skip("skipping test, -withBlender arg not passed")
	}

	path, err := exec.LookPath("blender")
	if err != nil {
		path, err = fileAssociation()
		if !assert.NoError(t, err) {
			t.Fatal("running with -withBlender requires having a `blender` command on $PATH or a file association to .blend files")
		}
	}

	ctx := context.Background()

	// Try finding version from "/path/to/blender":
	version, err := getBlenderVersion(ctx, path)
	if assert.NoError(t, err) {
		assert.Contains(t, version, "Blender")
		assert.NotContains(t, version, "\n", "Everything after the first newline should be skipped")
		assert.NotContains(t, version, "\r", "Everything after the first line feed should be skipped")
	}

	// Try non-existing executable:
	version, err = getBlenderVersion(ctx, "This-Blender-Executable-Does-Not-Exist")
	assert.ErrorIs(t, err, exec.ErrNotFound)
	assert.Empty(t, version)
}

func TestGetBlenderCommandFromEnvironment(t *testing.T) {

	// If the environment variable is unset or empty, we expect an empty string
	err := os.Unsetenv(BlenderPathEnvVariable)
	assert.NoError(t, err, "Could not clear blender executable from environment")
	path := EnvironmentVariable()
	assert.Equal(t, "", path)

	err = os.Setenv(BlenderPathEnvVariable, "")
	assert.NoError(t, err, "Could not set blender executable in environment")
	path = EnvironmentVariable()
	assert.Equal(t, "", path)

	// Try finding the blender path in the environment variable
	envExe := `D:\Blender_3.2_stable\blender.exe`
	err = os.Setenv(BlenderPathEnvVariable, envExe)
	assert.NoError(t, err, "Could not set blender executable in environment")
	path = EnvironmentVariable()
	assert.Equal(t, envExe, path)
}
