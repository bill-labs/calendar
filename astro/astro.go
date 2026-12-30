// SPDX-License-Identifier: LGPL-3.0-or-later

// Package astro computes Sun and Moon position-derived quantities
// (sunrise/sunset/solar noon/day length, lunar phase) entirely locally,
// from Jean Meeus's reduced "low precision" formulas (Astronomical
// Algorithms, 2nd ed.) -- no network calls, no ephemeris files.
//
// These formulas' trigonometric series, parameterized in TT (Terrestrial
// Time -- a uniform clock scale, TT = TAI + 32.184s exactly), stay
// accurate to a fraction of a degree far outside this package's
// supported date range. The actual binding constraint is ΔT = TT - UT1:
// every function here is handed a clock reading and uses it directly as
// the formulas' TT argument, with no ΔT correction, because rise/set
// times are themselves answers in UT1 (mean solar time, i.e. "what the
// Sun's hour angle says the local clock should read") -- so plugging in
// our clock reading as if it already were UT1/TT conflates two scales
// that drift apart from each other. That drift is not a property of
// which atomic timescale we keep internally (this module's TAI-native
// design gets the TAI->TT leg for free, no leap-second table needed);
// it is the Earth's rotation rate itself, an irregular physical
// quantity, known precisely only where it has actually been measured.
//
// Every function in this package takes/returns timescale.Ticks -- this
// project's single authoritative time representation -- not Go's
// time.Time. Converting a Ticks reading to TT only needs the exact,
// constant TAI->TT offset (ttOffsetTicks, 32.184s, the same in every
// era); converting it to a Julian Day Number is then pure linear
// arithmetic on timescale.Ticks.Split. Neither step touches a leap-second
// table or Go's calendar API: those only exist for UTC presentation, in
// whatever renders the result.
//
// [MinYear, MaxYear] is chosen so that ignoring ΔT entirely never costs
// more than about 45 seconds of rise/set-time error (comfortably inside
// "correct to the displayed minute"), using Morrison & Stephenson
// (2004)'s historical ΔT reconstruction and its 1-sigma uncertainty
// model (as tabulated by NASA/Espenak,
// https://eclipse.gsfc.nasa.gov/SEhelp/uncertainty2004.html):
//
//   - Past (telescopic/historical-eclipse record): uncertainty sigma =
//     0.8*((year-1820)/100)^2 seconds. This crosses 45s around year
//     1070 and is far smaller (single-digit seconds) through the
//     telescopic era 1700-1900 and the directly-measured era from 1900
//     on -- so 1100 keeps a safety margin on top of the 1070 crossing.
//   - Future: nothing analogous to an eclipse record exists yet, so the
//     uncertainty is modeled as a random walk in the length of day
//     (Huber's formula, calibrated 2005, M=2500yr, Q=0.058 ms^2/yr).
//     That crosses 45s around year 2096 and reaches a full minute by
//     ~2115 -- much tighter than the past side, precisely because nothing
//     has happened yet to measure. 2100 stays just under a minute.
//
// (For comparison, this package's previous MaxYear=2200 sat at
// sigma~144s -- almost two and a half minutes -- so it was silently
// wrong by more than its own "to the minute" claim.)
//
// Rather than silently extrapolate past that, every entry point returns
// ErrOutOfRange outside [MinYear, MaxYear]. The range is checked via
// timescale.Ticks.Split's linear day count, the same proleptic day count the
// rest of this module (calendar, holidays, date rendering) uses via
// calendar.Date.RataDie(), so this package's notion of "year" is anchored to
// the project's own timeline instead of the standard library's.
package astro

import (
	"fmt"

	"go.one-one.info/calendar"
	"go.one-one.info/calendar/timescale"
	sn "go.one-one.info/sn-go"
)

// j2000 is the Julian Day Number of the J2000.0 epoch (2000-01-01 12:00
// TT), the time origin every formula in this package measures from.
const j2000 = 2451545.0

// MinYear and MaxYear bound the supported date range; see the package
// doc comment for why.
const (
	MinYear = 1100
	MaxYear = 2100
)

// minRawDays and maxRawDays are [MinYear, MaxYear]'s first/last days,
// expressed on calendar.Date's linear proleptic day count (see the package
// doc comment for why this package's range check uses that scale
// instead of time.Time.Year()).
var (
	minRawDays = calendar.MustNew(calendar.Gregorian, calendar.AnnoDomini, MinYear, 1, 1).RataDie()
	maxRawDays = calendar.MustNew(calendar.Gregorian, calendar.AnnoDomini, MaxYear, 12, 31).RataDie()
)

