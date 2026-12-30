// SPDX-License-Identifier: LGPL-3.0-or-later

// Package timescale provides canonical integer TAI ticks, leap-preserving UTC
// fields and UTC/TAI coordination. Zoned UTC, TAI and GPST field views live in
// calendar/civil. Conversion does not read a clock or load timezone rules.
package timescale

import (
	"errors"
	"fmt"
	"time"

	"go.one-one.info/calendar"
	sn "go.one-one.info/sn-go"
)

// Ticks counts 100ns intervals ("deci-microseconds") since
// 0001-01-01 00:00:00.0000000 TAI, Gregorian calendar -- this package's
// epoch, and the fundamental unit the rest of the timekeeper module is
// built on.
type Ticks int64

const ticksPerSecond = 10_000_000
const ticksPerDay = 86400 * ticksPerSecond // 864,000,000,000

// TicksPerDay is the number of Ticks in one day on this package's linear
// TAI scale -- always exactly 86400 seconds' worth, since Ticks has no
// leap-second irregularity by construction (see calendar.RataDie).
const TicksPerDay Ticks = ticksPerDay

// FromDuration converts a time.Duration to the equivalent number of ticks,
// truncating any remainder smaller than one tick (100ns).
func FromDuration(d time.Duration) Ticks { return Ticks(d / 100) }

// ErrDurationRange identifies a tick interval that cannot be represented in
// time.Duration's narrower int64-nanosecond coordinate.
var ErrDurationRange = errors.New("timescale: tick interval outside time.Duration range")

// Duration converts a tick interval to time.Duration. It panics with
// ErrDurationRange if the result cannot fit. Use DurationChecked when an
// interval comes from input or is not already known to fit.
func (t Ticks) Duration() time.Duration {
	d, err := t.DurationChecked()
	if err != nil {
		panic(err)
	}
	return d
}

// DurationChecked converts a tick interval to time.Duration, returning zero
// and ErrDurationRange when the exact nanosecond count cannot fit. Check before
// multiplying; truncation toward zero gives the correct negative tick bound.
// This converts units, not an absolute timestamp into a duration since now.
func (t Ticks) DurationChecked() (time.Duration, error) {
	if t < Ticks(sn.MinInt64/100) || t > Ticks(sn.MaxInt64/100) {
		return 0, ErrDurationRange
	}
	return time.Duration(t) * 100, nil
}

// Split decomposes t into the linear day count it falls within (see
// calendar.RataDie, day 1 = 0001-01-01) and the fraction of that day already
// elapsed -- pure tick arithmetic, no leap-second lookup, since Ticks is
// already linear by construction.
func (t Ticks) Split() (rawDays calendar.RataDie, dayFraction float64) {
	dpd := int64(TicksPerDay)
	days, rem := int64(t)/dpd, int64(t)%dpd
	if rem < 0 {
		rem += dpd
		days--
	}
	return calendar.RataDie(days + 1), float64(rem) / float64(dpd)
}

// --- UTC<->TAI coordination tables, ported from Refs/Rust/mod.rs ---
// (source data: https://maia.usno.navy.mil/ser7/tai-utc.dat)

// rubberSecondEntry describes one "rubber second" era (1960-1972) linear
// interpolation period: utc/tai are the tick values (in this package's
// units) identifying this period's start on the UTC and TAI sides
// respectively, offset is the constant part of TAI-UTC at the period's
// start (in ticks), epoch is the reference instant the rate is measured
// from, and rateNum/ticksPerDay is the rate of change of TAI-UTC per day.
type rubberSecondEntry struct {
	utc, tai, offset, epoch, rateNum int64
}

