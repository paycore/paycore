package domain_test

import (
	"testing"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/billing/domain"
)

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 10, 30, 0, 0, time.UTC)
}

func TestAdvanceMonthClampsToEndOfMonth(t *testing.T) {
	tests := []struct {
		name     string
		interval domain.Interval
		from     time.Time
		count    int
		want     time.Time
	}{
		{
			// The case Go's AddDate gets wrong: it would return March 3.
			name:     "31 January to February in a common year",
			interval: domain.IntervalMonth,
			from:     date(2027, time.January, 31),
			count:    1,
			want:     date(2027, time.February, 28),
		},
		{
			name:     "31 January to February in a leap year",
			interval: domain.IntervalMonth,
			from:     date(2028, time.January, 31),
			count:    1,
			want:     date(2028, time.February, 29),
		},
		{
			name:     "31 March to April",
			interval: domain.IntervalMonth,
			from:     date(2026, time.March, 31),
			count:    1,
			want:     date(2026, time.April, 30),
		},
		{
			name:     "quarterly across a year boundary",
			interval: domain.IntervalMonth,
			from:     date(2026, time.November, 30),
			count:    3,
			want:     date(2027, time.February, 28),
		},
		{
			name:     "29 February to the following year",
			interval: domain.IntervalYear,
			from:     date(2028, time.February, 29),
			count:    1,
			want:     date(2029, time.February, 28),
		},
		{
			name:     "weekly",
			interval: domain.IntervalWeek,
			from:     date(2026, time.August, 28),
			count:    2,
			want:     date(2026, time.September, 11),
		},
		{
			name:     "daily",
			interval: domain.IntervalDay,
			from:     date(2026, time.December, 31),
			count:    1,
			want:     date(2027, time.January, 1),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.interval.Advance(tc.from, tc.count)
			if !got.Equal(tc.want) {
				t.Fatalf("Advance(%s, %d) = %s, want %s",
					tc.from.Format(time.RFC3339), tc.count,
					got.Format(time.RFC3339), tc.want.Format(time.RFC3339))
			}
		})
	}
}

func TestAdvancePreservesTimeOfDay(t *testing.T) {
	from := time.Date(2026, time.August, 28, 23, 59, 59, 0, time.UTC)
	got := domain.IntervalMonth.Advance(from, 1)

	if got.Hour() != 23 || got.Minute() != 59 || got.Second() != 59 {
		t.Fatalf("Advance dropped the time of day: %s", got.Format(time.RFC3339))
	}
}

func TestAdvanceTreatsZeroCountAsOne(t *testing.T) {
	from := date(2026, time.August, 28)
	if got, want := domain.IntervalMonth.Advance(from, 0), date(2026, time.September, 28); !got.Equal(want) {
		t.Fatalf("Advance(count=0) = %s, want %s", got, want)
	}
}

func TestOneTimeIsNotRecurring(t *testing.T) {
	if domain.IntervalOneTime.IsRecurring() {
		t.Fatal("a ONE_TIME plan must not be recurring")
	}
	for _, interval := range []domain.Interval{
		domain.IntervalDay, domain.IntervalWeek, domain.IntervalMonth, domain.IntervalYear,
	} {
		if !interval.IsRecurring() {
			t.Fatalf("%s must be recurring", interval)
		}
	}
}

func TestOneTimeAdvanceDoesNotInventAPeriod(t *testing.T) {
	from := date(2026, time.August, 28)
	if got := domain.IntervalOneTime.Advance(from, 1); !got.Equal(from) {
		t.Fatalf("Advance on a one-time interval = %s, want the input back", got)
	}
}
