package domain

import (
	"testing"
	"time"
)

// National non-working days of 2026 and 2027 as migration 0044 seeds them (the ones the tests below cross)
var testNonWorking = map[string]bool{
	"2026-04-02": true, "2026-04-03": true, "2026-07-23": true, "2026-07-28": true, "2026-07-29": true, "2026-08-06": true,
	"2026-12-08": true, "2026-12-09": true, "2026-12-25": true, "2027-01-01": true,
}

func lima(y int, m time.Month, d, h, min int) time.Time {
	return time.Date(y, m, d, h, min, 0, 0, Lima)
}

func TestAddBusinessDays(t *testing.T) {
	cases := []struct {
		name string
		from time.Time
		want string
	}{
		// Monday 2026-03-02: three full weeks without holidays -> Monday 2026-03-23
		{"plain weeks", lima(2026, 3, 2, 10, 0), "2026-03-23"},
		// Friday: day 0 is Friday, counting starts on Monday
		{"filed on friday", lima(2026, 3, 6, 18, 0), "2026-03-27"},
		// Saturday and Sunday filings count from Monday too (D-11)
		{"filed on saturday", lima(2026, 3, 7, 9, 0), "2026-03-27"},
		{"filed on sunday", lima(2026, 3, 8, 23, 59), "2026-03-27"},
		// Semana Santa 2026 (Thu 2 and Fri 3 April) inside the term: two extra days
		{"holy week", lima(2026, 3, 30, 9, 0), "2026-04-22"},
		// Fiestas Patrias 2026: 23, 28, 29 July and 6 August
		{"fiestas patrias", lima(2026, 7, 20, 9, 0), "2026-08-14"},
		// December 2026 into January 2027: 8, 9, 25 December and 1 January
		{"december holidays", lima(2026, 12, 7, 23, 0), "2026-12-31"},
		{"year end", lima(2026, 12, 14, 9, 0), "2027-01-06"},
		// 23:30 in Lima is already the next day in UTC: the civil day is Lima's
		{"late night lima", lima(2026, 3, 6, 23, 30), "2026-03-27"},
	}
	for _, c := range cases {
		got := AddBusinessDays(c.from, ComplaintTermDays, testNonWorking).Format(time.DateOnly)
		if got != c.want {
			t.Errorf("%s: AddBusinessDays(%s) = %s, want %s", c.name, c.from, got, c.want)
		}
	}
}

func TestAddBusinessDaysSkipsHolidays(t *testing.T) {
	// From Monday 2026-12-07: Tue 8 and Wed 9 are holidays, so business day 1 is Thursday 10
	if got := AddBusinessDays(lima(2026, 12, 7, 10, 0), 1, testNonWorking).Format(time.DateOnly); got != "2026-12-10" {
		t.Fatalf("got %s", got)
	}
	// Without the holiday table only weekends are skipped
	if got := AddBusinessDays(lima(2026, 12, 7, 10, 0), 1, nil).Format(time.DateOnly); got != "2026-12-08" {
		t.Fatalf("got %s", got)
	}
}

func TestBusinessDaysLeft(t *testing.T) {
	due := time.Date(2026, 3, 27, 0, 0, 0, 0, time.UTC) // Friday
	cases := []struct {
		today time.Time
		want  int
	}{
		{lima(2026, 3, 27, 10, 0), 0},  // due today
		{lima(2026, 3, 26, 10, 0), 1},  // Thursday: Friday left
		{lima(2026, 3, 20, 10, 0), 5},  // a week before
		{lima(2026, 3, 30, 10, 0), -1}, // Monday after: one business day late
		{lima(2026, 3, 28, 10, 0), 0},  // Saturday after: no business day elapsed yet
	}
	for _, c := range cases {
		if got := BusinessDaysLeft(c.today, due, testNonWorking); got != c.want {
			t.Errorf("BusinessDaysLeft(%s) = %d, want %d", c.today.Format(time.DateOnly), got, c.want)
		}
	}
}

func TestComplaintCode(t *testing.T) {
	if got := ComplaintCode(2026, 1); got != "LR-2026-00001" {
		t.Fatalf("got %s", got)
	}
	if got := ComplaintCode(2027, 123456); got != "LR-2027-123456" {
		t.Fatalf("got %s", got)
	}
}