var rubberSeconds = []rubberSecondEntry{
	// SOFA 1960 extension: 1.4178180 + (MJD-37300)*0.001296 seconds.
	// At MJD 36934 this is 0.9434820 seconds, not 1.4178180 seconds.
	{618199776000000000, 618199776009434820, 14178180, 618516000000000000, 12960},
	// 1961 JAN  1 =JD 2437300.5  TAI-UTC=   1.4228180 S + (MJD - 37300.) X 0.001296 S
	{618516000000000000, 618516000014228180, 14228180, 618516000000000000, 12960},
	// 1961 AUG  1 =JD 2437512.5  TAI-UTC=   1.3728180 S + (MJD - 37300.) X 0.001296 S
	{618699168000000000, 618699168016475700, 13728180, 618516000000000000, 12960},
	// 1962 JAN  1 =JD 2437665.5  TAI-UTC=   1.8458580 S + (MJD - 37665.) X 0.0011232S
	{618831360000000000, 618831360018458580, 18458580, 618831360000000000, 11232},
	// 1963 NOV  1 =JD 2438334.5  TAI-UTC=   1.9458580 S + (MJD - 37665.) X 0.0011232S
	{619409376000000000, 619409376026972788, 19458580, 618831360000000000, 11232},
	// 1964 JAN  1 =JD 2438395.5  TAI-UTC=   3.2401300 S + (MJD - 38761.) X 0.001296 S
	{619462080000000000, 619462080027657940, 32401300, 619778304000000000, 12960},
	// 1964 APR  1 =JD 2438486.5  TAI-UTC=   3.3401300 S + (MJD - 38761.) X 0.001296 S
	{619540704000000000, 619540704029837300, 33401300, 619778304000000000, 12960},
	// 1964 SEP  1 =JD 2438639.5  TAI-UTC=   3.4401300 S + (MJD - 38761.) X 0.001296 S
	{619672896000000000, 619672896032820180, 34401300, 619778304000000000, 12960},
	// 1965 JAN  1 =JD 2438761.5  TAI-UTC=   3.5401300 S + (MJD - 38761.) X 0.001296 S
	{619778304000000000, 619778304035401300, 35401300, 619778304000000000, 12960},
	// 1965 MAR  1 =JD 2438820.5  TAI-UTC=   3.6401300 S + (MJD - 38761.) X 0.001296 S
	{619829280000000000, 619829280037165940, 36401300, 619778304000000000, 12960},
	// 1965 JUL  1 =JD 2438942.5  TAI-UTC=   3.7401300 S + (MJD - 38761.) X 0.001296 S
	{619934688000000000, 619934688039747060, 37401300, 619778304000000000, 12960},
	// 1965 SEP  1 =JD 2439004.5  TAI-UTC=   3.8401300 S + (MJD - 38761.) X 0.001296 S
	{619988256000000000, 619988256041550580, 38401300, 619778304000000000, 12960},
	// 1966 JAN  1 =JD 2439126.5  TAI-UTC=   4.3131700 S + (MJD - 39126.) X 0.002592 S
	{620093664000000000, 620093664043131700, 43131700, 620093664000000000, 25920},
	// 1968 FEB  1 =JD 2439887.5  TAI-UTC=   4.2131700 S + (MJD - 39126.) X 0.002592 S
	{620751168000000000, 620751168061856820, 42131700, 620093664000000000, 25920},
	// Dummy entry for 1972-01-01: bounds the rubber-second era from above.
	// The original bridge was ten seconds late on both coordinates. UTC
	// midnight is 621986688000000000 ticks; TAI is ten seconds ahead.
	{621986688000000000, 621986688100000000, 100000000, 621986688000000000, 0},
}

// leapSecondEntry is one entry of the discrete leap-second table
// (1972-present): taiSeconds is the TAI second count this entry applies
// from, offset is the cumulative TAI-UTC offset in whole seconds, delta is
// the size of the step introduced at this entry (+1 for an inserted leap
// second; -1, a removed one). A positive entry names its insertion start;
// a negative entry names the first TAI second of the following UTC minute.
type leapSecondEntry struct {
	taiSeconds int64
	offset     int8
	delta      int8
}

