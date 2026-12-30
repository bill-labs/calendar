// SPDX-License-Identifier: LGPL-3.0-or-later

package astro

import (
	"time"

	"go.one-one.info/calendar"
	"go.one-one.info/calendar/timescale"
	sn "go.one-one.info/sn-go"
)

// solarCoordinates returns the Sun's apparent geocentric ecliptic
// longitude (degrees), apparent declination (degrees), and the
// equation of time (minutes, apparent minus mean solar time) at Julian
// Day jd, via Meeus's reduced solar coordinate formulas (Astronomical
// Algorithms, 2nd ed., ch. 25 and 28).
func solarCoordinates(jd float64) (apparentLong, declination, eqTimeMinutes float64) {
	t := (jd - j2000) / 36525

	l0 := normDeg(280.46646 + 36000.76983*t + 0.0003032*t*t)
	m := normDeg(357.52911 + 35999.05029*t - 0.0001537*t*t)
	e := 0.016708634 - 0.000042037*t - 0.0000001267*t*t
	mRad := deg2rad(m)
	sinM, sin2M := sn.FloatSin(mRad), sn.FloatSin(2*mRad)

	c := (1.914602-0.004817*t-0.000014*t*t)*sinM +
		(0.019993-0.000101*t)*sin2M +
		0.000289*sn.FloatSin(3*mRad)
	trueLong := l0 + c

	deltaPsi, epsilon := nutationAndObliquity(t)
	apparentLong = normDeg(trueLong + deltaPsi)

	epsilonRad := deg2rad(epsilon)
	lambdaRad := deg2rad(apparentLong)

	declination = rad2deg(sn.FloatAsin(sn.FloatSin(epsilonRad) * sn.FloatSin(lambdaRad)))

	// Equation of time, Meeus eq. 28.3.
	tanHalfEpsilon := sn.FloatTan(epsilonRad / 2)
	y := tanHalfEpsilon * tanHalfEpsilon
	l0Rad := deg2rad(l0)
	sin2L0, cos2L0 := sn.FloatSinCos(2 * l0Rad)
	eTimeRad := y*sin2L0 - 2*e*sinM +
		4*e*y*sinM*cos2L0 -
		0.5*y*y*sn.FloatSin(4*l0Rad) - 1.25*e*e*sin2M
	eqTimeMinutes = rad2deg(eTimeRad) * 4

	return apparentLong, declination, eqTimeMinutes
}

// SunStatus describes whether the Sun rises and sets normally on a
// given day, or stays above/below the horizon all day (polar
// day/night) at the queried latitude.
type SunStatus int

const (
	SunNormal SunStatus = iota
	SunAlwaysUp
	SunAlwaysDown
)

// SunTimes is the Sun's rise/transit/set times and the resulting day
// length for one calendar day at one location.
type SunTimes struct {
	Status SunStatus
	// Sunrise/Sunset are zero unless Status == SunNormal.
	Sunrise   timescale.Ticks
	SolarNoon timescale.Ticks
	Sunset    timescale.Ticks
	// DayLength is zero for SunAlwaysDown, 24h for SunAlwaysUp.
	DayLength time.Duration
}

// sunRiseSetAltitude is the Sun's apparent altitude (degrees) at the
// moment of sunrise/sunset: standard atmospheric refraction at the
// horizon (-34') plus the Sun's average semi-diameter (-16').
const sunRiseSetAltitude = -50.0 / 60.0

// SunTimesFor computes sunrise, solar noon, sunset, and day length for
// the calendar day date (any System/Era; only its RawDays() civil-day
// identity matters -- if date should be a viewer's *local* day rather
// than a UTC one, the caller resolves that against a time.Location
// before constructing date) at (lat,
// lon) in degrees, lon positive east. It returns ErrOutOfRange outside
// [MinYear, MaxYear].
func SunTimesFor(date calendar.Date, lat, lon float64) (SunTimes, error) {
	midnight := timescale.Midnight(date)
	if err := checkRange(midnight); err != nil {
		return SunTimes{}, err
	}

	noon := midnight + timescale.FromDuration(12*time.Hour)
	jd := julianDay(noon)
	_, dec, eqTime := solarCoordinates(jd)

	solarNoon := midnight + timescale.FromDuration(time.Duration((12-lon/15-eqTime/60)*float64(time.Hour)))

	latRad, decRad := deg2rad(lat), deg2rad(dec)
	sinLat, cosLat := sn.FloatSinCos(latRad)
	sinDec, cosDec := sn.FloatSinCos(decRad)
	cosH0 := (sn.FloatSin(deg2rad(sunRiseSetAltitude)) - sinLat*sinDec) / (cosLat * cosDec)

	switch {
	case cosH0 > 1:
		// The Sun never reaches sunRiseSetAltitude: polar night.
		return SunTimes{Status: SunAlwaysDown, SolarNoon: solarNoon}, nil
	case cosH0 < -1:
		// The Sun never drops below sunRiseSetAltitude: polar day.
		return SunTimes{Status: SunAlwaysUp, SolarNoon: solarNoon, DayLength: 24 * time.Hour}, nil
	}

	h0 := rad2deg(sn.FloatAcos(cosH0))
	half := timescale.FromDuration(time.Duration(h0 / 15 * float64(time.Hour)))
	sunrise := solarNoon - half
	sunset := solarNoon + half

	return SunTimes{
		Status:    SunNormal,
		Sunrise:   sunrise,
		SolarNoon: solarNoon,
		Sunset:    sunset,
		DayLength: (sunset - sunrise).Duration(),
	}, nil
}
