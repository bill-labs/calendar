// SPDX-License-Identifier: LGPL-3.0-or-later

package almanac

import "go.one-one.info/calendar"

// RelativeDiff is the difference between a date and some reference date
// ("today"), broken into a year/month/day magnitude plus a signed total
// day count (positive if the date is on or after the reference, negative
// if before). Ported from the diffY/diffM/diffD/diffDD/diffDDSign fields
// of Calendar.hs's DateDesc.
type RelativeDiff struct {
	Years, Months, Days int64
	// TotalDays is signed: >= 0 if the described date is on or after the
	// reference date, < 0 if before.
	TotalDays int64
}

func computeRelativeDiff(date, reference calendar.Date) RelativeDiff {
	r := date.Diff(reference)
	total := r.TotalDays
	if r.Swapped {
		total = -total
	}
	return RelativeDiff{Years: r.Years, Months: r.Months, Days: r.Days, TotalDays: total}
}

// zodiacStart holds the day-of-year (1-based) each Western zodiac sign
// begins on, ported from Calendar.hs zodiacStart. The trailing 366 is a
// sentinel so the day-356..365/366 lookup terminates without reading past
// the array.
var zodiacStart = [14]int64{1, 20, 50, 80, 110, 141, 172, 204, 235, 266, 296, 326, 356, 366}

// zodiacSign scans zodiacStart for the last boundary dayOfYear has reached.
// The loop is bounded by the table rather than only by the sentinel: the
// sentinel is what makes the scan stop on real input, and the bound is what
// keeps a day-of-year outside the calendar's own range from reading past
// the array.
func zodiacSign(c calendar.System, e calendar.Era, y, dayOfYear int64) int {
	leap := calendar.IsLeapYear(c, e, y)
	n := 0
	for n < len(zodiacStart) {
		start := zodiacStart[n]
		// From the fourth sign on, a leap day has already passed and has
		// pushed every later boundary one day out.
		if n > 2 && leap {
			start++
		}
		if dayOfYear < start {
			break
		}
		n++
	}
	return ((n-1)%12 + 12) % 12
}

// Description is the full computed description of a single date, ported
// from the descriptive (non-rendering) fields of Calendar.hs's DateDesc /
// Style.hs's DateInfo: everything needed to render a day, independent of
// how that rendering is laid out.
type Description struct {
	Date       calendar.Date
	Weekday    calendar.Weekday
	DayOfYear  int64
	WeekNumber int64
	// OtherSystems holds the same instant expressed in the two
	// CalendarSystems other than Date.System().
	OtherSystems [2]calendar.Date
	// ChineseStem (0..4) and ChineseBranch (0..11) index ChineseYearName's
	// element/animal tables.
	ChineseStem, ChineseBranch int
	// ZodiacSign indexes ZodiacSignName (0..11).
	ZodiacSign int
	// Holidays lists every holiday/observance falling on Date, in the
	// same order Style.hs's infoByDate assembles them (movable Orthodox
	// feasts and fixed Orthodox feasts, then secular fixed holidays, then
	// day-of-year and Nth-weekday observances).
	Holidays []HolidayID
	// Today is Date's difference from the reference date passed to
	// Describe.
	Today RelativeDiff
}

// Describe computes the full Description of date, relative to a
// reference date today (used for Description.Today), including only
// tradition's religious holidays (see Tradition; secular/year-day/
// month-weekday holidays are unaffected by tradition). TraditionBoth
// pairs Western with Old Calendarist Orthodoxy, the pairing that shows
// the two Christmases apart; New Calendarist Orthodoxy has to be asked
// for by name. Ported from Calendar.hs descOfDate (date-derived fields)
// and Style.hs infoByDate (holiday list assembly).
func Describe(date calendar.Date, today calendar.Date, tradition Tradition) Description {
	rawDays := date.RataDie()
	dayOfYear := date.DayOfYear()

	var others [2]calendar.Date
	i := 0
	for _, s := range [3]calendar.System{calendar.Gregorian, calendar.Julian, calendar.RevisedJulian} {
		if s != date.System() {
			others[i] = rawDays.In(s)
			i++
		}
	}

	yy := int64(date.Year())
	if date.Era() == calendar.BeforeChrist {
		// Keep the 60-year stem/branch cycle correct for the maximum
		// supported year, matching Calendar.hs's chineseYear/descOfDate.
		yy = 100021 - date.Year()
	}
	stem := int((yy % 10) / 2)
	branch := int(yy % 12)

	_, weekNum := date.ISOWeek()

	return Description{
		Date:          date,
		Weekday:       date.Weekday(),
		DayOfYear:     dayOfYear,
		WeekNumber:    weekNum,
		OtherSystems:  others,
		ChineseStem:   stem,
		ChineseBranch: branch,
		ZodiacSign:    zodiacSign(date.System(), date.Era(), date.Year(), dayOfYear),
		Holidays:      HolidaysFor(date, tradition),
		Today:         computeRelativeDiff(date, today),
	}
}
