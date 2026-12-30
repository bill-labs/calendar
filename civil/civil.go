// SPDX-License-Identifier: LGPL-3.0-or-later

// Package civil is a calendar date together with a time of day, tagged
// with the scale its fields are expressed in.
//
// It is the machine-facing half of presentation: Time.Format writes a C
// strftime layout in the C locale, so what it produces is a timestamp other
// software can parse. Words for people -- month and weekday names in a
// language -- are calendar/names, which is a different job with a different
// audience, and neither is built on the other.
package civil

import (
	"fmt"
	"time"

	"go.one-one.info/calendar"
	"go.one-one.info/calendar/timescale"
	sn "go.one-one.info/sn-go"
)

// Scale identifies which clock scale a Time value's Hours/Minutes/
// Seconds/Dus are expressed in -- ported from Refs/Rust/mod.rs's
// TimeScale enum.
type Scale struct {
	kind       scaleKind
	offsetSecs int32  // valid only when kind == scaleUTC
	name       string // optional zone abbreviation, e.g. "MSK"; "" if unknown
}

type scaleKind uint8

const (
	scaleTAI scaleKind = iota
	scaleGPST
	scaleUTC
)

// ScaleTAI is the raw atomic scale this package's Ticks counts in: no
// leap seconds, ever.
var ScaleTAI = Scale{kind: scaleTAI}

// ScaleGPST is GPS time: unlike UTC, a fixed 19s behind TAI at every
// instant since the GPS epoch (1980-01-06), with no leap seconds of its
// own.
var ScaleGPST = Scale{kind: scaleGPST}

// ScaleUTC returns the UTC scale at a fixed offset from true UTC
// (seconds, ISO-8601 sign convention: offset = local - UTC, so three
// hours east of Greenwich is ScaleUTC(3*3600)). ScaleUTC(0) is plain
// UTC. For sub-minute offsets, the local minute containing a positive leap
// second is numbered through 60 (TZif, RFC 9636 Appendix A). Its second 60
// need not be the physical UTC insertion.
func ScaleUTC(offsetSecs int32) Scale { return Scale{kind: scaleUTC, offsetSecs: offsetSecs} }

// ScaleUTCNamed is ScaleUTC with an explicit zone abbreviation attached
// (e.g. "MSK", "EST"), for Civil.Format's %Z. timescale never looks this up
// itself -- it has no notion of IANA tzdata, by design (see CLAUDE.md's
// single-source-of-truth note) -- so name only ever comes from a caller
// that already crossed the time.Location boundary (see FromTime).
func ScaleUTCNamed(offsetSecs int32, name string) Scale {
	return Scale{kind: scaleUTC, offsetSecs: offsetSecs, name: name}
}

func (s Scale) String() string {
	switch s.kind {
	case scaleTAI:
		return "TAI"
	case scaleGPST:
		return "GPST"
	default:
		return "UTC"
	}
}

// Time is a calendar date plus time-of-day, tagged with the Scale
// its time-of-day fields are expressed in -- this package's analogue of
// Refs/Rust/mod.rs's Time struct (collapsed from that file's separate
// TimeProvider trait: Go doesn't allow a type to implement an interface
// using the same method names as its own struct fields, which Date
// already uses for Year/Month/Day/Era).
type Time struct {
	Date    calendar.Date
	Hours   uint8
	Minutes uint8
	Seconds uint8
	Dus     uint32 // ten-millionths of the scale's second; 100ns on uniform scales
	Scale   Scale
}

// FromDate returns d at midnight, TAI -- enough to Format a bare date
// without naming a time of day.
func FromDate(d calendar.Date) Time { return Time{Date: d, Scale: ScaleTAI} }

