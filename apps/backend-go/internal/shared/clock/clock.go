// Package clock makes time injectable so billing-period arithmetic and
// retry schedules can be tested deterministically.
package clock

import "time"

// Clock reports the current time. Production code takes a Clock instead of
// calling time.Now directly.
type Clock interface {
	Now() time.Time
}

// System is the real clock. It always reports UTC: every timestamp persisted
// or published by this service is UTC.
type System struct{}

func (System) Now() time.Time { return time.Now().UTC() }

// Fixed is a Clock frozen at a point in time, for tests.
type Fixed struct{ T time.Time }

func (f Fixed) Now() time.Time { return f.T.UTC() }

// Advance moves a Fixed clock forward and returns the new time.
func (f *Fixed) Advance(d time.Duration) time.Time {
	f.T = f.T.Add(d)
	return f.T.UTC()
}
