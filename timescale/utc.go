// SPDX-License-Identifier: LGPL-3.0-or-later

package timescale

import (
	"fmt"
	"strings"
	"time"

	"go.one-one.info/calendar"
)

// UTC is a Gregorian UTC reading with integer ten-millionths of its second.
// Unlike time.Time it preserves second 60, including historical fractional
// insertions. It has no monotonic component or implicit timezone. The zero
// value is invalid. Use civil.Time for other calendars, scales and offsets.
// Canonical instants are still Ticks; these fields are a view of that scalar.
type UTC struct {
	Date                    calendar.Date
	Hours, Minutes, Seconds uint8
	Dus                     uint32
}

func (u UTC) IsZero() bool { return u == (UTC{}) }

// Before orders UTC field readings without normalizing an insertion into the
// following minute. Both arguments must have valid Gregorian date fields.
func (u UTC) Before(v UTC) bool {
	a, b := u.Date.RataDie(), v.Date.RataDie()
	if a != b {
		return a < b
	}
	if u.Hours != v.Hours {
		return u.Hours < v.Hours
	}
	if u.Minutes != v.Minutes {
		return u.Minutes < v.Minutes
	}
	if u.Seconds != v.Seconds {
		return u.Seconds < v.Seconds
	}
	return u.Dus < v.Dus
}

func (u UTC) Equal(v UTC) bool { return u == v }

func (u UTC) String() string {
	year := calendar.AstronomicalYear(u.Date.Era(), u.Date.Year())
	y := fmt.Sprintf("%04d", year)
	if year < 0 {
		y = fmt.Sprintf("-%04d", -year)
	}
	fraction := ""
	if u.Dus != 0 {
		fraction = "." + strings.TrimRight(fmt.Sprintf("%07d", u.Dus), "0")
	}
	return fmt.Sprintf("%s-%02d-%02dT%02d:%02d:%02d%sZ", y, u.Date.Month(), u.Date.Day(), u.Hours, u.Minutes, u.Seconds, fraction)
}

// UTCFromTime is the explicit OS/stdlib boundary. Sub-100ns precision is
// truncated, as at the C clock boundary. A removed historical reading fails.
func UTCFromTime(t time.Time) (UTC, error) {
	t = t.UTC()
	era, year := calendar.FromAstronomicalYear(int64(t.Year()))
	d, err := calendar.New(calendar.Gregorian, era, year, uint8(t.Month()), uint8(t.Day()))
	if err != nil {
		return UTC{}, err
	}
	u := UTC{Date: d, Hours: uint8(t.Hour()), Minutes: uint8(t.Minute()), Seconds: uint8(t.Second()), Dus: uint32(t.Nanosecond() / 100)}
	if _, err := FromUTC(u); err != nil {
		return UTC{}, err
	}
	return u, nil
}

// Time converts valid UTC fields to time.Time, refusing an inserted second
// instead of silently changing its date/minute. It does not check data expiry.
func (u UTC) Time() (time.Time, error) {
	if _, err := FromUTC(u); err != nil {
		return time.Time{}, err
	}
	if u.Seconds == 60 {
		return time.Time{}, ErrUTCRepresentation
	}
	y := calendar.AstronomicalYear(u.Date.Era(), u.Date.Year())
	return time.Date(int(y), time.Month(u.Date.Month()), int(u.Date.Day()), int(u.Hours), int(u.Minutes), int(u.Seconds), int(u.Dus)*100, time.UTC), nil
}

// FromTime and ToTime are explicit external adapters. Our own UTC fields,
// not time.Time, are the public FromUTC/ToUTC representation.
func FromTime(t time.Time) (Ticks, error) {
	u, err := UTCFromTime(t)
	if err != nil {
		return 0, err
	}
	return FromUTC(u)
}

func ToTime(t Ticks) (time.Time, error) { return ToUTC(t).Time() }

func FromTimeChecked(t time.Time) (Ticks, error) {
	u, err := UTCFromTime(t)
	if err != nil {
		return 0, err
	}
	return FromUTCChecked(u)
}

func ToTimeChecked(t Ticks) (time.Time, error) {
	u, err := ToUTCChecked(t)
	if err != nil {
		return time.Time{}, err
	}
	return u.Time()
}