// FromTime builds a Time directly from a Go time.Time, carrying whatever
// zone name and offset t.Zone() reports -- the presentation boundary for a
// caller that has already crossed into a civil time.Location (e.g.
// civil.FromTicks(ticks, civil.ScaleUTCNamed(offset, name))) and wants Time.Format's %Z/%z
// to reflect the real zone instead of staying blank. This module never
// consults tzdata itself; this only captures what the caller resolved.
//
// It returns an error for a t outside the calendar's supported year range,
// which time.Time can express and this module cannot.
// Go's uniform 0..59 fields are adjusted to TZif numbering when t falls
// after a UTC insertion inside an extended local minute.
func FromTime(t time.Time) (Time, error) {
	year := int64(t.Year())
	era := calendar.AnnoDomini
	if year <= 0 {
		era = calendar.BeforeChrist
		year = 1 - year
	}
	date, err := calendar.New(calendar.Gregorian, era, year, uint8(t.Month()), uint8(t.Day()))
	if err != nil {
		return Time{}, err
	}
	name, offset := t.Zone()
	c := Time{
		Date:    date,
		Hours:   uint8(t.Hour()),
		Minutes: uint8(t.Minute()),
		Seconds: uint8(t.Second()),
		Dus:     uint32(t.Nanosecond() / 100),
		Scale:   ScaleUTCNamed(int32(offset), name),
	}
	r := offset % 60
	if r < 0 {
		r += 60
	}
	utcSecond := t.UTC().Second()
	local := (int64(date.RataDie())-1)*86400 + int64(c.Hours)*3600 + int64(c.Minutes)*60 + int64(c.Seconds)
	utcMinute := local - int64(offset) - int64(utcSecond)
	if step := utcMinuteStep(utcMinute + 60); step < 0 &&
		int64(utcSecond)*int64(timescale.TicksPerSecond)+int64(c.Dus) >= 60*int64(timescale.TicksPerSecond)+step {
		return Time{}, fmt.Errorf("civil: UTC fraction removed by a historical phase step")
	}
	if r != 0 && utcSecond+r < 60 {
		if step := utcMinuteStep(utcMinute); step != 0 {
			progress := int64(c.Seconds)*int64(timescale.TicksPerSecond) + int64(c.Dus) + step
			c.Seconds, c.Dus = uint8(progress/int64(timescale.TicksPerSecond)), uint32(progress%int64(timescale.TicksPerSecond))
		}
	}
	return c, nil
}

// Weekday returns c's day of week, 0=Monday..6=Sunday.
func (c Time) Weekday() calendar.Weekday { return c.Date.Weekday() }

// zyear is c's signed astronomical year (1 BC -> 0, 2 BC -> -1, ...),
// the numbering ISO 8601 and this Format's %Y/%C/%y use.
func (c Time) zyear() int64 { return calendar.AstronomicalYear(c.Date.Era(), c.Date.Year()) }

func (c Time) hours12() uint8 {
	v := c.Hours
	if v > 12 {
		v -= 12
	}
	if v == 0 {
		v = 12
	}
	return v
}

func (c Time) dayOfYear() int64 { return c.Date.DayOfYear() }

// weekNumberUS implements the C strftime %U/%W "simple" week numbering
// (00-53: days before the year's first Sunday/Monday are week 00) --
// unlike %V's ISO week number (calendar.Date.ISOWeek), this never rolls a date
// into a neighboring year and always starts counting from week 00, not
// 01.
func (c Time) weekNumberUS(firstDayIsSunday bool) int64 {
	yday0 := c.dayOfYear() - 1
	wday := int64(c.Weekday()) // 0=Monday..6=Sunday
	if firstDayIsSunday {
		wday = (wday + 1) % 7 // 0=Sunday..6=Saturday
	}
	return (yday0 - wday + 7) / 7
}

