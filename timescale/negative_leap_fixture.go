// SPDX-License-Identifier: LGPL-3.0-or-later

//go:build calendar_negative_leap

package timescale

// Test-only data build, deliberately outside the official coordination range.
// No public table mutator or synthetic transition enters ordinary builds.
func init() {
	leapSeconds = append(leapSeconds, leapSecondEntry{64029052836, 36, -1})
}
