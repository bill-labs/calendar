// SPDX-License-Identifier: LGPL-3.0-or-later

package almanac

import "go.one-one.info/calendar"

// MonthGrid is one month laid out as a transposed calendar grid: one row
// per weekday (Monday..Sunday), with that weekday's day-of-month
// occurrences running left to right across the row -- ported from
// Calendar.hs calMonthList's grid layout (cml/cm/calLine). This is kept
// separate from any particular rendering (ANSI text in a terminal, HTML in
// web, ...) so every renderer shares the same grid math instead of each
// reimplementing it.
type MonthGrid struct {
	// Date is day 1 of the laid-out month (its Year/Month/System/Era are
	// what matter; Day is always 1).
	Date calendar.Date
	Rows [7]WeekdayRow
}

// WeekdayRow is one row of a MonthGrid: a single weekday's occurrences
// across the month. Cells[k].Day == 0 marks a blank cell -- a column
// (week) in which this weekday falls outside the month, in the grid's
// partial first or last week.
type WeekdayRow struct {
	Weekday calendar.Weekday
	Cells   [6]GridCell
}

// GridCell is one cell of a MonthGrid. A zero GridCell (Day == 0) is
// blank. Weekday duplicates the owning WeekdayRow's Weekday so a cell
// remains meaningful on its own (e.g. once a renderer has flattened rows
// into a different layout). Holidays is that day's holiday list (nil for
// none), letting any renderer derive its own holiday/weekend display
// priority without recomputing Describe itself.
type GridCell struct {
	Day      uint8
	Weekday  calendar.Weekday
	IsToday  bool
	IsMarked bool
	Holidays []HolidayID
}

// Emphasis ranks a cell's display weight when more than one could
// apply (e.g. a great feast that also falls on a Sunday). Ported from
// Style.hs's style-id priority (stadd1, the "lowest id wins" merge rule):
// great feast(1) < major holiday(3) < Saturday(4) < Sunday(5). Centralized
// here so every renderer (ANSI in a terminal, HTML on a page, ...) resolves
// the same cell the same way instead of re-deriving this priority order
// itself.
type Emphasis int

const (
	EmphasisNone Emphasis = iota
	EmphasisGreatFeast
	EmphasisMajorHoliday
	EmphasisSaturday
	EmphasisSunday
)

// Emphasis resolves c's display weight.
func (c GridCell) Emphasis() Emphasis {
	// One pass: a great feast wins wherever it stands in the list, so
	// meeting one ends the search, and a major holiday only has to be
	// remembered until the list is exhausted.
	major := false
	for _, h := range c.Holidays {
		switch h.Category() {
		case GreatFeast:
			return EmphasisGreatFeast
		case MajorHoliday:
			major = true
		}
	}
	if major {
		return EmphasisMajorHoliday
	}
	switch c.Weekday {
	case calendar.Saturday:
		return EmphasisSaturday
	case calendar.Sunday:
		return EmphasisSunday
	}
	return EmphasisNone
}

// gridColumnStart returns the day-of-month of weekday1to7 (1=Monday..
// 7=Sunday) in the grid's first (possibly partial) week, where
// firstMonday = 2 - (1..7 weekday of the 1st). Deliberately not clamped
// into [1,7]: a non-positive result means that weekday's first column
// belongs to the previous month and must render as a blank cell, not
// wrap around to the weekday's actual first in-month occurrence.
func gridColumnStart(firstMonday, weekday1to7 int64) int64 {
	return firstMonday + weekday1to7 - 1
}

func containsDay(marked []uint8, n uint8) bool {
	for _, m := range marked {
		if m == n {
			return true
		}
	}
	return false
}

// Grid lays out date's month (only its System/Era/Year/Month
// matter; Day is ignored) as a MonthGrid, flagging today's cell and every
// day in marked. tradition selects which religious holidays each cell's
// Holidays includes (see Describe).
func Grid(date, today calendar.Date, marked []uint8, tradition Tradition) MonthGrid {
	monthStart := calendar.MustNew(date.System(), date.Era(), date.Year(), date.Month(), 1)
	monthStartDOW := int64(monthStart.Weekday()) + 1
	firstMonday := 2 - monthStartDOW
	numDays := calendar.MonthDays(date.System(), date.Era(), date.Year(), date.Month())

	todayInSystem := today.RataDie().In(date.System())
	todayDay := int64(0)
	if todayInSystem.Era() == date.Era() && todayInSystem.Year() == date.Year() && todayInSystem.Month() == date.Month() {
		todayDay = int64(todayInSystem.Day())
	}

	grid := MonthGrid{Date: monthStart}
	for row := uint8(0); row < 7; row++ {
		wr := WeekdayRow{Weekday: calendar.Weekday(row)}
		n0 := gridColumnStart(firstMonday, int64(row)+1)
		for k := 0; k < 6; k++ {
			n := n0 + 7*int64(k)
			if n < 1 || n > numDays {
				continue // leaves the zero-value GridCell: Day 0, blank
			}
			cellDate := calendar.MustNew(date.System(), date.Era(), date.Year(), date.Month(), uint8(n))
			wr.Cells[k] = GridCell{
				Day:      uint8(n),
				Weekday:  calendar.Weekday(row),
				IsToday:  n == todayDay,
				IsMarked: containsDay(marked, uint8(n)),
				Holidays: HolidaysFor(cellDate, tradition),
			}
		}
		grid.Rows[row] = wr
	}
	return grid
}