// leapSeconds is the discrete leap-second table from 1972 onward. As of
// the final embedded entry, TAI-UTC is 37 seconds. This is not a prediction
// that the offset will remain unchanged indefinitely; BuiltinCoordination
// describes the confirmed coverage and refresh policy for the data.
var leapSeconds = []leapSecondEntry{
	// Initial offset, not an inserted second: the preceding rubber rate
	// approaches 9.892242 seconds; only a fractional prefix, not a whole second, is inserted.
	{62198668810, 10, 0}, // 1972 JAN  1
	{62214393610, 11, 1}, // 1972 JUL  1
	{62230291211, 12, 1}, // 1973 JAN  1
	{62261827212, 13, 1}, // 1974 JAN  1
	{62293363213, 14, 1}, // 1975 JAN  1
	{62324899214, 15, 1}, // 1976 JAN  1
	{62356521615, 16, 1}, // 1977 JAN  1
	{62388057616, 17, 1}, // 1978 JAN  1
	{62419593617, 18, 1}, // 1979 JAN  1
	{62451129618, 19, 1}, // 1980 JAN  1
	{62498390419, 20, 1}, // 1981 JUL  1
	{62529926420, 21, 1}, // 1982 JUL  1
	{62561462421, 22, 1}, // 1983 JUL  1
	{62624620822, 23, 1}, // 1985 JUL  1
	{62703590423, 24, 1}, // 1988 JAN  1
	{62766748824, 25, 1}, // 1990 JAN  1
	{62798284825, 26, 1}, // 1991 JAN  1
	{62845545626, 27, 1}, // 1992 JUL  1
	{62877081627, 28, 1}, // 1993 JUL  1
	{62908617628, 29, 1}, // 1994 JUL  1
	{62956051229, 30, 1}, // 1996 JAN  1
	{63003312030, 31, 1}, // 1997 JUL  1
	{63050745631, 32, 1}, // 1999 JAN  1
	{63271670432, 33, 1}, // 2006 JAN  1
	{63366364833, 34, 1}, // 2009 JAN  1
	{63476697634, 35, 1}, // 2012 JUL  1
	{63571305635, 36, 1}, // 2015 JUL  1
	{63618825636, 37, 1}, // 2017 JAN  1
}

// scale computes the original x*num/den, truncating toward zero. In the
// forward calculation num is a small rate; in the inverse, den-num is that
// rate. Dividing x first bounds the only product r*num by day*rate, which
// fits int64. No wide multiplication or extra numerical dependency is needed.
// The complement case must round the subtracted fraction away from zero:
// trunc(x-x*rate/den) != x-trunc(x*rate/den) when there is a remainder.
func scale(x, num, den int64) int64 {
	complement := num > den/2
	if complement {
		num = den - num
	}
	q, r := x/den, x%den
	product := r * num
	v := q*num + product/den
	if complement {
		if product%den > 0 {
			v++
		} else if product%den < 0 {
			v--
		}
		return x - v
	}
	return v
}

func rubberSecondIndex(n int64, isUTC bool) int {
	from, to := 0, len(rubberSeconds)
	idx := 0
	for {
		pos := (from + to) >> 1
		var nn int64
		if isUTC {
			nn = rubberSeconds[pos].utc
		} else {
			nn = rubberSeconds[pos].tai
		}
		if n == nn {
			idx = pos
			break
		}
		if pos == from || pos == to {
			if n < nn {
				pos++
			}
			idx = pos
			break
		}
		if n < nn {
			to = pos
		} else {
			from = pos
		}
	}
	return idx
}

func rubberSecondValue(e rubberSecondEntry, n int64, isUTC bool) int64 {
	var v int64
	if isUTC {
		v = (n+e.offset)<<3 + scale((n-e.epoch)<<3, e.rateNum, ticksPerDay)
	} else {
		v = scale((n-e.offset)<<3, ticksPerDay, e.rateNum+ticksPerDay) +
			scale(e.epoch<<3, e.rateNum, e.rateNum+ticksPerDay)
	}
	return (v + 3) >> 3
}

