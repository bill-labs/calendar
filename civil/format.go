// SPDX-License-Identifier: LGPL-3.0-or-later

package civil

import (
	"strconv"
	"strings"

	"go.one-one.info/calendar"
)

var monthNames = [12]string{
	"January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December",
}

var dayNames = [7]string{
	"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday",
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

// putnum writes n right-justified in a field of width digits, padded
// with '0' if zeroPad else ' '.
func putnum(b *strings.Builder, n int64, width int, zeroPad bool) {
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.FormatInt(n, 10)
	if neg {
		b.WriteByte('-')
	}
	if pad := width - len(s); pad > 0 {
		ch := byte(' ')
		if zeroPad {
			ch = '0'
		}
		for i := 0; i < pad; i++ {
			b.WriteByte(ch)
		}
	}
	b.WriteString(s)
}

// Format renders c according to layout, a strftime-style format string
// ported from Refs/Rust/strings.rs's TimeFmt -- a fixed, hardcoded
// English month/weekday vocabulary independent of this project's i18n
// package (which serves UI localization elsewhere via
// calendar.MonthName/WeekdayName): this is meant as a general-purpose,
// locale-independent formatter (logs, debug output, config files), not
// page rendering.
//
// Supported directives: %a %A %b %h %B %c %C %d %D %x %e %F %f %G %g %H
// %I %j %k %l %m %M %n %p %P %r %R %S %s %t %T %X %u %U %V %w %W %y %Y
// %z %:z %Z %+ %% and the precision-controlled %.<n>f (fractional seconds,
// n=0..12 digits, default 6). Beyond standard strftime: %~y/%~Y (signed
// numeric year with an explicit " BC"/" AD" suffix) and %~Z/%~C/%~c
// (time scale and calendar system names, independent of %Z/civil zone
// naming below).
//
// None of %G %g %U %V %W %s %z %Z %+ were wired up in the
// Refs/Rust/strings.rs source this was ported from, which left them as
// XXX placeholders:
//   - %G/%g (ISO week-year) and %V (ISO week number) use Date.ISOWeek --
//     the same algorithm calendar.Describe's WeekNumber already used
//     (ported from Refs/Calendar/Calendar.hs's weekNum), promoted to timescale
//     so both callers share it instead of each keeping their own copy.
//   - %U/%W are the different, non-ISO "simple" week numbering (00-53,
//     no year rollover, days before the year's first Sunday/Monday are
//     week 00).
//   - %s is Civil.Ticks's instant reduced to a Unix time_t (see
//     Ticks.Unix for the leap-second freeze this implies) -- a
//     deliberate exception to this project's no-Unix-time rule
//     elsewhere, made only because %s's entire reason to exist *is*
//     producing that representation for interop.
//   - %z is the numeric UTC offset already carried in Civil.Scale, and
//     %:z (GNU date's spelling) is the same offset written "+03:00" --
//     the form RFC 3339 and ISO 8601 require.
//   - %Z is a civil zone's name/abbreviation (e.g. "MSK") if the Civil
//     carries one (see ScaleUTCNamed/FromTime) -- timescale itself never
//     consults tzdata to produce one; for Scale == ScaleTAI/ScaleGPST it
//     prints the scale name (matching %~Z); for an unnamed ScaleUTC(n)
//     offset it's blank (no name to report; see %z for the number).
//   - %+ is an alias for %c (Refs left it as a separate, never-specified
//     "date(1) format" placeholder distinct from %c only in principle).
//
// %E %O are still recognized but produce no output -- genuinely
// unimplemented, since they're locale-dependent (alternate calendar
// eras / numeral systems) and this project has neither right now.
func (c Time) Format(layout string) string {
	var b strings.Builder
	bs := []byte(layout)
	cpos, start := 0, 0
	for cpos < len(bs) {
		if bs[cpos] != '%' {
			cpos++
			continue
		}
		if cpos > start {
			b.Write(bs[start:cpos])
		}
		cpos++
		start = cpos
		if cpos == len(bs) {
			break
		}
		step := c.formatDirective(&b, bs[cpos:])
		cpos += step
		start = cpos
	}
	if len(bs) > start {
		b.Write(bs[start:])
	}
	return b.String()
}

// formatDirective renders the directive starting at rest[0] (the
// character immediately after a '%') and returns how many bytes of
// rest it consumed.
func (c Time) formatDirective(b *strings.Builder, rest []byte) int {
	switch rest[0] {
	case 'a':
		b.WriteString(dayNames[c.Weekday()][:3])
	case 'A':
		b.WriteString(dayNames[c.Weekday()])
	case 'b', 'h':
		b.WriteString(monthNames[c.Date.Month()-1][:3])
	case 'B':
		b.WriteString(monthNames[c.Date.Month()-1])
	case 'c':
		b.WriteString(c.Format("%a %b %e %H:%M:%S %Y"))
	case 'C':
		putnum(b, floorCentury(c.zyear()), 2, true)
	case 'd':
		putnum(b, int64(c.Date.Day()), 2, true)
	case 'D', 'x':
		b.WriteString(c.Format("%m/%d/%y"))
	case 'e':
		putnum(b, int64(c.Date.Day()), 2, false)
	case 'F':
		// %Y-%m-%d, per POSIX -- and not %Y/%m/%d, which is what the
		// Refs/Rust/strings.rs port of this directive wrote. That was a
		// plain slip rather than a variant convention: %F is the ISO
		// 8601 date and nothing else, `date +%F` is the single most
		// common use of any of these directives, and %D two cases up
		// already writes the C-locale slashed form, so the two were not
		// even consistent with each other. A formatter whose stated job
		// is producing "a timestamp other software can parse" cannot
		// hand out a %F that no ISO 8601 parser accepts.
		b.WriteString(c.Format("%Y-%m-%d"))
	case 'G':
		weekYear, _ := c.Date.ISOWeek()
		putnum(b, weekYear, 4, true)
	case 'g':
		weekYear, _ := c.Date.ISOWeek()
		putnum(b, yearWithinCentury(weekYear), 2, true)
	case 'f':
		// Refs/Rust/strings.rs's %f doesn't zero-pad its 9-digit
		// nanosecond field (unlike %.9f, which computes the identical
		// value and does zero-pad it) -- a plain inconsistency, not a
		// deliberate design choice; zero-padded here so %f is actually
		// fixed-width as its width=9 implies.
		putnum(b, int64(c.Dus)*100, 9, true)
	case 'H':
		putnum(b, int64(c.Hours), 2, true)
	case 'I':
		putnum(b, int64(c.hours12()), 2, true)
	case 'j':
		putnum(b, c.dayOfYear(), 3, true)
	case 'k':
		putnum(b, int64(c.Hours), 2, false)
	case 'l':
		putnum(b, int64(c.hours12()), 2, false)
	case 'm':
		putnum(b, int64(c.Date.Month()), 2, true)
	case 'M':
		putnum(b, int64(c.Minutes), 2, true)
	case 'n':
		b.WriteByte('\n')
	case 'p':
		if c.Hours < 12 {
			b.WriteString("AM")
		} else {
			b.WriteString("PM")
		}
	case 'P':
		if c.Hours < 12 {
			b.WriteString("am")
		} else {
			b.WriteString("pm")
		}
	case 'r':
		b.WriteString(c.Format("%I:%M:%S %p"))
	case 'R':
		b.WriteString(c.Format("%H:%M"))
	case 's':
		if ticks, err := c.Ticks(); err == nil {
			putnum(b, ticks.Unix(), 1, false)
		}
	case 'S':
		putnum(b, int64(c.Seconds), 2, true)
	case 't':
		b.WriteByte('\t')
	case 'T', 'X':
		b.WriteString(c.Format("%H:%M:%S"))
	case 'u':
		putnum(b, int64(c.Weekday())+1, 1, true)
	case 'U':
		putnum(b, c.weekNumberUS(true), 2, true)
	case 'V':
		_, week := c.Date.ISOWeek()
		putnum(b, week, 2, true)
	case 'w':
		v := c.Weekday() + 1
		if v == 7 {
			v = 0
		}
		putnum(b, int64(v), 1, true)
	case 'W':
		putnum(b, c.weekNumberUS(false), 2, true)
	case 'y':
		putnum(b, yearWithinCentury(c.zyear()), 2, true)
	case 'Y':
		putnum(b, c.zyear(), 4, true)
	case 'Z':
		switch c.Scale.kind {
		case scaleTAI:
			b.WriteString("TAI")
		case scaleGPST:
			b.WriteString("GPST")
		default: // scaleUTC
			switch {
			case c.Scale.name != "":
				b.WriteString(c.Scale.name)
			case c.Scale.offsetSecs == 0:
				b.WriteString("UTC")
			}
			// else: an unnamed non-zero offset (plain ScaleUTC(n), no
			// FromTime/ScaleUTCNamed) has no zone name to report -- left
			// blank rather than guessed; use %z for the numeric offset.
		}
	case 'z':
		// Only meaningful for an explicit UTC+offset scale -- TAI/GPST
		// have no "zone offset" concept (see %~Z for naming the scale
		// itself instead).
		c.writeUTCOffset(b, false)
	case ':':
		return c.formatColonOffset(b, rest)
	case '%':
		b.WriteByte('%')
	case '+':
		b.WriteString(c.Format("%c"))
	case '.':
		return c.formatFracSeconds(b, rest)
	case '~':
		return c.formatExtension(b, rest)
	}
	return 1
}

// writeUTCOffset writes the numeric UTC offset of c's scale, as
// "+hhmm" or, with colon, "+hh:mm". Nothing is written for TAI or GPST:
// those scales have no offset from UTC that a zone designator could
// name, and a "+0000" there would claim they were UTC.
func (c Time) writeUTCOffset(b *strings.Builder, colon bool) {
	if c.Scale.kind != scaleUTC {
		return
	}
	off := c.Scale.offsetSecs
	sign := byte('+')
	if off < 0 {
		sign, off = '-', -off
	}
	b.WriteByte(sign)
	putnum(b, int64(off/3600), 2, true)
	if colon {
		b.WriteByte(':')
	}
	putnum(b, int64((off/60)%60), 2, true)
}

// formatColonOffset implements "%:z", GNU date's colon-separated form of
// %z. It exists because it is the offset RFC 3339 and ISO 8601 want --
// "+03:00", not "+0300" -- so without it the one directive set that can
// write a machine-readable timestamp cannot write the machine-readable
// timestamp people actually ask for.
//
// A "%:" followed by anything else is not a directive: the colon is
// written through as itself, the way %~ and %. already do with a spec
// they cannot read.
func (c Time) formatColonOffset(b *strings.Builder, rest []byte) int {
	if len(rest) < 2 || rest[1] != 'z' {
		b.WriteByte(':')
		return 1
	}
	c.writeUTCOffset(b, true)
	return 2
}

// formatFracSeconds implements "%.<n>f" (n=0..12, default 6): always
// writes the leading '.', then the digits only if the directive parses
// cleanly all the way through a trailing 'f' -- matching
// Refs/Rust/strings.rs's behavior of leaving a lone '.' in the output
// for a malformed precision spec instead of erroring.
func (c Time) formatFracSeconds(b *strings.Builder, rest []byte) int {
	b.WriteByte('.')
	rv := 1
	prec, ndig, i := 0, 0, 1
	bad := false
	for i < len(rest) && isDigit(rest[i]) {
		if ndig == 0 && rest[i] == '0' {
			bad = true
			break
		}
		ndig++
		if ndig > 2 {
			bad = true
			break
		}
		prec = prec*10 + int(rest[i]-'0')
		i++
	}
	if !bad && prec > 12 {
		bad = true
	}
	if !bad && i < len(rest) && rest[i] == 'f' {
		rv = i + 1
		frac := int64(c.Dus)
		if prec == 0 {
			prec = 6
		}
		switch {
		case prec > 7:
			for k := 7; k < prec; k++ {
				frac *= 10
			}
		case prec < 7:
			for k := prec; k < 7; k++ {
				frac /= 10
			}
		}
		putnum(b, frac, prec, true)
	}
	return rv
}

// formatExtension implements the "%~y"/"%~Y"/"%~Z"/"%~C"/"%~c" custom
// directives.
func (c Time) formatExtension(b *strings.Builder, rest []byte) int {
	if len(rest) < 2 {
		b.WriteByte('~')
		return 1
	}
	switch rest[1] {
	case 'y', 'Y':
		putnum(b, c.Date.Year(), 1, false)
		switch c.Date.Era() {
		case calendar.BeforeChrist:
			b.WriteString(" BC")
		case calendar.AnnoDomini:
			if rest[1] == 'Y' {
				b.WriteString(" AD")
			}
		}
	case 'Z':
		b.WriteString(c.Scale.String())
	case 'C', 'c':
		switch c.Date.System() {
		case calendar.Gregorian:
			if rest[1] == 'C' {
				b.WriteString("Gregorian")
			}
		case calendar.Julian:
			b.WriteString("Julian")
		case calendar.RevisedJulian:
			b.WriteString("RevisedJulian")
		}
	default:
		b.WriteByte('~')
		return 1
	}
	return 2
}

// The components obey year = 100*century + within, with within in 0..99,
// including astronomical zero and negative centuries. Full %Y/%G retain
// their signed, minimum-four-digit magnitude spelling.
func floorCentury(year int64) int64 {
	q := year / 100
	if year%100 < 0 {
		q--
	}
	return q
}
func yearWithinCentury(year int64) int64 {
	r := year % 100
	if r < 0 {
		r += 100
	}
	return r
}
