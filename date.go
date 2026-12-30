// SPDX-License-Identifier: LGPL-3.0-or-later

// Package calendar is the calendar arithmetic the rest of this module is
// built on: a date in the Gregorian, Julian or Revised Julian system, the
// linear day count that reconciles all three, and the conversions between
// them.
//
// It computes and names nothing. A date here is a position in a calendar,
// not a word: month and weekday names live in calendar/names, holidays and
// month grids in calendar/almanac, the TAI tick scale in calendar/timescale, and
// time of day in calendar/civil. That separation is what lets a consumer
// with its own vocabulary take the arithmetic and leave the rest.
//
// Ported from Refs/Calendar/Dateconv.hs and Refs/Rust/date.rs, which
// describe the same calendar math independently; this package unifies them
// into a single Go port.
package calendar

import (
	"fmt"

	sn "go.one-one.info/sn-go"
)

// System is one of the three calendar systems this package computes in:
// Gregorian, Julian, or Revised Julian. It is what a Date is written in;
// the day the Date names is the same either way, and RataDie is where that
// shows.
//
// It was CalendarSystem. Inside a package called calendar the first word
// was the package's own address repeated in the type name.
type System uint8

const (
	Gregorian System = iota
	Julian
	RevisedJulian
)

// Era is Anno Domini (AD) or Before Christ (BC); there is no year zero in
// the proleptic calendars this package implements -- year 1 BC immediately
// precedes year 1 AD.
type Era uint8

const (
	AnnoDomini Era = iota
	BeforeChrist
)

// Date is a calendar date in one of the supported systems: a year within an
// era, a month, and a day, all read through the accessors below.
//
// Its fields are unexported so that the only way to obtain one is New,
// which rejects a date that does not exist. A struct with five public
// fields could be filled in with 31 February or year zero, and every
// function downstream had to decide what to do about that -- which in
// practice meant either checking Valid() again or not checking at all.
//
// The zero Date is not a date. It is what a Date variable starts as before
// something is assigned to it, and nothing here promises anything about
// what its accessors return.
type Date struct {
	system System
	era    Era
	year   int64
	month  uint8
	day    uint8
}

// New returns the date named by its arguments, or an error if no such date
// exists: an unknown system or era, a year outside 1..MaxYear, a month
// outside 1..12, or a day the month does not have.
//
// It is the only way into a Date. That is the point: every function taking
// a Date can now assume the date it was handed is real, which is an
// assumption none of them could make before and most of them made anyway.
func New(system System, era Era, year int64, month, day uint8) (Date, error) {
	d := Date{system: system, era: era, year: year, month: month, day: day}
	if err := d.validate(); err != nil {
		return Date{}, err
	}
	return d, nil
}

// MustNew is New for a date known at the point of writing -- a constant, a
// test fixture, a table entry -- and panics if that date does not exist.
//
// Use it where the arguments are literals and never where they came from a
// user, a file or the network: a panic is the right answer to a typo in the
// source and the wrong answer to bad input.
func MustNew(system System, era Era, year int64, month, day uint8) Date {
	d, err := New(system, era, year, month, day)
	if err != nil {
		panic(err)
	}
	return d
}

// System returns the calendar system d is written in.
func (d Date) System() System { return d.system }

// Era returns d's era. There is no year zero: 1 BC immediately precedes AD 1.
func (d Date) Era() Era { return d.era }

// Year returns d's year, 1-based within its era.
func (d Date) Year() int64 { return d.year }

// Month returns d's month, 1..12.
func (d Date) Month() uint8 { return d.month }

// Day returns d's day of the month, 1-based.
func (d Date) Day() uint8 { return d.day }