func rubberSecondLookup(n int64, isUTC bool) int64 {
	return rubberSecondValue(rubberSeconds[rubberSecondIndex(n, isUTC)], n, isUTC)
}

// Historical phase steps, in integer 100ns units. The first table entry is
// the beginning of our model, not a historical step from the proleptic scale.
func rubberStepAt(secs int64) (idx int, step int64) {
	first, last := rubberSeconds[0].utc/ticksPerSecond, rubberSeconds[len(rubberSeconds)-1].utc/ticksPerSecond
	if secs <= first || secs > last {
		return 0, 0
	}
	n := secs * ticksPerSecond
	idx = rubberSecondIndex(n, true)
	if idx > 0 && rubberSeconds[idx].utc == n {
		return idx, rubberSeconds[idx].tai - rubberSecondValue(rubberSeconds[idx-1], n, true)
	}
	return 0, 0
}

func leapSecondLookup(n int64, isUTC bool) (idx int, threshold int64) {
	from, to := 0, len(leapSeconds)
	for {
		pos := (from + to) >> 1
		nn := leapSeconds[pos].taiSeconds
		if isUTC {
			nn -= int64(leapSeconds[pos].offset) - int64(leapSeconds[pos].delta)
		}
		if n == nn {
			return pos, nn
		}
		if pos == from || pos == to {
			if n < nn {
				pos++
			}
			return pos, nn
		}
		if n < nn {
			to = pos
		} else {
			from = pos
		}
	}
}

// positiveUTCLeap reports whether the nominal UTC minute boundary names an
// inserted second. The initial 1972 offset is deliberately not an insertion.
func positiveUTCLeap(secs int64) bool {
	first, last := leapSeconds[0], leapSeconds[len(leapSeconds)-1]
	if secs < first.taiSeconds-int64(first.offset-first.delta) ||
		secs > last.taiSeconds-int64(last.offset-last.delta) {
		return false
	}
	idx, boundary := leapSecondLookup(secs, true)
	return secs == boundary && leapSeconds[idx].delta > 0
}

// Negative transitions have no TAI instant inside a removed UTC second.
// Locate the nominal minute boundary; the lookup threshold is its second 59.
func negativeUTCStep(secs int64) int64 {
	first, last := leapSeconds[0], leapSeconds[len(leapSeconds)-1]
	if secs < first.taiSeconds-int64(first.offset) || secs > last.taiSeconds-int64(last.offset) {
		return 0
	}
	idx, boundary := leapSecondLookup(secs, true)
	if leapSeconds[idx].delta < 0 && secs == boundary+1 {
		return -ticksPerSecond
	}
	return 0
}

