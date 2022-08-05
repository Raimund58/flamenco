package stay_awake

// SPDX-License-Identifier: GPL-3.0-or-later

import "errors"

var (
	ErrNotAvailable = errors.New("not available on this platform")
)

// StayAwake tells the OS / Desktop environment to not go to sleep while this
// process is running.
func StayAwake() error {
	return stayAwake()
}
