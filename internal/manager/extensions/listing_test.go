package extensions

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"projects.blender.org/studio/flamenco/internal/appinfo"
)

func TestAddonVersion(t *testing.T) {
	{ // Restore the appinfo variables after the test is done.
		appVersion := appinfo.ApplicationVersion
		releaseCycle := appinfo.ReleaseCycle
		gitHash := appinfo.ApplicationGitHash
		defer func() {
			appinfo.ApplicationVersion = appVersion
			appinfo.ReleaseCycle = releaseCycle
			appinfo.ApplicationGitHash = gitHash
		}()
	}

	test := func(appVersion, releaseCycle, gitHash string) string {
		appinfo.ApplicationVersion = appVersion
		appinfo.ReleaseCycle = releaseCycle
		appinfo.ApplicationGitHash = gitHash
		return addonVersion()
	}

	assert.Equal(t, "3.7.0", test("3.7", "release", "123456"))
	assert.Equal(t, "3.7.0", test("3.7.0", "release", "123456"))
	assert.Equal(t, "3.7.1", test("3.7.1", "release", "123456"))
	assert.Equal(t, "3.7.1-rc1", test("3.7.1-rc1", "rc", "123456"))
	assert.Equal(t, "3.7.0-alpha2+123456", test("3.7-alpha2", "alpha", "123456"))
	assert.Equal(t, "3.7.2-beta2+123456", test("3.7.2-beta2", "beta", "123456"))
}