var monthDayTable = [12]int64{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

func (c System) ymax() int64 {
	switch c {
	case Gregorian:
		return 400
	case Julian:
		return 4
	case RevisedJulian:
		return 900
	}
	panic("calendar: invalid System")
}

func (c System) dmax() int64 {
	switch c {
	case Gregorian:
		return 146097
	case Julian:
		return 1461
	case RevisedJulian:
		return 328718
	}
	panic("calendar: invalid System")
}

// IsLeapYear reports whether year y, within era e of calendar c, is a leap
// year.
func IsLeapYear(c System, e Era, y int64) bool {
	yy := y
	if e == BeforeChrist {
		if c == RevisedJulian {
			yy = 900 - ((y - 1) % 900)
		} else {
			yy = y - 1
		}
	}
	switch c {
	case Gregorian:
		if yy%100 == 0 {
			return yy%400 == 0
		}
		return yy%4 == 0
	case Julian:
		return yy%4 == 0
	case RevisedJulian:
		if yy%100 == 0 {
			m900 := yy % 900
			return m900 == 200 || m900 == 600
		}
		return yy%4 == 0
	}
	panic("calendar: invalid System")
}

// MonthDays returns the number of days in month m of year y.
func MonthDays(c System, e Era, y int64, m uint8) int64 {
	d := monthDayTable[m-1]
	if m == 2 && IsLeapYear(c, e, y) {
		d++
	}
	return d
}

// monthDaysBefore returns the number of days in months 1..m-1 of year y.
func monthDaysBefore(c System, e Era, y int64, m uint8) int64 {
	var cnt int64
	for i := uint8(1); i < m; i++ {
		cnt += monthDayTable[i-1]
	}
	// The leap day only affects months *after* February.
	if m > 2 && IsLeapYear(c, e, y) {
		cnt++
	}
	return cnt
}

// yearDays returns the number of days in the first y complete years of
// calendar c (i.e. the day count at the start of year y+1).
func yearDays(c System, y int64) int64 {
	switch c {
	case Gregorian:
		y400, y400m := y/400, y%400
		y100, y100m := y400m/100, y400m%100
		y4, y1 := y100m/4, y100m%4
		return y400*146097 + y100*36524 + y4*1461 + y1*365
	case Julian:
		y4, y1 := y/4, y%4
		return y4*1461 + y1*365
	case RevisedJulian:
		y900, y900m := y/900, y%900
		y100, y100m := y900m/100, y900m%100
		y4, y1 := y100m/4, y100m%4
		var y100f int64
		switch {
		case y100 >= 6:
			y100f = 2
		case y100 >= 2:
			y100f = 1
		}
		return y900*328718 + y100*36524 + y100f + y4*1461 + y1*365
	}
	panic("calendar: invalid System")
}

// RataDie is a day, counted linearly, where day 1 is 0001-01-01 Gregorian
// AD. Every calendar system's count is normalised onto this one timeline, so
// the same day described in different systems is the same RataDie -- which
// is what makes re-expressing a date in another system a round trip through
// this number and nothing else.
//
// It is a named type rather than a bare int64 because a day number is not
// interchangeable with the other int64s that surround it. A count of days
// and a count of seconds add without complaint when both are int64, and the
// result is a number that is neither.
//
// The name is the standard one for this quantity. It was called RawDays
// here, which named the representation instead of the thing.
type RataDie int64

// RataDie converts d to its linear day count. The Julian count carries a
// deliberate two-day offset relative to Gregorian and Revised Julian, which
// is what lands all three on the same timeline.
func (d Date) RataDie() RataDie { return RataDie(d.rawDays()) }

func (d Date) rawDays() int64 {
	switch d.era {
	case BeforeChrist:
		maxy := d.system.ymax()
		ymul := (d.year + maxy - 1) / maxy
		my := ymul*maxy - (d.year - 1)
		md := ymul * d.system.dmax()
		return rawDays2(d.system, my, d.month, d.day) - md
	default: // AnnoDomini
		return rawDays2(d.system, d.year, d.month, d.day)
	}
}

func rawDays2(c System, y int64, m, day uint8) int64 {
	var diff int64
	if c == Julian {
		diff = 2
	}
	return yearDays(c, y-1) + monthDaysBefore(c, AnnoDomini, y, m) + int64(day) - diff
}

// In expresses the day rd as a date in calendar system c. It is the inverse
// of Date.RataDie, and the two together are how a date moves between
// systems: d.RataDie().In(calendar.Julian) names the same day, written the
// other way.
func (rd RataDie) In(c System) Date {
	d, err := rd.InChecked(c)
	if err != nil {
		panic(err)
	}
	return d
}

// InChecked checks the integer conversion domain. Calendar re-expression
// may cross the constructor's MaxYear boundary by a few years: this was
// already supported and is needed by range-edge almanac calculations.
// Keep one complete largest cycle of headroom for the original intermediate
// additions/products, rather than restricting the result to New's input range.
func (rd RataDie) InChecked(c System) (Date, error) {
	if c > RevisedJulian {
		return Date{}, fmt.Errorf("calendar: invalid system")
	}
	const headroom = 328718
	if rd < sn.MinInt64+headroom || rd > sn.MaxInt64-headroom {
		return Date{}, fmt.Errorf("calendar: day outside the integer conversion range")
	}
	return dateFromRawDays(c, int64(rd)), nil
}

// Weekday returns the day of the week rd falls on. It is one modulo, which
// is the reason the day count is the thing the arithmetic is done on.
func (rd RataDie) Weekday() Weekday { return weekdayOf(int64(rd)) }

func dateFromRawDays(c System, days int64) Date {
	// Ported 1:1 from Refs/Calendar/Dateconv.hs fromDays: compute the
	// (possibly non-positive) astronomical year yy first, then derive the
	// Era/Year pair from yy's sign — yy > 0 is AD year yy, otherwise BC year
	// (1 - yy). Classifying by the *computed year* (not by the sign of the raw
	// day count) is what keeps the Julian calendar correct at the AD/BC
	// boundary: its two-day offset puts 1 Jan AD 1 at raw day -1, so the
	// negative-days branch still legitimately produces AD dates there.
	var yy int64
	var m, d uint8
	if days > 0 {
		yy, m, d = rawDaysToDate(c, days)
	} else {
		nn := -days
		maxd := c.dmax()
		ymul := (nn + maxd) / maxd
		y, mm, dd := rawDaysToDate(c, ymul*maxd-nn)
		yy, m, d = y-ymul*c.ymax(), mm, dd
	}
	if yy > 0 {
		return Date{system: c, era: AnnoDomini, year: yy, month: m, day: d}
	}
	return Date{system: c, era: BeforeChrist, year: 1 - yy, month: m, day: d}
}

// rawDaysToDate converts a positive linear day count to an AD date.
func rawDaysToDate(c System, days int64) (year int64, month, day uint8) {
	var y, r int64
	switch c {
	case Gregorian:
		y400, y400m := (days-1)/146097, (days-1)%146097
		y100, y100m := y400m/36524, y400m%36524
		if y100 == 4 { // cannot be 4 non-leap centuries
			y100, y100m = 3, 36524
		}
		y4, y1, rr := fdjy(y100m)
		y = y400*400 + y100*100 + y4*4 + y1 + 1
		r = rr
	case Julian:
		y4, y1, rr := fdjy(days + 1) // +1 because of the 2-day Julian/Gregorian offset
		y = y4*4 + y1 + 1
		r = rr
	case RevisedJulian:
		nn := days - 1
		y900, y900m := nn/328718, nn%328718
		y100, y100m := y900m/36524, y900m%36524
		// Leap-century boundary fix. NOTE: this deliberately diverges from
		// Refs/Calendar/Dateconv.hs fromDays, which has a bug here — it compares
		// the *absolute* day count nn against 73049 / 219146, thresholds that
		// only hold in the first 900-year cycle (y900 == 0). For any later cycle
		// the test never fires, so the conversion drops 31 December of every
		// RevisedJulian leap century (years y%900 == 200 or 600: 1100, 1500,
		// 2000, 2400, …), mapping it to 30 December. The fix is to compare the
		// within-cycle remainder y900m, which equals nn only when y900 == 0 (so
		// first-cycle behaviour, the reference's tested path, is unchanged).
		if (y100 == 2 && y900m < 73049) || (y100 == 6 && y900m < 219146) || y100 == 9 {
			y100, y100m = y100-1, 36524+y100m
		}
		var y100f int64
		switch {
		case y100 >= 6:
			y100f = 2
		case y100 >= 2:
			y100f = 1
		}
		// fix for leap centuries
		if y100m >= y100f {
			y100m -= y100f
		} else {
			y100, y100m = y100-1, 36524+y100m-y100f
		}
		y4, y1, rr := fdjy(y100m)
		y = y900*900 + y100*100 + y4*4 + y1 + 1
		r = rr
	}
	m, d := splitMonthDay(c, AnnoDomini, y, r)
	return y, m, d
}

func fdjy(n int64) (y4, y1, r int64) {
	y4, y4m := n/1461, n%1461
	y1, r = y4m/365, y4m%365
	if y1 == 4 { // cannot be 4 non-leap years
		return y4, 3, 365
	}
	return y4, y1, r
}

func splitMonthDay(c System, e Era, y, r int64) (uint8, uint8) {
	m := uint8(1)
	d := r
	for {
		md := MonthDays(c, e, y, m)
		if d < md {
			return m, uint8(d) + 1
		}
		d -= md
		m++
	}
}

// ISOWeek returns the ISO-8601 week-year and week number (1-53) date
// falls in, ported from Refs/Calendar/Calendar.hs descOfDate's weekNum.
// weekYear is in the signed astronomical numbering (see
// AstronomicalYear) -- it can differ from date.Year by one at either
// end of the calendar year (e.g. Dec 31 routinely falls in week 1 of
// the *following* week-year); weekNum itself never disambiguated that
// (Calendar.hs's UI only ever displayed the bare week number, "{n}-я
// неделя", never alongside a year), so this is an extension over the
// ported algorithm, not just a port of it.
func (d Date) ISOWeek() (weekYear, week int64) {
	yearStart := d.FirstOfYear()
	dayOfYear := d.DayOfYear()
	yearStartDOW := int64(yearStart.Weekday()) + 1

	fw0 := 2 - yearStartDOW
	fw1 := fw0 + 53*7
	fw2 := fw1
	if fw1 > 366 {
		fw2 = fw1 - 7
	}
	firstMonday := fw0
	if fw0 < -2 {
		firstMonday = fw0 + 7
	}

	yearDays := int64(365)
	if IsLeapYear(d.system, d.era, d.year) {
		yearDays = 366
	}

	thisYear := AstronomicalYear(d.era, d.year)

	if dayOfYear >= firstMonday {
		wn1 := (dayOfYear-firstMonday)/7 + 1
		if dayOfYear < 363 {
			return thisYear, wn1
		}
		if yearDays-fw2 <= 2 && dayOfYear >= fw2 {
			return thisYear + 1, 1
		}
		return thisYear, wn1
	}

	// Week numbering may inspect the year just outside New's accepted
	// range. Preserve that existing internal computation; it is not a
	// request to construct an out-of-range public navigation result.
	prevEra, prevYear := FromAstronomicalYear(thisYear - 1)
	if yearStartDOW == 5 || (IsLeapYear(d.system, prevEra, prevYear) && yearStartDOW == 6) {
		return thisYear - 1, 53
	}
	return thisYear - 1, 52
}

// Weekday is a day of the week, Monday..Sunday.
//
// It is a type and not a bare number on purpose, and the reason is
// standing right next to it: time.Weekday in the standard library is also
// a small integer naming a day, and its zero is Sunday. Ours is Monday,
// because the calendars rendered here start their weeks there. Two
// conventions with opposite meanings, both assignable to each other
// without a word from the compiler, is a defect waiting for whoever first
// passes one where the other is expected.
type Weekday uint8

// The days of the week. Monday is zero; a consumer that starts its weeks on
// Sunday reorders its own columns and still reads these.
//
// They exist because the two that matter -- the weekend, which every
// renderer colours differently -- were otherwise written as a bare 5 and 6
// here and again in each renderer, where nothing said which day either was
// or that the numbering began on Monday.
const (
	Monday Weekday = iota
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
	Sunday
)

// weekdayOf returns the day of week for a linear day count.
func weekdayOf(rawDays int64) Weekday {
	r := rawDays % 7
	if r <= 0 {
		r += 7
	}
	return Weekday(r - 1)
}

// MaxYear is the inclusive upper bound on the era-relative year the calendar
// engine accepts, in either era — a 1:1 port of Refs/Calendar/Calendar.hs
// `validYear y = (y > 0) && (y <= 100000)`. With BC and AD both bounded at
// 100000, the displayable span is 100000 BC … AD 100000.
const MaxYear = 100000

// validate is the single validity gate (it mirrors Refs/Calendar's
// validDay), and it runs in exactly one place: New. It was the exported
// Date.Valid, which every caller was expected to remember to call on a
// value it had just built by hand -- and which a caller that forgot got no
// warning about, because an invalid Date folded silently onto a
// neighbouring real one somewhere downstream.
func (d Date) validate() error {
	if d.system < Gregorian || d.system > RevisedJulian {
		return fmt.Errorf("calendar: unknown calendar system %d", d.system)
	}
	if d.era != AnnoDomini && d.era != BeforeChrist {
		return fmt.Errorf("calendar: unknown era %d", d.era)
	}
	if d.year < 1 || d.year > MaxYear {
		return fmt.Errorf("calendar: year %d out of range 1..%d", d.year, MaxYear)
	}
	if d.month < 1 || d.month > 12 {
		return fmt.Errorf("calendar: month %d out of range 1..12", d.month)
	}
	if !validDayOfMonth(d.system, d.era, d.year, d.month, d.day) {
		return fmt.Errorf("calendar: no day %d in month %d of year %d", d.day, d.month, d.year)
	}
	return nil
}

// validDayOfMonth reports whether day d is a valid day number for month m
// of year y in calendar c/e.
func validDayOfMonth(c System, e Era, y int64, m uint8, d uint8) bool {
	if d < 1 {
		return false
	}
	if m == 2 {
		if IsLeapYear(c, e, y) {
			return d <= 29
		}
		return d <= 28
	}
	return int64(d) <= monthDayTable[m-1]
}

// PrevYear returns the date with the same month/day one year earlier.
// There is no year zero: the year before AD 1 is 1 BC.
func (d Date) PrevYear() Date { return mustDate(d.AddYearsChecked(-1)) }

// NextYear returns the same month/day one year later. Like PrevYear, it
// panics if the result is outside the date range or the day does not exist.
func (d Date) NextYear() Date { return mustDate(d.AddYearsChecked(1)) }

// AddYearsChecked preserves the fields and rejects an impossible day rather
// than constructing an invalid opaque Date (for example 29 February next year).
func (d Date) AddYearsChecked(n int64) (Date, error) {
	if err := d.validate(); err != nil {
		return Date{}, err
	}
	y := AstronomicalYear(d.era, d.year)
	if n < 1-MaxYear-y || n > MaxYear-y {
		return Date{}, fmt.Errorf("calendar: year addition outside the date range")
	}
	era, year := FromAstronomicalYear(y + n)
	return New(d.system, era, year, d.month, d.day)
}

func mustDate(d Date, err error) Date {
	if err != nil {
		panic(err)
	}
	return d
}

// PrevMonth returns the first day of the month before d's, crossing a year
// boundary via PrevYear if necessary.
//
// It used to carry d's day across unchanged, so 31 March went back to a
// 31 February that does not exist, with a doc comment telling the caller to
// read only Year and Month off the result. That was tolerable while a Date
// was five public fields anyone could fill in with anything. It is not
// tolerable in a type whose whole point is that you cannot build a
// meaningless one, so the day is dropped instead of carried. Every existing
// caller already threw it away: both of them ask for a neighbouring month
// in order to build that month, and read the day back from the grid.
func (d Date) PrevMonth() Date { return mustDate(d.AddMonthsChecked(-1)) }

// NextMonth returns the first day of the following month.
func (d Date) NextMonth() Date { return mustDate(d.AddMonthsChecked(1)) }

// AddMonthsChecked navigates months, selecting day 1 as PrevMonth/NextMonth
// always have. AddDiffChecked instead preserves and carries the original day.
func (d Date) AddMonthsChecked(n int64) (Date, error) {
	if err := d.validate(); err != nil {
		return Date{}, err
	}
	return d.FirstOfMonth().AddDiffChecked(0, n, 0)
}

// AddDays returns the date n linear days after d (n may be negative), via
// the same RataDie round trip used throughout this
// package for calendar arithmetic.
func (d Date) AddDays(n int64) Date { return mustDate(d.AddDaysChecked(n)) }

// AddDaysChecked checks the small supported day range before adding even an
// int64 displacement; modulo wrap must not turn an extreme input into a date.
func (d Date) AddDaysChecked(n int64) (Date, error) {
	if err := d.validate(); err != nil {
		return Date{}, err
	}
	raw := d.RataDie()
	lo := (Date{d.system, BeforeChrist, MaxYear, 1, 1}).RataDie()
	hi := (Date{d.system, AnnoDomini, MaxYear, 12, 31}).RataDie()
	if n < int64(lo-raw) || n > int64(hi-raw) {
		return Date{}, fmt.Errorf("calendar: day addition outside the date range")
	}
	return (raw + RataDie(n)).InChecked(d.system)
}

// AddDiffChecked applies the original year/month/day difference formula.
// Month overflow carries into the year; an overflowing day-of-month carries
// through the linear day count (31 January + one month can be 2 March).
func (d Date) AddDiffChecked(years, months, days int64) (Date, error) {
	if err := d.validate(); err != nil {
		return Date{}, err
	}
	y := AstronomicalYear(d.era, d.year)
	q := months / 12
	if (q > 0 && years > sn.MaxInt64-q) || (q < 0 && years < sn.MinInt64-q) {
		return Date{}, fmt.Errorf("calendar: year addition overflow")
	}
	delta := years + q
	m := int64(d.month) + months%12
	carry := int64(0)
	if m > 12 {
		m -= 12
		carry = 1
	} else if m <= 0 {
		m += 12
		carry = -1
	}
	// Bound before adding either delta or the one-year month carry.
	if delta < 1-MaxYear-y-carry || delta > MaxYear-y-carry {
		return Date{}, fmt.Errorf("calendar: year addition outside the date range")
	}
	era, year := FromAstronomicalYear(y + delta + carry)
	first, err := New(d.system, era, year, uint8(m), 1)
	if err != nil {
		return Date{}, err
	}
	raw := first.RataDie() + RataDie(d.day-1)
	lo := (Date{d.system, BeforeChrist, MaxYear, 1, 1}).RataDie()
	hi := (Date{d.system, AnnoDomini, MaxYear, 12, 31}).RataDie()
	if days < int64(lo-raw) || days > int64(hi-raw) {
		return Date{}, fmt.Errorf("calendar: day addition outside the date range")
	}
	return (raw + RataDie(days)).In(d.system), nil
}

// AstronomicalYear maps a (Era, Year) pair to a single signed year number
// with no discontinuity at the AD/BC boundary (year 1 BC -> 0, year 1 AD ->
// 1), matching Refs/Calendar/Dateconv.hs dmyDiff's yy1/yy2.
func AstronomicalYear(e Era, y int64) int64 {
	if e == AnnoDomini {
		return y
	}
	return 1 - y
}

// FromAstronomicalYear is the inverse of Astronomicalyear: it maps a signed
// astronomical year back to an (Era, Year) pair — astronomical 1 is 1 AD, 0 is
// 1 BC, -1 is 2 BC. There is no year zero in the Era/Year form. Matches the
// inline reclassification Refs/Calendar/Dateconv.hs dmyDiff does (fy1 >= 0 ->
// AD else 1 - fy1 BC).
func FromAstronomicalYear(a int64) (Era, int64) {
	if a >= 1 {
		return AnnoDomini, a
	}
	return BeforeChrist, 1 - a
}

// FirstOfMonth returns day 1 of d's month (same system/era/year/month). It
// holds no boundary logic; month/year stepping is PrevMonth/NextMonth/
// PrevYear/NextYear, the 1:1 ports of Refs/Calendar/Dateconv.hs.
func (d Date) FirstOfMonth() Date {
	return Date{system: d.system, era: d.era, year: d.year, month: d.month, day: 1}
}

// FirstOfYear returns 1 January of d's year (same system/era).
func (d Date) FirstOfYear() Date {
	return Date{system: d.system, era: d.era, year: d.year, month: 1, day: 1}
}

// Weekday returns d's day of week. The arithmetic underneath works on the
// linear day count, which is what makes it a single modulo; a caller holds
// a Date, so this is where it is spelled.
func (d Date) Weekday() Weekday { return d.RataDie().Weekday() }

// DayOfYear returns d's 1-based position within its own year: 1 for
// 1 January, 365 or 366 for 31 December. It is measured on the linear
// day count rather than by summing month lengths, so it stays correct
// across a calendar reform for exactly the reason RataDie does.
func (d Date) DayOfYear() int64 { return int64(d.RataDie()-d.FirstOfYear().RataDie()) + 1 }

// diffYMD breaks down the difference between two dates of the same System
// into whole years, months and days, ported from Refs/Calendar/Dateconv.hs
// dmyDiff. later must not be chronologically before earlier.
//
// That precondition is why this is not exported. It cannot be checked here
// -- a function handed two dates in the wrong order has no way to say so
// through three int64s -- and it is not the only one: both arguments must
// also already be in the same system, silently. Date.Diff establishes both
// before calling in, which is the only way either can be established.
func diffYMD(later, earlier Date) (years, months, days int64) {
	yy1 := AstronomicalYear(later.era, later.year)
	yy2 := AstronomicalYear(earlier.era, earlier.year)
	ydiff1 := yy1 - yy2
	mdiff1 := int64(later.month) - int64(earlier.month)
	ddiff1 := int64(later.day) - int64(earlier.day)

	var yd, md int64
	if mdiff1 < 0 {
		yd, md = ydiff1-1, mdiff1+12
	} else {
		yd, md = ydiff1, mdiff1
	}
	dd := ddiff1

	// Borrow whole months from the day count until it's non-negative.
	// fy1==0 is the sole boundary case where this looks like it conflates
	// AD year 0 (which doesn't exist) with 1 BC; it's not a bug -- at that
	// exact boundary IsLeapYear(c, AnnoDomini, 0) and the correct
	// IsLeapYear(c, BeforeChrist, 1) (== IsLeapYear(c, AnnoDomini, 1-1))
	// evaluate identically, since both reduce to IsLeapYear(c, AD, 0).
	for dd < 0 {
		var my, mm int64
		if md == 0 {
			my, mm = yd-1, 11
		} else {
			my, mm = yd, md-1
		}
		fm1 := int64(earlier.month) + mm
		fy2 := yy2 + my
		var fy1, fm int64
		if fm1 > 12 {
			fy1, fm = fy2+1, fm1-12
		} else {
			fy1, fm = fy2, fm1
		}
		var fe Era
		var fy int64
		if fy1 >= 0 {
			fe, fy = AnnoDomini, fy1
		} else {
			fe, fy = BeforeChrist, 1-fy1
		}
		dd += MonthDays(later.system, fe, fy, uint8(fm))
		md, yd = mm, my
	}
	return yd, md, dd
}

// Diff is the result of Date.Diff: the difference between two dates, with
// both endpoints normalised to a common System and ordered chronologically.
type Diff struct {
	Years, Months, Days int64
	// TotalDays is the absolute difference in linear day count between
	// the two dates (always >= 0), independent of the Years/Months/Days
	// calendar breakdown.
	TotalDays int64
	// Later and Earlier are a and b (in some order), both expressed in
	// System.
	Later, Earlier Date
	// System is the System both Later and Earlier are expressed
	// in: always a's original System, matching Dateconv.hs dateDiffDays
	// (which keeps the first argument's calendar system regardless of
	// which date turns out to be chronologically later).
	System System
	// Swapped is true if a was chronologically earlier than b, i.e. the
	// two inputs had to be swapped to get (Later, Earlier). Equivalent to
	// the negation of dateDiffDays's "sg" result.
	Swapped bool
}

// Diff computes the difference between d and other, ported from
// Refs/Calendar/Dateconv.hs dateDiffDays. It orders the two endpoints
// itself and expresses both in d's System: every system here shares the
// same linear day count (Date.RataDie), so re-expressing a date in another
// system never changes which day it names, only how it is written.
//
// It is a method because the result is asymmetric -- the answer comes back
// in the receiver's calendar -- and a method says which of the two that is
// without the reader having to remember an argument order.
func (d Date) Diff(other Date) Diff {
	return dateDiff(d, other)
}

func dateDiff(a, b Date) Diff {
	rawA, rawB := int64(a.RataDie()), int64(b.RataDie())
	system := a.system

	laterRaw, earlierRaw := rawA, rawB
	swapped := false
	if rawA < rawB {
		laterRaw, earlierRaw = rawB, rawA
		swapped = true
	}
	later := RataDie(laterRaw).In(system)
	earlier := RataDie(earlierRaw).In(system)
	years, months, days := diffYMD(later, earlier)

	return Diff{
		Years: years, Months: months, Days: days,
		TotalDays: laterRaw - earlierRaw,
		Later:     later, Earlier: earlier,
		System:  system,
		Swapped: swapped,
	}
}
