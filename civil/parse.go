// SPDX-License-Identifier: LGPL-3.0-or-later

package civil

import (
	"fmt"
	"strings"

	"go.one-one.info/calendar"
)

// timeErr reports a problem in the time-of-day half, at an offset measured
// in the whole input rather than in the tail this function happens to be
// walking -- a caller pointing at a character has only ever seen the whole
// string.
func timeErr(input string, offset int, format string, args ...any) error {
	return &calendar.ParseError{Input: input, Offset: offset, Problem: fmt.Sprintf(format, args...)}
}

// cutDigits2 reads exactly two decimal digits starting at *pos, advancing
// *pos past them. ok is false if there aren't two digits there.
func cutDigits2(s []byte, pos *int) (v uint8, ok bool) {
	p := *pos
	if len(s)-p < 2 || !isDigit(s[p]) || !isDigit(s[p+1]) {
		return 0, false
	}
	*pos = p + 2
	return (s[p]-'0')*10 + (s[p+1] - '0'), true
}

// Parse parses an ISO-8601 date (see [calendar.Parse]) optionally
// followed by "Thh[:mm[:ss[.fraction]]]" and a "Z" or "+hh[:mm]"/"-hh[:mm]" UTC offset
// suffix -- ported from Refs/Rust/strings.rs's Time::fromstr. A missing
// time-of-day defaults to midnight; a missing offset (no 'T' suffix at all,
// or no zone marker after the time) defaults to plain UTC. Seconds may be
// given as 60 (a leap second); Parse rejects that via Time.Ticks only if
// the resulting instant does not actually have one.
// A fraction belongs to explicitly supplied seconds. Decimal digits are
// converted exactly to the Dus field (ten-millionths of a scale second):
// fewer than seven digits are padded, and digits beyond seven must be zero.
// Unrepresentable precision is a ParseError at the first discarded nonzero
// digit, never silent rounding. Existing date/offset defaults are unchanged;
// this permissive parser is not a strict RFC 3339 profile.
//
// The date half is not re-parsed here: the string is cut at the 'T' and the
// head handed to calendar.Parse, which owns the grammar of a date. That
// is the whole of this package's claim on the calendar's parser, and it is
// why the calendar does not have to export a partial-parse entry point.
func Parse(s string) (Time, error) {
	head, rest, hasTime := strings.Cut(s, "T")
	date, err := calendar.Parse(head)
	if err != nil {
		return Time{}, fmt.Errorf("civil: %q: %w", s, err)
	}

	bs := []byte(rest)
	end := len(bs)
	pos := 0

	var hh, mm, ss uint8
	if hasTime {
		v, ok := cutDigits2(bs, &pos)
		if !ok {
			return Time{}, timeErr(s, len(head)+1+pos, "expected 2-digit hour")
		}
		hh = v
	}
	if hh > 23 {
		return Time{}, timeErr(s, len(head)+1+pos, "hour %d out of range", hh)
	}

	hasSeconds := false
	if pos < end && bs[pos] == ':' {
		pos++
		v, ok := cutDigits2(bs, &pos)
		if !ok {
			return Time{}, timeErr(s, len(head)+1+pos, "expected 2-digit minute")
		}
		mm = v
	}
	if mm > 59 {
		return Time{}, timeErr(s, len(head)+1+pos, "minute %d out of range", mm)
	}

	if pos < end && bs[pos] == ':' {
		pos++
		v, ok := cutDigits2(bs, &pos)
		if !ok {
			return Time{}, timeErr(s, len(head)+1+pos, "expected 2-digit second")
		}
		ss = v
		hasSeconds = true
	}
	if ss > 60 {
		return Time{}, timeErr(s, len(head)+1+pos, "second %d out of range", ss)
	}

	var dus uint32
	if hasSeconds && pos < end && bs[pos] == '.' {
		pos++
		start := pos
		for pos < end && isDigit(bs[pos]) {
			if pos-start < 7 {
				dus = dus*10 + uint32(bs[pos]-'0')
			} else if bs[pos] != '0' {
				return Time{}, timeErr(s, len(head)+1+pos, "fraction is not exactly representable in ten-millionths of a second")
			}
			pos++
		}
		if pos == start {
			return Time{}, timeErr(s, len(head)+1+pos, "expected decimal second fraction")
		}
		for digits := pos - start; digits < 7; digits++ {
			dus *= 10
		}
	}

	var offsetSecs int32
	if pos < end {
		switch bs[pos] {
		case 'Z':
			pos++
		case '+', '-':
			neg := bs[pos] == '-'
			pos++
			oh, ok := cutDigits2(bs, &pos)
			if !ok {
				return Time{}, timeErr(s, len(head)+1+pos, "expected 2-digit offset hour")
			}
			var om uint8
			if pos < end && bs[pos] == ':' {
				pos++
				om, ok = cutDigits2(bs, &pos)
				if !ok {
					return Time{}, timeErr(s, len(head)+1+pos, "expected 2-digit offset minute")
				}
			}
			if oh > 23 || om > 59 {
				return Time{}, timeErr(s, len(head)+1+pos, "offset %02d:%02d out of range", oh, om)
			}
			secs := int32(oh)*3600 + int32(om)*60
			if neg {
				secs = -secs
			}
			offsetSecs = secs
		default:
			return Time{}, timeErr(s, len(head)+1+pos, "unexpected trailing character %q in %q", bs[pos], s)
		}
	}
	if pos != end {
		return Time{}, timeErr(s, len(head)+1+pos, "trailing garbage")
	}

	c := Time{Date: date, Hours: hh, Minutes: mm, Seconds: ss, Dus: dus, Scale: ScaleUTC(offsetSecs)}
	if _, err := c.Ticks(); err != nil {
		return Time{}, err
	}
	return c, nil
}
