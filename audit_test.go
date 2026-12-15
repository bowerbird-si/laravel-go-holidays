package holidays_test

import (
	"errors"
	"testing"
	"time"

	holidays "github.com/bowerbird-si/laravel-go-holidays"
)

func TestAuditAllProvidersAtYearBounds(t *testing.T) {
	providers := holidays.Providers()
	if len(providers) != 159 {
		t.Fatalf("expected 159 ISO providers, got %d", len(providers))
	}
	names := make([]string, 0, len(providers)+1)
	for _, name := range providers {
		names = append(names, name)
	}
	names = append(names, "Czechia")

	for _, name := range names {
		for _, year := range []int{holidays.YearLowerBound, holidays.YearUpperBound} {
			p, err := holidays.Create(name, year)
			if err != nil {
				t.Errorf("Create(%q, %d) failed: %v", name, year, err)
				continue
			}
			if p.Year() != year {
				t.Errorf("Create(%q, %d) Year()=%d", name, year, p.Year())
			}
		}
		if _, err := holidays.Create(name, holidays.YearLowerBound-1); !errors.Is(err, holidays.ErrInvalidYear) {
			t.Errorf("Create(%q, 999) = %v, want ErrInvalidYear", name, err)
		}
		if _, err := holidays.Create(name, holidays.YearUpperBound+1); !errors.Is(err, holidays.ErrInvalidYear) {
			t.Errorf("Create(%q, 10000) = %v, want ErrInvalidYear", name, err)
		}
	}
}

func TestAuditWorkingDayYearBoundOverflow(t *testing.T) {
	// Stepping past 9999-12-31 must return ErrInvalidYear
	if _, err := holidays.NextWorkingDay("Belgium", time.Date(9999, time.December, 31, 0, 0, 0, 0, time.UTC), 1); !errors.Is(err, holidays.ErrInvalidYear) {
		t.Errorf("NextWorkingDay past 9999-12-31: got %v, want ErrInvalidYear", err)
	}
	// Stepping before 1000-01-01 must return ErrInvalidYear
	if _, err := holidays.PrevWorkingDay("Belgium", time.Date(1000, time.January, 1, 0, 0, 0, 0, time.UTC), 1); !errors.Is(err, holidays.ErrInvalidYear) {
		t.Errorf("PrevWorkingDay before 1000-01-01: got %v, want ErrInvalidYear", err)
	}
	// Zero or negative workingDays returns start date unchanged (matching PHP while ($workingDays > 0))
	start := time.Date(2026, time.July, 21, 0, 0, 0, 0, time.UTC)
	if got, err := holidays.NextWorkingDay("Belgium", start, 0); err != nil || !got.Equal(start) {
		t.Errorf("NextWorkingDay(0) = (%v, %v), want %v", got, err, start)
	}
	if got, err := holidays.PrevWorkingDay("Belgium", start, 0); err != nil || !got.Equal(start) {
		t.Errorf("PrevWorkingDay(0) = (%v, %v), want %v", got, err, start)
	}
}