// ErrOutOfRange is returned by every function in this package when asked
// about a date outside [MinYear, MaxYear].
//
// The bounds are written into the message from the constants rather than
// spelled out in the string. They were spelled out, which meant that moving
// MinYear or MaxYear left the error telling the caller the old range --
// a lie in the one place a caller looks to find out what the range is.
var ErrOutOfRange = fmt.Errorf("astro: date outside the supported range (%d-%d)", MinYear, MaxYear)

func checkRange(t timescale.Ticks) error {
	rawDays, _ := t.Split()
	if rawDays < minRawDays || rawDays > maxRawDays {
		return ErrOutOfRange
	}
	return nil
}

// ttOffsetTicks is the exact, constant TAI->TT leg (TT = TAI + 32.184s,
// always -- no leap-second table involved) applied before computing a
// Julian Day from a timescale.Ticks reading: 32.184s * 10,000,000 ticks/s.
const ttOffsetTicks timescale.Ticks = 321_840_000

// julianDay returns the Julian Day Number for the TT instant
// corresponding to TAI tick count t. 1721424.5 is the JD constant such
// that Ticks day 1 (0001-01-01 Gregorian AD, 00:00) lands on JD
// 1721425.5 -- the standard proleptic-Gregorian JD epoch -- verified by
// substitution against the Meeus calendar formula this function
// previously used.
func julianDay(t timescale.Ticks) float64 {
	rawDays, frac := (t + ttOffsetTicks).Split()
	return float64(rawDays) + frac + 1721424.5
}

// julianDayUT returns the Julian Day Number for TAI tick count t with
// no TT offset applied -- the UT1 approximation gmst's Earth-rotation
// formula needs (sidereal time tracks the Earth's actual rotation,
// i.e. UT1, not TT; the 32.184s TT leg julianDay adds would otherwise
// leak a ~32s, ~8 arcmin error into every hour-angle computation, far
// larger than the orbital-position truncations it would sit next to).
func julianDayUT(t timescale.Ticks) float64 {
	rawDays, frac := t.Split()
	return float64(rawDays) + frac + 1721424.5
}

func deg2rad(d float64) float64 { return d * sn.Pi / 180 }
func rad2deg(r float64) float64 { return r * 180 / sn.Pi }

// nutationAndObliquity returns the low-precision approximation of
// nutation in longitude (deltaPsi, degrees) and the true obliquity of
// the ecliptic (epsilon, degrees) at Julian centuries t from J2000, per
// Meeus ch. 25's reduced nutation terms. Both the Sun's and the Moon's
// apparent ecliptic longitude need the same deltaPsi correction --
// nutation is a frame effect, independent of which body is being
// described -- and both need epsilon to convert ecliptic to equatorial
// coordinates.
func nutationAndObliquity(t float64) (deltaPsi, epsilon float64) {
	omega := normDeg(125.04 - 1934.136*t)
	sinOmega, cosOmega := sn.FloatSinCos(deg2rad(omega))
	deltaPsi = -0.00569 - 0.00478*sinOmega
	epsilon0 := 23 + (26+21.448/60)/60 - (46.8150*t+0.00059*t*t-0.001813*t*t*t)/3600
	epsilon = epsilon0 + 0.00256*cosOmega
	return
}

// eclipticToEquatorial converts ecliptic longitude/latitude (degrees)
// to right ascension/declination (degrees) given the true obliquity
// epsilon (degrees), per Meeus ch. 13.
func eclipticToEquatorial(lonDeg, latDeg, epsilonDeg float64) (raDeg, decDeg float64) {
	lonR, latR, epsR := deg2rad(lonDeg), deg2rad(latDeg), deg2rad(epsilonDeg)
	sinLon, cosLon := sn.FloatSinCos(lonR)
	sinLat, cosLat := sn.FloatSinCos(latR)
	sinEps, cosEps := sn.FloatSinCos(epsR)
	ra := sn.FloatAtan2(sinLon*cosEps-sn.FloatTan(latR)*sinEps, cosLon)
	dec := sn.FloatAsin(sinLat*cosEps + cosLat*sinEps*sinLon)
	return normDeg(rad2deg(ra)), rad2deg(dec)
}

// gmst returns the Greenwich mean sidereal time (degrees, [0,360)) at
// Julian Day jd, per Meeus ch. 12 eq. 12.4. Mean (rather than apparent,
// i.e. nutation-corrected) sidereal time is within a fraction of an
// arcsecond of apparent ST, which is immaterial next to this package's
// other truncations.
func gmst(jd float64) float64 {
	t := (jd - j2000) / 36525
	theta := 280.46061837 + 360.98564736629*(jd-j2000) + 0.000387933*t*t - t*t*t/38710000
	return normDeg(theta)
}

// normDeg reduces d to [0,360).
func normDeg(d float64) float64 {
	d = sn.FloatMod(d, 360)
	if d < 0 {
		d += 360
	}
	return d
}