// Ticks converts c to the raw TAI tick count it names, per its Scale.
// It returns an error if Seconds == 60 does not belong to an extended UTC
// local minute. With a sub-minute offset, that label can follow the physical
// UTC insertion; all seconds in the extended minute use TZif numbering.
// Invalid date/time fields and instants outside the tick range are rejected
// rather than normalized or wrapped. TAI and GPST never accept second 60.
func (c Time) Ticks() (timescale.Ticks, error) {
	if _, err := calendar.New(c.Date.System(), c.Date.Era(), c.Date.Year(), c.Date.Month(), c.Date.Day()); err != nil {
		return 0, fmt.Errorf("civil: invalid date: %w", err)
	}
	if c.Hours > 23 || c.Minutes > 59 || c.Seconds > 60 || c.Dus >= uint32(timescale.TicksPerSecond) ||
		(c.Scale.kind != scaleUTC && c.Seconds == 60) {
		return 0, fmt.Errorf("civil: time fields out of range")
	}
	days := int64(c.Date.RataDie())
	daysec := int64(c.Hours)*3600 + int64(c.Minutes)*60 + int64(c.Seconds)
	sec1 := (days-1)*86400 + daysec

	switch c.Scale.kind {
	case scaleTAI:
		return uniformTicks(sec1, c.Dus)
	case scaleGPST:
		return uniformTicks(sec1+19, c.Dus)
	default: // scaleUTC
		// utc2tai's offset parameter adds to secs, but ISO 8601's offset
		// is local-minus-UTC, so converting local->UTC subtracts it --
		// pass the negation. (Refs/Rust/mod.rs's Time::to_raw passes its
		// parsed offset un-negated into the equivalent call, inverting
		// the sign of every non-zero offset; not propagated here -- see
		// timescale.go's timeSplit doc comment for this package's policy on
		// Refs bugs.)
		// Apply the whole-minute part after widening (including MinInt32),
		// leaving the small remainder for timescale's extended-minute handling.
		offset := int64(c.Scale.offsetSecs)
		sec1 -= offset / 60 * 60
		ticks, ok := timescale.FromUTCFields(sec1, int64(c.Dus), -int32(offset%60), c.Seconds)
		if !ok {
			return 0, fmt.Errorf("civil: %v is not a valid instant", c)
		}
		return ticks, nil
	}
}

// Preserve the existing uniform-scale arithmetic, but refuse a value that
// cannot fit the tick scalar. A negative endpoint needs a non-overflowing
// product even when the complete sum is representable.
func uniformTicks(secs int64, dus uint32) (timescale.Ticks, error) {
	const unit = int64(timescale.TicksPerSecond)
	const minSec = sn.MinInt64/unit - 1
	const maxSec = sn.MaxInt64 / unit
	if secs < minSec || secs > maxSec ||
		(secs == minSec && int64(dus) < unit+sn.MinInt64%unit) ||
		(secs == maxSec && int64(dus) > sn.MaxInt64%unit) {
		return 0, fmt.Errorf("civil: instant outside the tick range")
	}
	if secs < 0 {
		return timescale.Ticks((secs+1)*unit - (unit - int64(dus))), nil
	}
	return timescale.Ticks(secs*unit + int64(dus)), nil
}

// Ask the existing scale seam for the final coordinate before this midnight
// or minute boundary. No coordination table is duplicated in civil. Ignore
// one-tick affine rounding and the artificial pre-model initial offset.
func utcMinuteStep(minute int64) int64 {
	end, ok := timescale.FromUTCFields(minute, 0, 0, 0)
	if !ok || end == timescale.Ticks(sn.MinInt64) {
		return 0
	}
	before, _ := timescale.UTCTicks(end - 1)
	step := int64(before) - minute*int64(timescale.TicksPerSecond) + 1
	if (step > 1 && step <= int64(timescale.TicksPerSecond)) ||
		(step < -1 && step >= -int64(timescale.TicksPerSecond)) {
		return step
	}
	return 0
}

