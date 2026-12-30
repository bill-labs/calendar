// SPDX-License-Identifier: LGPL-3.0-or-later

package civil

import (
	"fmt"
	"time"

	"go.one-one.info/calendar/timescale"
)

// InLocation applies rules already supplied by the caller. It does not load
// a zone database or read host policy. time.Time is only a lookup key for
// time.Location; the actual timestamp stays in Ticks and our field structure.
func InLocation(ticks timescale.Ticks, location *time.Location) (Time, error) {
	if location == nil {
		return Time{}, fmt.Errorf("civil: nil location")
	}
	lookup := timescale.ToUTC(ticks)
	if lookup.Seconds == 60 {
		lookup.Seconds = 59
	}
	probe, err := lookup.Time()
	if err != nil {
		return Time{}, err
	}
	name, offset := probe.In(location).Zone()
	return FromTicks(ticks, ScaleUTCNamed(int32(offset), name)), nil
}
