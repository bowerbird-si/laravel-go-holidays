package holidays_test

import (
	"encoding/json"
	"errors"
	"sync"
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
	if h := br1985.Holiday("allSoulsDay"); h == nil || h.Date().Format("2006-01-02 15:04:05 -07:00") != "1985-11-02 01:00:00 -02:00" {
		t.Errorf("Brazil 1985 allSoulsDay = %v, want 1985-11-02 01:00:00 -02:00", h)
	}

	// Canada/Yukon 1900: America/Whitehorse 12-second LMT shift on 1900-08-20
	yt1900, err := holidays.Create("Canada/Yukon", 1900)
	if err != nil {
		t.Fatal(err)
	}
	if h := yt1900.Holiday("discoveryDay"); h == nil || h.Date().Format("2006-01-02 15:04:05 -07:00") != "1900-08-20 00:00:12 -09:00" {
		t.Errorf("Canada/Yukon 1900 discoveryDay = %v, want 1900-08-20 00:00:12 -09:00", h)
	}
}

func TestAuditWorkingDayDSTAndDateLineGaps(t *testing.T) {
	fortaleza, err := time.LoadLocation("America/Fortaleza")
	if err != nil {
		t.Fatal(err)
	}
	nextBR, err := holidays.NextWorkingDay("Brazil", time.Date(1985, time.November, 1, 0, 0, 0, 0, fortaleza), 1)
	if err != nil {
		t.Fatalf("NextWorkingDay Brazil 1985-11-01: %v", err)
	}
	if got := nextBR.Format("2006-01-02 15:04:05 -07:00"); got != "1985-11-04 01:00:00 -02:00" {
		t.Errorf("NextWorkingDay Brazil 1985-11-01 = %s, want 1985-11-04 01:00:00 -02:00", got)
	}

	prevBR, err := holidays.PrevWorkingDay("Brazil", time.Date(1985, time.November, 3, 0, 0, 0, 0, fortaleza), 1)
	if err != nil {
		t.Fatalf("PrevWorkingDay Brazil 1985-11-03: %v", err)
	}
	if got := prevBR.Format("2006-01-02 15:04:05 -07:00"); got != "1985-11-01 01:00:00 -03:00" {
		t.Errorf("PrevWorkingDay Brazil 1985-11-03 = %s, want 1985-11-01 01:00:00 -03:00", got)
	}

	apia, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Fatal(err)
	}
	nextApia, err := holidays.NextWorkingDay("Belgium", time.Date(2011, time.December, 29, 0, 0, 0, 0, apia), 1)
	if err != nil {
		t.Fatalf("NextWorkingDay Pacific/Apia 2011-12-29: %v", err)
	}
	if got := nextApia.Format("2006-01-02 15:04:05 -07:00"); got != "2012-01-02 00:00:00 +14:00" {
		t.Errorf("NextWorkingDay Pacific/Apia 2011-12-29 = %s, want 2012-01-02 00:00:00 +14:00", got)
	}

	// Stepping backward across Pacific/Apia skipped day (2011-12-30) must terminate
	// cleanly at 2011-12-29 rather than looping indefinitely.
	prevApia, err := holidays.PrevWorkingDay("Belgium", time.Date(2011, time.December, 31, 0, 0, 0, 0, apia), 1)
	if err != nil {
		t.Fatalf("PrevWorkingDay Pacific/Apia 2011-12-31: %v", err)
	}
	if got := prevApia.Format("2006-01-02 15:04:05 -07:00"); got != "2011-12-29 00:00:00 -10:00" {
		t.Errorf("PrevWorkingDay Pacific/Apia 2011-12-31 = %s, want 2011-12-29 00:00:00 -10:00", got)
	}

	// Stepping forward into Asia/Tehran fall-back overlap (2022-09-21 23:30) selects
	// the earlier offset (+04:30), matching PHP's DateTimeImmutable::add(P1D).
	tehran, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		t.Fatal(err)
	}
	nextTehran, err := holidays.NextWorkingDay("Iran", time.Date(2022, time.September, 20, 23, 30, 0, 0, tehran), 1)
	if err != nil {
		t.Fatalf("NextWorkingDay Asia/Tehran 2022-09-20 23:30: %v", err)
	}
	if got := nextTehran.Format("2006-01-02 15:04:05 -07:00"); got != "2022-09-21 23:30:00 +04:30" {
		t.Errorf("NextWorkingDay Asia/Tehran 2022-09-20 23:30 = %s, want 2022-09-21 23:30:00 +04:30", got)
	}
}

func TestAuditConcurrentReadsAndReadOnlyGlobalTranslations(t *testing.T) {
	// GlobalTranslations must not be type-assertable to mutable *Translations.
	if _, mutable := holidays.GlobalTranslations().(*holidays.Translations); mutable {
		t.Fatal("GlobalTranslations() must not expose mutable *Translations")
	}

	// Default locale must be en_US (Christmas vs Christmas Day in en)
	be, err := holidays.Create("Belgium", 2026)
	if err != nil {
		t.Fatal(err)
	}
	if be.Locale() != holidays.DefaultLocale {
		t.Fatalf("default locale = %q, want %q", be.Locale(), holidays.DefaultLocale)
	}
	if got := be.Holiday("christmasDay").DisplayName(); got != "Christmas" {
		t.Errorf("default en_US christmasDay = %q, want Christmas", got)
	}

	// Translations.AddTranslation must persist and return the added value
	tr := holidays.NewTranslations(nil)
	if err := tr.AddTranslation("customKey", "en_US", "Custom Name"); err != nil {
		t.Fatalf("AddTranslation: %v", err)
	}
	if v, ok := tr.Translation("customKey", "en_US"); !ok || v != "Custom Name" {
		t.Errorf("Translation = (%q, %v), want (Custom Name, true)", v, ok)
	}
	if all := tr.Translations("customKey"); all["en_US"] != "Custom Name" {
		t.Errorf("Translations = %v, want Custom Name", all)
	}

	// Concurrent reads on a fresh provider must be race-free
	p, err := holidays.Create("USA", 2026)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			_ = p.Holidays()
			_ = p.Count()
			_ = p.HolidayNames()
			_ = p.HolidayDates()
			_ = p.IsHoliday(time.Date(2026, 7, 4, 0, 0, 0, 0, time.UTC))
			for range p.All() {
			}
		})
	}
	wg.Wait()
}

func TestAuditHolidayJSONParity(t *testing.T) {
	cases := []struct {
		name string
		loc  *time.Location
		want string
	}{
		{
			name: "unnamed positive offset",
			loc:  time.FixedZone("", 2*3600),
			want: `{"shortName":"x","translations":[],"date":"2026-01-01 00:00:00.000000","timezone_type":1,"timezone":"+02:00"}`,
		},
		{
			name: "named FixedZone negative offset",
			loc:  time.FixedZone("FixedZone", -12600),
			want: `{"shortName":"x","translations":[],"date":"2026-01-01 00:00:00.000000","timezone_type":1,"timezone":"-03:30"}`,
		},
	}
	for _, tc := range cases {
		h, err := holidays.NewHoliday("x", nil, time.Date(2026, time.January, 1, 12, 0, 0, 0, tc.loc))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		raw, err := json.Marshal(h)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if string(raw) != tc.want {
			t.Errorf("%s MarshalJSON:\n got: %s\nwant: %s", tc.name, string(raw), tc.want)
		}
	}
}
