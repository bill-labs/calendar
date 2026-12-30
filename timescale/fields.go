// SPDX-License-Identifier: LGPL-3.0-or-later

package timescale

import "go.one-one.info/calendar"

// The scale's field-level entry points. Everything here is a thin, typed
// wrapper over the ported conversion machinery below it, exported because
// calendar/civil stands on it: a civil reading is a date plus a time of day
// plus the scale the fields are expressed in, and turning that into a tick
// count -- or back -- is exactly these three operations.
//
// ToUTC/FromUTC use our UTC value. These lower-level functions also let
// civil express another calendar, scale or offset without time.Time.

// TicksPerSecond is the number of ticks in one second. TicksPerDay has
// always been exported; this is the same constant one rung down, and civil
// needs it to place a time of day within a day.
const TicksPerSecond Ticks = ticksPerSecond

// Leap flags: the second return of UTCTicks, and the second argument of
// Fields. A UTC reading can name a second that TAI does not have, or fail
// to name one that it does, and the flag is how that survives the
// conversion.
const (
	LeapNone     int32 = 0  // an ordinary second
	LeapInserted int32 = 1  // inside an inserted whole or historical fractional second
	LeapSkipped  int32 = -1 // legacy explicit Fields correction; no instant lies in a removed second
)

// FromUTCFields converts a UTC reading given as fields -- whole seconds
// since the epoch, the integer 100ns remainder within that second, an additive
// offset in seconds, and the nominal seconds field as the caller wrote it --
// to a TAI tick count. offsetSecs is UTC-minus-local, opposite to the usual
// ISO local-minus-UTC zone offset; it is added to secs.
//
// The seconds field is passed separately because it is the only way to tell
// a caller who wrote 23:59:60 from one who wrote 00:00:00. Sub-minute offsets
// use TZif's extended-local-minute numbering (RFC 9636, Appendix A), where
// second 60 can follow the actual UTC insertion. ok is false for second 60
// outside such a minute, invalid fields, or an unrepresentable tick count.
func FromUTCFields(secs, dus int64, offsetSecs int32, second uint8) (Ticks, bool) {
	ticks, ok := utc2tai(secs, dus, offsetSecs, second)
	return Ticks(ticks), ok
}

// UTCTicks converts a TAI tick count to the UTC tick count naming the same
// instant, plus the leap flag that says whether that UTC reading is inside
// an inserted or a skipped second.
func UTCTicks(t Ticks) (utc Ticks, leap int32) {
	u, lf := tai2utc(int64(t))
	return Ticks(u), lf
}

// Fields decomposes a tick count that is already on the wanted scale -- TAI
// directly, or the value UTCTicks returned -- into a linear day count and a
// time of day. leap is UTCTicks's flag and is what shifts the seconds field
// to 60 or 59; pass LeapNone for a TAI reading.
func Fields(t Ticks, leap int32) (rawDays calendar.RataDie, hh, mm, ss uint8, dus uint32) {
	d, hh, mm, ss, dus := timeSplit(int64(t), leap)
	return calendar.RataDie(d), hh, mm, ss, dus
}