// utc2tai converts a UTC instant -- secs (whole seconds since this
// package's epoch), dus (100ns ticks within the second), a timezone
// offset in seconds, and the nominal seconds field s as given by the
// caller -- to a raw TAI tick count. With sub-minute offsets s uses TZif's
// extended-local-minute numbering. ok is false for an invalid second-60
// label or an unrepresentable instant.
func utc2tai(secs, dus int64, offset int32, s uint8) (ticks int64, ok bool) {
	if s > 60 || dus < 0 || dus >= ticksPerSecond ||
		secs < minTickSecond-int64(offset) || secs > maxTickSecond-int64(offset) {
		return 0, false
	}
	// Locate the local minute before applying the additive zone correction.
	// Ordinary callers may pass s=0 as an unused label hint; derive their
	// actual seconds field from the scalar. Only explicit s=60 is special.
	localSecond := secs % 60
	if localSecond < 0 {
		localSecond += 60
	}
	if s == 60 {
		localSecond = 60
	}
	secs += int64(offset)
	// TZif (RFC 9636, Appendix A): number the entire extended local minute
	// through 60. For sub-minute offsets, the physical UTC insertion can
	// therefore have a local seconds field below 60. offset adds to local
	// seconds here, so negate it to obtain local-minus-UTC's remainder.
	r := -int64(offset) % 60
	if r < 0 {
		r += 60
	}
	position := r
	if position == 0 {
		position = 60
	}
	boundary := secs - localSecond + position
	idx, step := rubberStepAt(boundary)
	if step == 0 {
		step = negativeUTCStep(boundary)
	}
	if step != 0 {
		progress := localSecond*ticksPerSecond + dus
		if progress >= 60*ticksPerSecond+step {
			return 0, false // the local minute's removed tail (or extra prefix)
		}
		start := position * ticksPerSecond
		if step > 0 && progress >= start && progress < start+step {
			// BIH's old-UTC phase adjustment: only the actual fractional
			// prefix is present; this is not a whole post-1972 leap second.
			t := rubberSecondValue(rubberSeconds[idx-1], boundary*ticksPerSecond+progress-start, true)
			return t, t < rubberSeconds[idx].tai
		}
		if position != 60 && progress >= start+step {
			dus -= step
			carry := dus / ticksPerSecond
			dus %= ticksPerSecond
			if dus < 0 {
				dus += ticksPerSecond
				carry--
			}
			secs += carry
		}
		s = 0 // any historical second-60 label was handled above
	} else if r != 0 && localSecond >= r && positiveUTCLeap(secs-localSecond+r) {
		if localSecond == r {
			s = 60 // the actual UTC insertion
		} else {
			secs--
			s = 0 // an ordinary UTC second later in the extended minute
		}
	}
	firstThreshold := leapSeconds[0].taiSeconds - int64(leapSeconds[0].offset)
	if secs < firstThreshold {
		if s == 60 {
			return 0, false // no fractional insertion at this boundary
		}
		ts, ok := joinTicks(secs, dus)
		if !ok {
			return 0, false
		}
		if ts < rubberSeconds[0].utc {
			return ts, true
		}
		return rubberSecondLookup(ts, true), true
	}

	last := len(leapSeconds) - 1
	// Include the last entry's leap label in the lookup, just like every
	// earlier entry. The original offset-only bound swallowed that label.
	lastThreshold := leapSeconds[last].taiSeconds - int64(leapSeconds[last].offset-leapSeconds[last].delta)
	if secs > lastThreshold {
		if s == 60 {
			return 0, false // no leap seconds allowed after the last known entry
		}
		return joinTicks(secs+int64(leapSeconds[last].offset), dus)
	}

	idx, nn := leapSecondLookup(secs, true)
	off := int64(leapSeconds[idx].offset)
	if secs == nn {
		delta := leapSeconds[idx].delta
		var isLeap bool
		if delta < 0 {
			if s == 59 {
				return 0, false // second 59 is skipped, not allowed to specify
			}
		} else if delta > 0 {
			isLeap = s == 60
		} else if s == 60 {
			return 0, false // the initial offset is not a leap insertion
		}
		if isLeap {
			off -= int64(delta)
		}
	} else if s == 60 {
		return 0, false // not a real leap second; input is invalid
	}
	return joinTicks(secs+off, dus)
}

const (
	minTickSecond = sn.MinInt64/ticksPerSecond - 1
	maxTickSecond = sn.MaxInt64 / ticksPerSecond
)

// joinTicks checks the complete value before multiplying. At the negative
// endpoint secs*ticksPerSecond itself is below MinInt64 even though adding
// a sufficiently large fraction makes the final timestamp representable.
func joinTicks(secs, dus int64) (int64, bool) {
	if dus < 0 || dus >= ticksPerSecond || secs < minTickSecond || secs > maxTickSecond ||
		(secs == minTickSecond && dus < ticksPerSecond+sn.MinInt64%ticksPerSecond) ||
		(secs == maxTickSecond && dus > sn.MaxInt64%ticksPerSecond) {
		return 0, false
	}
	if secs < 0 {
		return (secs+1)*ticksPerSecond - (ticksPerSecond - dus), true
	}
	return secs*ticksPerSecond + dus, true
}