func TestAuditLeapYears(t *testing.T) {
	// 2024 is a leap year: Feb 28 (Wed) -> Feb 29 (Thu) -> Mar 1 (Fri)
	next, err := holidays.NextWorkingDay("Belgium", time.Date(2024, time.February, 28, 0, 0, 0, 0, time.UTC), 1)
	if err != nil || next.Format("2006-01-02") != "2024-02-29" {
		t.Errorf("leap year 2024 NextWorkingDay(Feb 28) = (%v, %v), want 2024-02-29", next, err)
	}
	prev, err := holidays.PrevWorkingDay("Belgium", time.Date(2024, time.March, 1, 0, 0, 0, 0, time.UTC), 1)
	if err != nil || prev.Format("2006-01-02") != "2024-02-29" {
		t.Errorf("leap year 2024 PrevWorkingDay(Mar 1) = (%v, %v), want 2024-02-29", prev, err)
	}

	// 1900 and 2100 are NOT leap years (divisible by 100, not 400): Feb 28 -> Mar 1
	next1900, err := holidays.NextWorkingDay("Belgium", time.Date(1900, time.February, 28, 0, 0, 0, 0, time.UTC), 1)
	if err != nil || next1900.Format("2006-01-02") != "1900-03-01" {
		t.Errorf("non-leap century 1900 NextWorkingDay(Feb 28) = (%v, %v), want 1900-03-01", next1900, err)
	}
	// 2000 IS a leap year (divisible by 400): Feb 28 (Mon) -> Feb 29 (Tue)
	next2000, err := holidays.NextWorkingDay("Belgium", time.Date(2000, time.February, 28, 0, 0, 0, 0, time.UTC), 1)
	if err != nil || next2000.Format("2006-01-02") != "2000-02-29" {
		t.Errorf("leap century 2000 NextWorkingDay(Feb 28) = (%v, %v), want 2000-02-29", next2000, err)
	}
}

func TestAuditSubstituteDayRules(t *testing.T) {
	// USA 2026: July 4 (Sat) -> substitute on Friday July 3; Count deduplicates it
	us2026, err := holidays.Create("USA", 2026)
	if err != nil {
		t.Fatal(err)
	}
	sub := us2026.Holiday("substituteHoliday:independenceDay")
	if sub == nil || sub.String() != "2026-07-03" || !sub.IsSubstitute() || sub.SubstitutedHoliday().Key() != "independenceDay" {
		t.Fatalf("USA 2026 July 4 substitute = %v", sub)
	}
	if us2026.Count() >= len(us2026.Holidays()) {
		t.Errorf("USA 2026 Count()=%d should be less than len(Holidays())=%d due to substitute deduplication", us2026.Count(), len(us2026.Holidays()))
	}

	// UK 2021: Christmas (Sat) & Boxing Day (Sun) both shift to Mon Dec 27 and Tue Dec 28
	uk2021, err := holidays.Create("UnitedKingdom", 2021)
	if err != nil {
		t.Fatal(err)
	}
	if h := uk2021.Holiday("substituteHoliday:christmasDay"); h == nil || h.String() != "2021-12-27" {
		t.Errorf("UK 2021 Christmas substitute = %v, want 2021-12-27", h)
	}
	if h := uk2021.Holiday("substituteHoliday:secondChristmasDay"); h == nil || h.String() != "2021-12-28" {
		t.Errorf("UK 2021 Boxing Day substitute = %v, want 2021-12-28", h)
	}

	// Japan 2026: Golden Week + Autumnal Equinox bridge / substitute days
	jp2026, err := holidays.Create("Japan", 2026)
	if err != nil {
		t.Fatal(err)
	}
	if h := jp2026.Holiday("substituteHoliday:constitutionMemorialDay"); h == nil || h.String() != "2026-05-06" {
		t.Errorf("Japan 2026 Constitution Memorial Day substitute = %v, want 2026-05-06", h)
	}

	// SouthKorea 2026: Constitution Day and Labour Day eligible for substitutes after 2025
	kr2026, err := holidays.Create("SouthKorea", 2026, holidays.WithLocale("ko_KR"))
	if err != nil {
		t.Fatal(err)
	}
	if h := kr2026.Holiday("substituteHoliday:independenceMovementDay"); h == nil || h.String() != "2026-03-02" {
		t.Errorf("SouthKorea 2026 Independence Movement Day substitute = %v, want 2026-03-02", h)
	}

	// Brazil 1985: America/Fortaleza midnight DST spring-forward gap on 1985-11-02
	br1985, err := holidays.Create("Brazil", 1985)
	if err != nil {
		t.Fatal(err)
	}
	if h := br1985.Holiday("allSoulsDay"); h == nil || h.String() != "1985-11-02" {
		t.Errorf("Brazil 1985 allSoulsDay = %v, want 1985-11-02", h)
	}
}