// FromTicks decomposes the raw TAI tick count t into civil date/time
// fields on scale.
func FromTicks(t timescale.Ticks, scale Scale) Time {
	var sts timescale.Ticks
	var leapFlag int32
	var shift int64
	switch scale.kind {
	case scaleTAI:
		sts = t
	case scaleGPST:
		// Refs/Rust/mod.rs's Time::from_raw computes "ts - 19" directly
		// on the raw tick count for GPST, which only subtracts 19 ticks
		// (1.9us) instead of 19 seconds -- it doesn't round-trip against
		// its own to_raw (which correctly adds 19 to a whole-seconds
		// value before scaling to ticks). Apply 19 whole seconds to the
		// day/remainder pair below to actually invert Ticks() above.
		sts, shift = t, -19
	default: // scaleUTC
		utcTicks, lf := timescale.UTCTicks(t)
		sts, shift, leapFlag = utcTicks, int64(scale.offsetSecs), lf
	}
	// Apply the same scale shift to the day/remainder pair, rather than
	// materializing a shifted tick count that can overflow near either end.
	days, hh, mm, ss, dus := timescale.Fields(sts, timescale.LeapNone)
	if scale.kind == scaleUTC && scale.offsetSecs%60 != 0 {
		r := int64(scale.offsetSecs % 60)
		if r < 0 {
			r += 60
		}
		if leapFlag > 0 {
			leapFlag = timescale.LeapNone // insertion's local label is r, not 60
		} else if leapFlag == timescale.LeapNone && int64(ss)+r < 60 {
			minute := (int64(days)-1)*86400 + int64(hh)*3600 + int64(mm)*60
			if step := utcMinuteStep(minute); step != 0 {
				fraction := int64(dus) + step
				carry := fraction / int64(timescale.TicksPerSecond)
				fraction %= int64(timescale.TicksPerSecond)
				if fraction < 0 {
					fraction += int64(timescale.TicksPerSecond)
					carry--
				}
				shift += carry
				dus = uint32(fraction)
				if int64(ss)+r+carry == 60 {
					leapFlag = timescale.LeapInserted // render the local minute's end
				}
			}
		}
	}
	if shift != 0 || leapFlag != timescale.LeapNone {
		seconds := int64(hh)*3600 + int64(mm)*60 + int64(ss) + shift
		dayShift, remainder := seconds/86400, seconds%86400
		if remainder < 0 {
			dayShift--
			remainder += 86400
		}
		var leapDay calendar.RataDie
		leapDay, hh, mm, ss, dus = timescale.Fields(timescale.Ticks(remainder)*timescale.TicksPerSecond+timescale.Ticks(dus), leapFlag)
		days += calendar.RataDie(dayShift) + leapDay - 1
	}
	return Time{Date: days.In(calendar.Gregorian), Hours: hh, Minutes: mm, Seconds: ss, Dus: dus, Scale: scale}
}

func (c Time) String() string {
	return fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d %s", c.Date.Year(), c.Date.Month(), c.Date.Day(), c.Hours, c.Minutes, c.Seconds, c.Scale)
}

// TicksChecked applies the embedded coordination coverage to UTC views.
// Uniform scales require no UTC coordination data.
func (c Time) TicksChecked() (timescale.Ticks, error) {
	t, err := c.Ticks()
	if err != nil {
		return 0, err
	}
	if c.Scale.kind == scaleUTC {
		if _, err := timescale.ToUTCChecked(t); err != nil {
			return 0, err
		}
	}
	return t, nil
}

func FromTicksChecked(t timescale.Ticks, scale Scale) (Time, error) {
	if scale.kind == scaleUTC {
		if _, err := timescale.ToUTCChecked(t); err != nil {
			return Time{}, err
		}
	}
	return FromTicks(t, scale), nil
}

// ToTime crosses the stdlib boundary explicitly. It rejects actual UTC
// insertions even when a second-resolution local view labels one below 60.
func (c Time) ToTime() (time.Time, error) {
	t, err := c.Ticks()
	if err != nil {
		return time.Time{}, err
	}
	u, err := timescale.ToTime(t)
	if err != nil {
		return time.Time{}, err
	}
	if c.Scale.kind == scaleUTC {
		return u.In(time.FixedZone(c.Scale.name, int(c.Scale.offsetSecs))), nil
	}
	return u, nil
}
