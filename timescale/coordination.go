// SPDX-License-Identifier: LGPL-3.0-or-later

package timescale

import (
	"errors"
	"fmt"
	"go.one-one.info/calendar"
)

// ErrCoordinationCoverage identifies a conversion whose UTC/TAI relationship
// lies beyond the interval confirmed by the embedded coordination data.
var ErrCoordinationCoverage = errors.New("timescale: UTC/TAI coordination data does not cover the instant")

// ErrUTCRepresentation means time.Time cannot hold this UTC reading. Use
// our UTC or civil.Time fields for an inserted whole/fractional second.
// Only explicit time.Time adapters can return this error.
var ErrUTCRepresentation = errors.New("timescale: UTC reading cannot be represented by time.Time")

// Coordination describes the provenance and operational lifetime of the
// embedded UTC/TAI data. ConfirmedUntil is an exclusive conversion boundary:
// before it the applicable offset is known, at it a newly announced leap
// second could change the relationship. Expires is earlier on purpose; it is
// when a running system should refresh the data rather than waiting until the
// last possible moment.
type Coordination struct {
	Version        string
	Source         string
	Published      UTC
	Expires        UTC
	ConfirmedUntil UTC
}

// Bulletin C 72 confirms that no step occurs at the end of December 2026.
// UTC/TAI is therefore known up to the next possible step at the end of June
// 2027, while IERS gives the distributed data file an earlier refresh expiry.
var builtinCoordination = Coordination{
	Version:        "IERS Bulletin C 72",
	Source:         "https://hpiers.obspm.fr/iers/bul/bulc/bulletinc.72",
	Published:      coordinationDate(2026, 7, 6),
	Expires:        coordinationDate(2027, 6, 28),
	ConfirmedUntil: coordinationDate(2027, 7, 1),
}

// BuiltinCoordination returns the metadata for the tables compiled into this
// package. The arithmetic tables remain the ones in timescale.go; this value labels
// their source and coverage rather than supplying a second conversion path.
func BuiltinCoordination() Coordination { return builtinCoordination }

func coordinationDate(y int64, m, d uint8) UTC {
	return UTC{Date: calendar.MustNew(calendar.Gregorian, calendar.AnnoDomini, y, m, d)}
}

// CoversUTC reports whether the embedded data confirms the UTC/TAI
// relationship at utc. The pre-1960 identity mapping and the 1960-1971 rate
// segments are part of the model, so coverage has only an upper boundary.
func (c Coordination) CoversUTC(utc UTC) bool {
	if _, err := FromUTC(utc); err != nil {
		return false
	}
	return c.ConfirmedUntil.IsZero() || utc.Before(c.ConfirmedUntil)
}

// Fresh reports whether the data should still be used without first checking
// for a newer bulletin. Freshness and conversion coverage are deliberately
// separate: Bulletin C 72 expires three days before the next instant at which
// a leap second could change UTC/TAI.
func (c Coordination) Fresh(at UTC) bool {
	if _, err := FromUTC(at); err != nil {
		return false
	}
	return c.Expires.IsZero() || at.Before(c.Expires)
}

// CoverageError carries the exact rejected instant and the metadata that made
// the decision, while unwrapping to ErrCoordinationCoverage for policy code.
type CoverageError struct {
	UTC          UTC
	Coordination Coordination
}

func (e *CoverageError) Error() string {
	return fmt.Sprintf("timescale: UTC instant %s is beyond %s coverage ending %s",
		e.UTC.String(), e.Coordination.Version,
		e.Coordination.ConfirmedUntil.String())
}

func (e *CoverageError) Unwrap() error { return ErrCoordinationCoverage }

func checkCoverage(utc UTC) error {
	coordination := BuiltinCoordination()
	if coordination.CoversUTC(utc) {
		return nil
	}
	return &CoverageError{UTC: utc, Coordination: coordination}
}

// FromUTCChecked converts utc with the existing arithmetic and refuses to
// label last-known-offset extrapolation as a confirmed TAI coordinate. Use
// FromUTC only when the caller has its own explicit provisional-data policy.
func FromUTCChecked(utc UTC) (Ticks, error) {
	ticks, err := FromUTC(utc)
	if err != nil {
		return 0, err
	}
	if err := checkCoverage(utc); err != nil {
		return 0, err
	}
	return ticks, nil
}

// ToUTCChecked retains the complete UTC reading and rejects only unconfirmed
// future coverage. Insertions are representable in UTC, so this conversion
// does not return ErrUTCRepresentation (the time.Time adapters can).
func ToUTCChecked(ticks Ticks) (UTC, error) {
	utc := ToUTC(ticks)
	if err := checkCoverage(utc); err != nil {
		return UTC{}, err
	}
	return utc, nil
}
