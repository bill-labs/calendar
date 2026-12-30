// SPDX-License-Identifier: LGPL-3.0-or-later

package calendar

import "fmt"

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

// ParseError is what Parse returns for input it cannot read: what was
// expected, where in the input, and the input itself.
//
// The offset is the whole reason this is a type. A caller rendering a
// diagnostic wants to point at the character that went wrong, and it could
// not do that with a string: re-finding the position by parsing the message
// is worse than not pointing at all. civil.Parse wraps this rather than
// restating it, so errors.As reaches the offset through either entry point.
type ParseError struct {
	// Input is the string that was being read.
	Input string
	// Offset is the byte position in Input where reading stopped. It is
	// len(Input) when the input simply ended too early.
	Offset int
	// Problem says what was wrong, without repeating the input.
	Problem string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("calendar: %s at offset %d in %q", e.Problem, e.Offset, e.Input)
}

// parseErr builds a ParseError, formatting problem with the given
// arguments.
func parseErr(input string, offset int, format string, args ...any) *ParseError {
	return &ParseError{Input: input, Offset: offset, Problem: fmt.Sprintf(format, args...)}
}

// cutDigits2 reads exactly two decimal digits starting at *pos,
// advancing *pos past them. ok is false if there aren't two digits
// there.
func cutDigits2(s []byte, pos *int) (v uint8, ok bool) {
	p := *pos
	if len(s)-p < 2 || !isDigit(s[p]) || !isDigit(s[p+1]) {
		return 0, false
	}
	v = (s[p]-'0')*10 + (s[p+1] - '0')
	*pos = p + 2
	return v, true
}

// Parse reads an ISO-8601 calendar date: a (possibly signed) year
// optionally followed by "-MM[-DD]" (calendar date) or "-DDD" (ordinal
// date, day of year) -- ported from Refs/Rust/strings.rs's
// Date::fromstr. A leading "-" sign, or a year of "0000", selects 1 BC
// using ISO 8601's astronomical year numbering ("-0001" is 2 BC, etc.
// -- see AstronomicalYear); a missing month/day defaults to January 1.
//
// Every error it returns is a *ParseError, which carries the offset the
// reading stopped at.
func Parse(s string) (Date, error) {
	bs := []byte(s)
	d, pos, err := cutDate(bs, 0)
	if err != nil {
		return Date{}, err
	}
	if pos != len(bs) {
		return Date{}, parseErr(s, pos, "trailing text after the date")
	}
	return d, nil
}

func cutDate(bs []byte, pos int) (Date, int, error) {
	in := string(bs)
	end := len(bs)
	if pos == end {
		return Date{}, pos, parseErr(in, pos, "empty date")
	}

	sign := byte('0')
	if bs[pos] == '+' || bs[pos] == '-' {
		sign = bs[pos]
		pos++
		if pos == end {
			return Date{}, pos, parseErr(in, pos, "lone sign in date")
		}
	}

	var year int64
	digits := 0
	for pos < end && isDigit(bs[pos]) {
		digit := int64(bs[pos] - '0')
		// Reject before multiplication: a wrapped year can look valid again.
		if year > (MaxYear-digit)/10 {
			return Date{}, pos, parseErr(in, pos, "year out of range 1..%d", MaxYear)
		}
		year = year*10 + digit
		digits++
		pos++
	}
	if digits == 0 {
		return Date{}, pos, parseErr(in, pos, "no year digits in date")
	}

	era := AnnoDomini
	if sign == '-' || year == 0 {
		year++
		era = BeforeChrist
	}
	if year > MaxYear {
		return Date{}, pos, parseErr(in, pos, "year out of range 1..%d", MaxYear)
	}

	var month, day uint8
	if pos < end {
		if bs[pos] != '-' {
			return Date{}, pos, parseErr(in, pos, "expected '-' after year")
		}
		pos++
		mm, ok := cutDigits2(bs, &pos)
		if !ok {
			return Date{}, pos, parseErr(in, pos, "expected 2-digit month or ordinal day after year")
		}
		rv := uint32(mm)
		if pos < end && isDigit(bs[pos]) {
			// A third contiguous digit makes this an ordinal "YYYY-DDD"
			// date (rv becomes the 1..366 day-of-year), not "YYYY-MM".
			// splitMonthDay takes a 0-based day-within-year, hence rv-1
			// (Refs/Rust/strings.rs's cutstr passes its 1-based rv
			// straight into yday_split, which is 0-based everywhere else
			// it's used in that file -- an off-by-one not propagated
			// here).
			rv = rv*10 + uint32(bs[pos]-'0')
			pos++
			last := uint32(365)
			if IsLeapYear(Gregorian, era, year) {
				last++
			}
			if rv < 1 || rv > last {
				return Date{}, pos, parseErr(in, pos, "ordinal day %d out of range 1..%d", rv, last)
			}
			month, day = splitMonthDay(Gregorian, era, year, int64(rv)-1)
		} else {
			month = uint8(rv)
		}
	} else {
		month, day = 1, 1
	}
	if month < 1 || month > 12 {
		return Date{}, pos, parseErr(in, pos, "month %d out of range", month)
	}

	if day == 0 {
		if pos < end {
			if bs[pos] != '-' {
				return Date{}, pos, parseErr(in, pos, "expected '-' before day")
			}
			pos++
			dd, ok := cutDigits2(bs, &pos)
			if !ok {
				return Date{}, pos, parseErr(in, pos, "expected 2-digit day")
			}
			day = dd
		} else {
			day = 1
		}
	}
	d, err := New(Gregorian, era, year, month, day)
	if err != nil {
		return Date{}, pos, parseErr(in, pos, "%v", err)
	}
	return d, pos, nil
}