// tai2utc converts a raw TAI tick count to (utcTicks, leapFlag), where
// leapFlag is +1 if this instant falls within an inserted leap second
// (UTC second 60), -1 within a skipped one (second 59 doesn't occur), or 0
// otherwise.
func tai2utc(ts int64) (utcTicks int64, leapFlag int32) {
	lastRubber := len(rubberSeconds) - 1
	if ts >= rubberSeconds[lastRubber].tai {
		ss, dus := ts/ticksPerSecond, ts%ticksPerSecond
		last := len(leapSeconds) - 1
		var ss1, leap int64
		if ss > leapSeconds[last].taiSeconds {
			ss1, leap = ss-int64(leapSeconds[last].offset), 0
		} else {
			idx, _ := leapSecondLookup(ss, false)
			off := int64(leapSeconds[idx].offset)
			if ss == leapSeconds[idx].taiSeconds && leapSeconds[idx].delta > 0 {
				leap = int64(leapSeconds[idx].delta)
			}
			off -= leap
			ss1 = ss - off
		}
		return ss1*ticksPerSecond + dus, int32(leap)
	}
	if ts >= rubberSeconds[0].tai {
		idx := rubberSecondIndex(ts, false)
		u := rubberSecondValue(rubberSeconds[idx], ts, false)
		if idx+1 < len(rubberSeconds) {
			next := rubberSeconds[idx+1]
			if u >= next.utc && ts >= rubberSecondValue(rubberSeconds[idx], next.utc, true) {
				return u, 1 // fractional old-UTC insertion, before its new midnight
			}
		}
		return u, 0
	}
	return ts, 0
}

// timeSplit decomposes a raw tick count (already on the desired scale --
// TAI directly, or the UTC-tick value returned by tai2utc) into a linear
// day count (see calendar.RataDie) and a time of day. leapFlag mirrors
// tai2utc's second return value and shifts the displayed seconds field to
// 60 or 59 accordingly.
//
// Bug fix vs. Refs/Rust/mod.rs Time::time_split: the original
// unconditionally applied the negative-ts "borrow a day" adjustment
// (time = ticksPerDay - time; days = 1 - days) whenever ts was negative.
// That's only correct when the within-day remainder is non-zero. For ts
// exactly on a day boundary (e.g. ts == -ticksPerDay) the remainder is 0,
// and the original produced time == ticksPerDay (an out-of-range 24:00:00,
// which overflowed into hh == 24) with the day index also one too high in
// the general (non-boundary) case. Verified by direct substitution against
// ts = (days-1)*ticksPerDay + dayTicks for several negative examples; fixed
// here by branching on whether the remainder is zero.
func timeSplit(ts int64, leapFlag int32) (days int64, hh, mm, ss uint8, dus uint32) {
	// Divide the signed input directly: abs(MinInt64) is not an int64.
	// This is the same day/remainder decomposition, with a floor remainder.
	daysQ, time := ts/ticksPerDay, ts%ticksPerDay
	if time < 0 {
		time += ticksPerDay
		daysQ--
	}
	daysQ++

	secs, dusV := time/ticksPerSecond, time%ticksPerSecond
	hhV, rh := uint32(secs)/3600, uint32(secs)%3600
	mmV, ssV := rh/60, rh%60

	switch {
	case leapFlag > 0:
		ssV = 60
		if mmV == 0 {
			mmV = 59
			if hhV == 0 {
				daysQ--
				hhV = 23
			} else {
				hhV--
			}
		} else {
			mmV--
		}
	case leapFlag < 0:
		ssV = 0
		mmV++
		if mmV == 60 {
			mmV = 0
			hhV++
			if hhV == 24 {
				hhV = 0
				daysQ++
			}
		}
	}

	return daysQ, uint8(hhV), uint8(mmV), uint8(ssV), uint32(dusV)
}

