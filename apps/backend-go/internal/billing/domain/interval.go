// Package domain holds the plan entity and the billing-period arithmetic that
// the subscription lifecycle depends on.
package domain

import "time"

// Interval is the unit of a recurring charge.
type Interval string

const (
	// IntervalOneTime is a plan that is bought once and never renews: a
	// package rather than a subscription. It has no period arithmetic.
	IntervalOneTime Interval = "ONE_TIME"

	IntervalDay   Interval = "DAY"
	IntervalWeek  Interval = "WEEK"
	IntervalMonth Interval = "MONTH"
	IntervalYear  Interval = "YEAR"
)

// Valid reports whether i is a known interval.
func (i Interval) Valid() bool {
	switch i {
	case IntervalOneTime, IntervalDay, IntervalWeek, IntervalMonth, IntervalYear:
		return true
	default:
		return false
	}
}

// IsRecurring reports whether the interval repeats. A one-time plan is bought
// once; nothing about it is ever due again.
func (i Interval) IsRecurring() bool { return i != IntervalOneTime }

// Advance returns from moved forward by count intervals.
//
// Calendar months are clamped to the end of the target month rather than
// overflowing: a subscription billed on the 31st renews on the 28th in
// February and stays on the 31st afterwards. Go's AddDate would roll Jan 31
// forward to Mar 3, silently giving the customer a free day and drifting the
// billing anniversary.
func (i Interval) Advance(from time.Time, count int) time.Time {
	if count <= 0 {
		count = 1
	}
	from = from.UTC()

	switch i {
	case IntervalOneTime:
		// A one-time plan has no next period. Callers must check IsRecurring
		// before asking; returning the input makes the mistake visible rather
		// than silently inventing a renewal date.
		return from
	case IntervalDay:
		return from.AddDate(0, 0, count)
	case IntervalWeek:
		return from.AddDate(0, 0, 7*count)
	case IntervalMonth:
		return addMonths(from, count)
	case IntervalYear:
		return addMonths(from, 12*count)
	default:
		return addMonths(from, count)
	}
}

// addMonths adds n calendar months, clamping the day to the last day of the
// resulting month.
func addMonths(t time.Time, n int) time.Time {
	year, month, day := t.Date()
	hour, minute, second := t.Clock()

	targetMonth := time.Month(int(month) + n)
	target := time.Date(year, targetMonth, 1, hour, minute, second, t.Nanosecond(), time.UTC)

	if last := daysIn(target.Year(), target.Month()); day > last {
		day = last
	}
	return time.Date(target.Year(), target.Month(), day, hour, minute, second, t.Nanosecond(), time.UTC)
}

// daysIn returns the number of days in the given month.
func daysIn(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}
