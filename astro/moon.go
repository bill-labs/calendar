// SPDX-License-Identifier: LGPL-3.0-or-later

package astro

import (
	"time"

	"go.one-one.info/calendar/timescale"
	sn "go.one-one.info/sn-go"
)

// synodicMonthDays is the mean synodic month length, used to convert
// an elongation angle into an "age of the Moon" in days. It changes by
// a negligible amount (a fraction of a second per century) across this
// package's supported date range.
const synodicMonthDays = 29.530588853

// MoonPhase names one of the 8 conventional lunar phase buckets.
type MoonPhase int

const (
	NewMoon MoonPhase = iota
	WaxingCrescent
	FirstQuarter
	WaxingGibbous
	FullMoon
	WaningGibbous
	LastQuarter
	WaningCrescent
)

func (p MoonPhase) String() string {
	switch p {
	case NewMoon:
		return "New Moon"
	case WaxingCrescent:
		return "Waxing Crescent"
	case FirstQuarter:
		return "First Quarter"
	case WaxingGibbous:
		return "Waxing Gibbous"
	case FullMoon:
		return "Full Moon"
	case WaningGibbous:
		return "Waning Gibbous"
	case LastQuarter:
		return "Last Quarter"
	case WaningCrescent:
		return "Waning Crescent"
	default:
		return "Unknown"
	}
}

// moonPhaseKeys maps each MoonPhase to its stable locale catalog key
// suffix, localized as "moon."+key. The computation layer emits this
// key, never a localized string: localization is the front-end's job.
var moonPhaseKeys = [...]string{
	NewMoon:        "newMoon",
	WaxingCrescent: "waxingCrescent",
	FirstQuarter:   "firstQuarter",
	WaxingGibbous:  "waxingGibbous",
	FullMoon:       "fullMoon",
	WaningGibbous:  "waningGibbous",
	LastQuarter:    "lastQuarter",
	WaningCrescent: "waningCrescent",
}

// Key returns p's stable, locale-independent catalog key (see
// moonPhaseKeys); a caller renders it in the active language. String()
// remains the fixed English Stringer default for logs/debugging.
func (p MoonPhase) Key() string {
	if int(p) < 0 || int(p) >= len(moonPhaseKeys) {
		return ""
	}
	return moonPhaseKeys[p]
}

// moonPhaseSlugs maps each MoonPhase to a CSS class suffix, mirroring
// calendar.ZodiacSignSlug/ChineseAnimalSlug's "exported slug lives in
// the data package" convention.
var moonPhaseSlugs = [...]string{
	NewMoon:        "new",
	WaxingCrescent: "waxing-crescent",
	FirstQuarter:   "first-quarter",
	WaxingGibbous:  "waxing-gibbous",
	FullMoon:       "full",
	WaningGibbous:  "waning-gibbous",
	LastQuarter:    "last-quarter",
	WaningCrescent: "waning-crescent",
}

// Slug returns p's locale-independent renderer slug.
func (p MoonPhase) Slug() string {
	if int(p) < 0 || int(p) >= len(moonPhaseSlugs) {
		return ""
	}
	return moonPhaseSlugs[p]
}

// MoonInfo is the Moon's phase at a given instant.
type MoonInfo struct {
	Phase MoonPhase
	// Illumination is the fraction (0-1) of the Moon's visible disk lit
	// by the Sun.
	Illumination float64
	// AgeDays is the time since the most recent new moon, in days.
	AgeDays float64
}

// lunarElements returns the Moon's mean longitude Lp, mean elongation D
// from the Sun, the Sun's mean anomaly M, the Moon's mean anomaly M',
// and the Moon's argument of latitude F (all in degrees, normalized to
// [0,360)) at Julian Day jd, per Meeus ch. 47's mean elements.
func lunarElements(jd float64) (lp, d, m, mPrime, f float64) {
	t := (jd - j2000) / 36525
	lp = normDeg(218.3164477 + 481267.88123421*t - 0.0015786*t*t + t*t*t/538841 - t*t*t*t/65194000)
	d = normDeg(297.8501921 + 445267.1114034*t - 0.0018819*t*t + t*t*t/545868 - t*t*t*t/113065000)
	m = normDeg(357.5291092 + 35999.0502909*t - 0.0001536*t*t + t*t*t/24490000)
	mPrime = normDeg(134.9633964 + 477198.8675055*t + 0.0087414*t*t + t*t*t/69699 - t*t*t*t/14712000)
	f = normDeg(93.2720950 + 483202.0175233*t - 0.0036539*t*t - t*t*t/3526000 + t*t*t*t/863310000)
	return
}