// FromUTC converts our UTC fields to canonical TAI ticks. It validates the
// fields, including inserted/removed fractions, without normalizing them.
// The final offset continues provisionally beyond the embedded data; use
// FromUTCChecked when confirmed future coverage is required.
func FromUTC(t UTC) (Ticks, error) {
	if t.Date.System() != calendar.Gregorian {
		return 0, fmt.Errorf("timescale: UTC requires a Gregorian date")
	}
	if _, err := calendar.New(t.Date.System(), t.Date.Era(), t.Date.Year(), t.Date.Month(), t.Date.Day()); err != nil {
		return 0, fmt.Errorf("timescale: invalid UTC date: %w", err)
	}
	if t.Hours > 23 || t.Minutes > 59 || t.Seconds > 60 || t.Dus >= uint32(ticksPerSecond) {
		return 0, fmt.Errorf("timescale: UTC fields out of range")
	}
	secs := (int64(t.Date.RataDie())-1)*86400 + int64(t.Hours)*3600 + int64(t.Minutes)*60 + int64(t.Seconds)
	ticks, ok := utc2tai(secs, int64(t.Dus), 0, t.Seconds)
	if !ok {
		return 0, fmt.Errorf("timescale: %s is not a valid representable UTC instant", t)
	}
	return Ticks(ticks), nil
}

// ToUTC returns our UTC fields, retaining whole and fractional second 60.
// It does not cross the lossy time.Time or POSIX boundary.
func ToUTC(t Ticks) UTC {
	u, leap := tai2utc(int64(t))
	days, h, m, s, f := timeSplit(u, leap)
	return UTC{Date: calendar.RataDie(days).In(calendar.Gregorian), Hours: h, Minutes: m, Seconds: s, Dus: f}
}

// Unix is the explicitly lossy POSIX adapter: nominal whole seconds since
// 1970-01-01 UTC, with each day numbered as 86400 seconds. Insertions share
// the following nominal second. No time.Time normalization is involved.
func (t Ticks) Unix() int64 {
	u := ToUTC(t)
	return (int64(u.Date.RataDie())-719163)*86400 + int64(u.Hours)*3600 + int64(u.Minutes)*60 + int64(u.Seconds)
}

// FromUnix converts nominal POSIX seconds using the same field conversion.
func FromUnix(sec int64) (Ticks, error) {
	// Reject before adding the epoch anchor; a full int64 of Unix seconds
	// cannot fit the much narrower tick range.
	const epochSeconds = int64(62135596800)
	if sec < minTickSecond-epochSeconds || sec > maxTickSecond-epochSeconds {
		return 0, fmt.Errorf("timescale: Unix seconds outside the tick range")
	}
	v, ok := utc2tai(sec+epochSeconds, 0, 0, 0)
	if !ok {
		return 0, fmt.Errorf("timescale: invalid Unix instant")
	}
	return Ticks(v), nil
}

// Midnight returns the Ticks value at 00:00:00.0000000 TAI on date d -- the
// first tick of d's day on the shared linear day count -- by pure tick
// arithmetic, with no leap-second lookup.
// It panics if that midnight is outside the signed 64-bit tick range;
// a valid calendar date need not have a representable tick coordinate.
//
// It is the whole of the seam between the calendar and this scale, and it
// sits on this side of it on purpose: a date is a position in a calendar and
// knows nothing about ticks, while a tick scale has to know how days are
// counted or it cannot place anything.
func Midnight(d calendar.Date) Ticks {
	ticks, ok := joinTicks((int64(d.RataDie())-1)*86400, 0)
	if !ok {
		panic("timescale: midnight outside the tick range")
	}
	return Ticks(ticks)
}
