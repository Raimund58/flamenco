//go:build darwin

package stay_awake

// SPDX-License-Identifier: GPL-3.0-or-later

// stayAwake tells the OS / Desktop environment to not go to sleep while this
// process is running.
func stayAwake() error {
	return ErrNotAvailable
}