// lunarLongDistTerm is one row of Meeus Table 47.A: the longitude
// (sigmaL, a sine term) and distance (sigmaR, a cosine term) periodic
// corrections that share the same (D, M, M', F) argument.
type lunarLongDistTerm struct {
	d, m, mp, f int
	sigmaL      float64 // 0.000001 degree
	sigmaR      float64 // 0.001 km
}

// lunarLongDistTerms is the 15 largest-amplitude terms of Meeus Table
// 47.A (of ~60 total) -- enough to keep longitude/distance error well
// under the few-arcminute, few-hundred-km budget this package already
// accepted for the Moon before adding latitude/distance (see
// lunarPosition's doc comment for why that's still enough once those
// are used for rise/set timing too).
var lunarLongDistTerms = []lunarLongDistTerm{
	{0, 0, 1, 0, 6288774, -20905355},
	{2, 0, -1, 0, 1274027, -3699111},
	{2, 0, 0, 0, 658314, -2955968},
	{0, 0, 2, 0, 213618, -569925},
	{0, 1, 0, 0, -185116, 48888},
	{0, 0, 0, 2, -114332, -3149},
	{2, 0, -2, 0, 58793, 246158},
	{2, -1, -1, 0, 57066, -152138},
	{2, 0, 1, 0, 53322, -170733},
	{2, -1, 0, 0, 45758, -204586},
	{0, 1, -1, 0, -40923, -129620},
	{1, 0, 0, 0, -34720, 108743},
	{0, 1, 1, 0, -30383, 104755},
	{2, 0, 0, -2, 15327, 10321},
	{0, 0, 1, 2, -12528, 0},
}

// lunarLatTerm is one row of Meeus Table 47.B: the latitude (sigmaB, a
// sine term) periodic correction.
type lunarLatTerm struct {
	d, m, mp, f int
	sigmaB      float64 // 0.000001 degree
}

// lunarLatTerms is the 15 largest-amplitude terms of Meeus Table 47.B
// (of ~60 total), the same truncation depth as lunarLongDistTerms. Its
// leading term alone (5.13 degrees) dwarfs everything dropped, so this
// truncation -- unlike longitude's, where the leading term is much
// closer in size to the rest -- loses very little.
var lunarLatTerms = []lunarLatTerm{
	{0, 0, 0, 1, 5128122},
	{0, 0, 1, 1, 280602},
	{0, 0, 1, -1, 277693},
	{2, 0, 0, -1, 173237},
	{2, 0, -1, 1, 55413},
	{2, 0, -1, -1, 46271},
	{2, 0, 0, 1, 32573},
	{0, 0, 2, 1, 17198},
	{2, 0, 1, -1, 9266},
	{0, 0, 2, -1, 8822},
	{2, -1, 0, -1, 8216},
	{2, 0, -2, -1, 4324},
	{2, 0, 1, 1, 4200},
	{2, 1, 0, -1, -3359},
	{2, -1, -1, 1, 2463},
}

// lunarPosition returns the Moon's apparent geocentric ecliptic
// longitude and latitude (degrees) and its distance from Earth's
// center (km) at Julian Day jd, from the 15 largest terms of Meeus's
// full periodic series (ch. 47, tables 47.A/47.B) -- a deeper
// truncation than mean elements alone, accurate to within a few
// arcminutes in longitude/latitude and a few hundred km in distance.
// At the Moon's ~15 deg/hr apparent motion near the horizon (dominated
// by Earth's rotation, same as the Sun's), a few arcminutes of position
// error is on the order of ten seconds of rise/set-time error --
// comfortably inside the ΔT-driven budget [MinYear, MaxYear] already
// allows (see astro.go's doc comment), so this truncation doesn't
// become the binding constraint.
func lunarPosition(jd float64) (lonDeg, latDeg, distKm float64) {
	t := (jd - j2000) / 36525
	lp, d, m, mp, f := lunarElements(jd)

	var sigmaL, sigmaR, sigmaB float64
	for _, term := range lunarLongDistTerms {
		arg := deg2rad(float64(term.d)*d + float64(term.m)*m + float64(term.mp)*mp + float64(term.f)*f)
		sine, cosine := sn.FloatSinCos(arg)
		sigmaL += term.sigmaL * sine
		sigmaR += term.sigmaR * cosine
	}
	for _, term := range lunarLatTerms {
		arg := deg2rad(float64(term.d)*d + float64(term.m)*m + float64(term.mp)*mp + float64(term.f)*f)
		sigmaB += term.sigmaB * sn.FloatSin(arg)
	}

	deltaPsi, _ := nutationAndObliquity(t)
	lonDeg = normDeg(lp + sigmaL/1e6 + deltaPsi)
	latDeg = sigmaB / 1e6
	distKm = 385000.56 + sigmaR/1e3
	return
}

// lunarApparentLongitude returns the Moon's apparent geocentric
// ecliptic longitude (degrees) at Julian Day jd; see lunarPosition.
func lunarApparentLongitude(jd float64) float64 {
	lon, _, _ := lunarPosition(jd)
	return lon
}

// earthEquatorialRadiusKm is Earth's equatorial radius, used to convert
// the Moon's distance into its geocentric horizontal parallax.
const earthEquatorialRadiusKm = 6378.14

// lunarEquatorial returns the Moon's geocentric right ascension,
// declination (degrees) and horizontal parallax (degrees, the apparent
// radius of Earth as seen from the Moon -- the standard proxy for how
// much a topocentric observer's view of the Moon shifts relative to
// Earth's center) at Julian Day jd.
func lunarEquatorial(jd float64) (raDeg, decDeg, parallaxDeg float64) {
	t := (jd - j2000) / 36525
	lonDeg, latDeg, distKm := lunarPosition(jd)
	_, epsilon := nutationAndObliquity(t)
	raDeg, decDeg = eclipticToEquatorial(lonDeg, latDeg, epsilon)
	parallaxDeg = rad2deg(sn.FloatAsin(earthEquatorialRadiusKm / distKm))
	return
}

// phaseBucket maps a 0-360 elongation angle (0=new, 180=full) to one of
// the 8 conventional named phases, each spanning 45 degrees centered on
// its defining angle (0/90/180/270) for the quarter phases, with the
// waxing/waning buckets filling the gaps between them.
func phaseBucket(elong float64) MoonPhase {
	switch {
	case elong < 1 || elong >= 359:
		return NewMoon
	case elong < 89:
		return WaxingCrescent
	case elong < 91:
		return FirstQuarter
	case elong < 179:
		return WaxingGibbous
	case elong < 181:
		return FullMoon
	case elong < 269:
		return WaningGibbous
	case elong < 271:
		return LastQuarter
	default:
		return WaningCrescent
	}
}

// Phase returns the Moon's phase at instant t. It returns ErrOutOfRange
// outside [MinYear, MaxYear].
func MoonPhaseAt(t timescale.Ticks) (MoonInfo, error) {
	if err := checkRange(t); err != nil {
		return MoonInfo{}, err
	}
	jd := julianDay(t)

	sunLong, _, _ := solarCoordinates(jd)
	moonLong := lunarApparentLongitude(jd)
	elong := normDeg(moonLong - sunLong)

	illum := (1 - sn.FloatCos(deg2rad(elong))) / 2
	age := elong / 360 * synodicMonthDays

	return MoonInfo{Phase: phaseBucket(elong), Illumination: illum, AgeDays: age}, nil
}

// MoonTimes is the Moon's rise/set times for one calendar day at one
// location. Unlike the Sun, the Moon rises about 50 minutes later each
// day (a lunar day is ~24h50m), so it routinely has no rise -- or no
// set -- within a given calendar day at any latitude (the missing event
// falls in a neighboring day instead): HasRise/HasSet are false in
// that case, with no claim about why (the same event being genuinely
// circumpolar, vs. just landing in a neighboring day, looks identical
// from a single day's data, and published almanacs don't distinguish
// them either).
type MoonTimes struct {
	HasRise bool
	Rise    timescale.Ticks
	HasSet  bool
	Set     timescale.Ticks
}

// moonRiseSetAltitude returns the Moon's altitude threshold (degrees)
// for rise/set given its horizontal parallax parallaxDeg: standard
// atmospheric refraction at the horizon (-34', as for the Sun) offset
// by 0.7275*parallax, the fraction of the parallax that applies at the
// horizon (Meeus ch. 15). Unlike the Sun's fixed -50', this shifts
// slightly day to day with the Moon's distance.
func moonRiseSetAltitude(parallaxDeg float64) float64 {
	return 0.7275*parallaxDeg - 34.0/60.0
}

// moonAltitude returns the Moon's topocentric altitude (degrees, via
// the standard parallax-in-altitude shortcut, not a full topocentric
// RA/Dec correction -- see moonRiseSetAltitude) above the horizon at
// (lat, lon) and instant t, along with the altitude threshold its
// rise/set is judged against.
func moonAltitude(t timescale.Ticks, lat, lon float64) (altitudeDeg, thresholdDeg float64) {
	jd := julianDay(t)
	ra, dec, parallax := lunarEquatorial(jd)
	hourAngle := deg2rad(gmst(julianDayUT(t)) + lon - ra)
	latRad, decRad := deg2rad(lat), deg2rad(dec)
	sinLat, cosLat := sn.FloatSinCos(latRad)
	sinDec, cosDec := sn.FloatSinCos(decRad)
	alt := sn.FloatAsin(sinLat*sinDec + cosLat*cosDec*sn.FloatCos(hourAngle))
	return rad2deg(alt), moonRiseSetAltitude(parallax)
}

// moonAltitudeMargin is moonAltitude's altitude minus its threshold:
// positive while the Moon is above the rise/set line, its sign change
// is what MoonTimesFor searches for.
func moonAltitudeMargin(t timescale.Ticks, lat, lon float64) float64 {
	alt, threshold := moonAltitude(t, lat, lon)
	return alt - threshold
}

// moonRiseSetSampleStep is the sampling interval MoonTimesFor scans
// the day at before bisecting a bracketed crossing. At 15 minutes, the
// Moon's altitude (dominated by Earth's rotation, ~15 deg/hr near the
// horizon) changes by ~3.75 degrees between samples -- far too coarse
// to alias against the Moon's much slower ~0.5 deg/hr own motion, so a
// rise or set within the day is never skipped.
const moonRiseSetSampleStep = 15 * time.Minute

// moonRiseSetBisectIterations halves the bracket this many times
// (2^-24 of 15 minutes is a few milliseconds), far finer than this
// package's other truncations need.
const moonRiseSetBisectIterations = 24

// moonRiseSetCrossing bisects [lo, hi] (known to bracket a single sign
// change of moonAltitudeMargin) down to a sub-second root.
func moonRiseSetCrossing(lo, hi timescale.Ticks, lat, lon float64) timescale.Ticks {
	// The sign at lo is an invariant of the loop, not a per-iteration
	// question: lo only ever moves to a midpoint that shares its sign.
	// Recomputing it each time doubled the lunar series evaluations.
	loBelow := moonAltitudeMargin(lo, lat, lon) < 0
	for i := 0; i < moonRiseSetBisectIterations; i++ {
		mid := lo + (hi-lo)/2
		if (moonAltitudeMargin(mid, lat, lon) < 0) == loBelow {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo + (hi-lo)/2
}

// MoonTimesFor computes the Moon's rise and set times within
// [windowStart, windowEnd] at (lat, lon) in degrees, lon positive east.
// It returns ErrOutOfRange outside [MinYear, MaxYear].
//
// windowStart/windowEnd are normally one calendar day in some viewer's
// *local* time zone (e.g. local midnight to local midnight the next
// day) -- but resolving that civil-calendar window against a
// time.Location is a presentation-layer question this package has no
// business knowing about -- a renderer does that conversion via
// timescale.FromUTC at its own boundary, exactly like SunTimesFor's date
// argument. Unlike the Sun, where longitude alone fixes solar noon,
// the Moon's ~0.5 deg/hr motion means a near-midnight rise/set is
// genuinely sensitive to which civil day it's attributed to (a
// political UTC offset routinely differs from the longitude's own
// solar-time offset by tens of minutes, e.g. Moscow: UTC+3 vs its
// longitude's +2h30m) -- that's exactly why this window must be
// supplied, not derived from lon here.
func MoonTimesFor(windowStart, windowEnd timescale.Ticks, lat, lon float64) (MoonTimes, error) {
	if err := checkRange(windowStart); err != nil {
		return MoonTimes{}, err
	}
	if err := checkRange(windowEnd); err != nil {
		return MoonTimes{}, err
	}
	step := timescale.FromDuration(moonRiseSetSampleStep)

	var result MoonTimes
	prevT := windowStart
	prevMargin := moonAltitudeMargin(prevT, lat, lon)
	for t := windowStart + step; t <= windowEnd; t += step {
		margin := moonAltitudeMargin(t, lat, lon)
		switch {
		case !result.HasRise && prevMargin < 0 && margin >= 0:
			result.HasRise = true
			result.Rise = moonRiseSetCrossing(prevT, t, lat, lon)
		case !result.HasSet && prevMargin >= 0 && margin < 0:
			result.HasSet = true
			result.Set = moonRiseSetCrossing(prevT, t, lat, lon)
		}
		prevT, prevMargin = t, margin
	}

	return result, nil
}
