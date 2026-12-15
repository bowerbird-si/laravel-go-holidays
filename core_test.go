package holidays_test

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	holidays "github.com/bowerbird-si/laravel-go-holidays"
)

func TestFactoryValidationAndYearBounds(t *testing.T) {
	if _, err := holidays.Create("Mars", 2026); !errors.Is(err, holidays.ErrProviderNotFound) {
		t.Fatalf("unknown provider: got %v, want ErrProviderNotFound", err)
	}
	for _, forbidden := range []string{"AbstractProvider", "CommonHolidays", "ChristianHolidays", "DateTimeZoneFactory", ""} {
		if _, err := holidays.Create(forbidden, 2026); !errors.Is(err, holidays.ErrProviderNotFound) {
			t.Errorf("Create(%q): got %v, want ErrProviderNotFound", forbidden, err)
		}
	}
	if _, err := holidays.CreateByISO3166_2("XX", 2026); !errors.Is(err, holidays.ErrProviderNotFound) {
		t.Fatalf("unknown ISO code: got %v, want ErrProviderNotFound", err)
	}

	for _, badYear := range []int{-1, 0, 999, 10000, 10100} {
		if _, err := holidays.Create("Belgium", badYear); !errors.Is(err, holidays.ErrInvalidYear) {
			t.Errorf("Create(Belgium, %d): got %v, want ErrInvalidYear", badYear, err)
		}
	}
	for _, okYear := range []int{holidays.YearLowerBound, 1582, 1583, 1752, 1753, 1900, 2000, 2024, 2026, holidays.YearUpperBound} {
		p, err := holidays.Create("Belgium", okYear)
		if err != nil {
			t.Errorf("Create(Belgium, %d): unexpected error: %v", okYear, err)
			continue
		}
		if p.Year() != okYear {
			t.Errorf("Year() = %d, want %d", p.Year(), okYear)
		}
	}

	if _, err := holidays.Create("Belgium", 2026, holidays.WithLocale("wx_YZ")); !errors.Is(err, holidays.ErrUnknownLocale) {
		t.Fatalf("invalid locale: got %v, want ErrUnknownLocale", err)
	}

	cur, err := holidays.CreateForCurrentYear("Belgium")
	if err != nil {
		t.Fatalf("CreateForCurrentYear: %v", err)
	}
	if cur.Year() != time.Now().Year() {
		t.Errorf("CreateForCurrentYear year = %d, want %d", cur.Year(), time.Now().Year())
	}

	curISO, err := holidays.CreateByISO3166_2ForCurrentYear("BE")
	if err != nil {
		t.Fatalf("CreateByISO3166_2ForCurrentYear: %v", err)
	}
	if curISO.ID() != "BE" {
		t.Errorf("ID() = %q, want BE", curISO.ID())
	}
}

func TestBelgiumExact(t *testing.T) {
	p, err := holidays.CreateByISO3166_2("BE", 2026, holidays.WithLocale("nl_BE"))
	if err != nil {
		t.Fatalf("CreateByISO3166_2(BE, 2026): %v", err)
	}
	if p.ID() != "BE" || p.Name() != "Belgium" || p.Timezone() != "Europe/Brussels" || p.Locale() != "nl_BE" {
		t.Fatalf("unexpected provider metadata: id=%q name=%q tz=%q locale=%q", p.ID(), p.Name(), p.Timezone(), p.Locale())
	}
	if p.Count() != 12 {
		t.Fatalf("Belgium 2026 count = %d, want 12", p.Count())
	}
	if len(p.Sources()) != 1 || p.Sources()[0] != "https://en.wikipedia.org/wiki/Public_holidays_in_Belgium" {
		t.Errorf("unexpected Belgium sources: %v", p.Sources())
	}

	want := []struct {
		key  string
		date string
		typ  holidays.Type
		nl   string
		fr   string
		de   string
		en   string
	}{
		{"newYearsDay", "2026-01-01", holidays.TypeOfficial, "Nieuwjaar", "Nouvel An", "Neujahr", "New Year’s Day"},
		{"easter", "2026-04-05", holidays.TypeObservance, "eerste paasdag", "Pâques", "Ostersonntag", "Easter Sunday"},
		{"easterMonday", "2026-04-06", holidays.TypeOfficial, "paasmaandag", "Lundi de Pâques", "Ostermontag", "Easter Monday"},
		{"internationalWorkersDay", "2026-05-01", holidays.TypeOfficial, "Dag van de arbeid", "Fête du Travail", "Tag der Arbeit", "International Workers’ Day"},
		{"ascensionDay", "2026-05-14", holidays.TypeOfficial, "Hemelvaart", "Ascension", "Christi Himmelfahrt", "Ascension Day"},
		{"pentecost", "2026-05-24", holidays.TypeObservance, "eerste pinksterdag", "Pentecôte", "Pfingstsonntag", "Whitsunday"},
		{"pentecostMonday", "2026-05-25", holidays.TypeOfficial, "pinkstermaandag", "Lundi de Pentecôte", "Pfingstmontag", "Whitmonday"},
		{"nationalDay", "2026-07-21", holidays.TypeOfficial, "Nationale feestdag", "Fête nationale", "Nationalfeiertag", "Belgian National Day"},
		{"assumptionOfMary", "2026-08-15", holidays.TypeOfficial, "Onze Lieve Vrouw hemelvaart", "Assomption", "Mariä Himmelfahrt", "Assumption of Mary"},
		{"allSaintsDay", "2026-11-01", holidays.TypeOfficial, "Allerheiligen", "La Toussaint", "Allerheiligen", "All Saints’ Day"},
		{"armisticeDay", "2026-11-11", holidays.TypeOfficial, "Wapenstilstand", "Armistice", "", "Armistice Day"},
		{"christmasDay", "2026-12-25", holidays.TypeOfficial, "Kerstmis", "Noël", "1. Weihnachtsfeiertag", "Christmas"},
	}

	got := p.Holidays()
	if len(got) != len(want) {
		t.Fatalf("len(Holidays()) = %d, want %d", len(got), len(want))
	}
	for i, w := range want {
		h := got[i]
		if h.Key() != w.key || h.String() != w.date || h.Type() != w.typ {
			t.Errorf("[%d] got (%s, %s, %s), want (%s, %s, %s)", i, h.Key(), h.String(), h.Type(), w.key, w.date, w.typ)
		}
		if h.DisplayName() != w.nl {
			t.Errorf("%s DisplayName(nl_BE) = %q, want %q", w.key, h.DisplayName(), w.nl)
		}
		for loc, expected := range map[string]string{"nl_BE": w.nl, "fr_BE": w.fr, "de_BE": w.de, "en_US": w.en} {
			name, err := h.Name(loc)
			if expected == "" {
				if !errors.Is(err, holidays.ErrMissingTranslation) {
					t.Errorf("%s Name(%s) = (%q, %v), want ErrMissingTranslation", w.key, loc, name, err)
				}
				continue
			}
			if err != nil {
				t.Errorf("%s Name(%s) error: %v", w.key, loc, err)
				continue
			}
			if name != expected {
				t.Errorf("%s Name(%s) = %q, want %q", w.key, loc, name, expected)
			}
		}
	}

	if gotOfficial := p.Official().Count(); gotOfficial != 10 {
		t.Errorf("Belgium official count = %d, want 10", gotOfficial)
	}
	if gotObserved := p.Observed().Count(); gotObserved != 2 {
		t.Errorf("Belgium observed count = %d, want 2", gotObserved)
	}
	if gotBank := p.Bank().Count(); gotBank != 0 {
		t.Errorf("Belgium bank count = %d, want 0", gotBank)
	}

	// Working day & weekend checks in Belgium
	if !p.IsHoliday(time.Date(2026, time.July, 21, 14, 30, 0, 0, time.UTC)) {
		t.Error("2026-07-21 should be a holiday in Belgium")
	}
	if p.IsWorkingDay(time.Date(2026, time.July, 21, 0, 0, 0, 0, time.UTC)) {
		t.Error("2026-07-21 should not be a working day in Belgium")
	}
	if !p.IsWorkingDay(time.Date(2026, time.July, 22, 0, 0, 0, 0, time.UTC)) {
		t.Error("2026-07-22 should be a working day in Belgium")
	}
	if !p.IsWeekendDay(time.Date(2026, time.July, 18, 0, 0, 0, 0, time.UTC)) {
		t.Error("Saturday should be a weekend day in Belgium")
	}
	if !p.IsWeekendDay(time.Date(2026, time.July, 19, 0, 0, 0, 0, time.UTC)) {
		t.Error("Sunday should be a weekend day in Belgium")
	}

	// Next/Previous across year boundary
	nextNat, err := p.Next("nationalDay")
	if err != nil || nextNat == nil || nextNat.String() != "2027-07-21" {
		t.Fatalf("Next(nationalDay) = (%v, %v), want 2027-07-21", nextNat, err)
	}
	prevNat, err := p.Previous("nationalDay")
	if err != nil || prevNat == nil || prevNat.String() != "2025-07-21" {
		t.Fatalf("Previous(nationalDay) = (%v, %v), want 2025-07-21", prevNat, err)
	}

	// Working day navigation across Belgian National Day (Tue 2026-07-21)
	nextWD, err := holidays.NextWorkingDay("Belgium", time.Date(2026, time.July, 20, 0, 0, 0, 0, time.UTC), 1)
	if err != nil || nextWD.Format("2006-01-02") != "2026-07-22" {
		t.Fatalf("NextWorkingDay(BE, 2026-07-20, 1) = (%v, %v), want 2026-07-22", nextWD, err)
	}
	prevWD, err := holidays.PrevWorkingDay("Belgium", time.Date(2026, time.July, 22, 0, 0, 0, 0, time.UTC), 1)
	if err != nil || prevWD.Format("2006-01-02") != "2026-07-20" {
		t.Fatalf("PrevWorkingDay(BE, 2026-07-22, 1) = (%v, %v), want 2026-07-20", prevWD, err)
	}
}

func TestHolidayAndSubstituteHoliday(t *testing.T) {
	d1 := time.Date(2026, time.January, 1, 15, 45, 30, 0, time.UTC)
	h, err := holidays.NewHoliday("testHoliday", map[string]string{"en": "Test Day", "nl_BE": "Testdag"}, d1)
	if err != nil {
		t.Fatalf("NewHoliday: %v", err)
	}
	if h.Date().Hour() != 0 || h.Date().Minute() != 0 || h.Date().Second() != 0 {
		t.Errorf("Holiday date not normalized to midnight: %v", h.Date())
	}
	if _, err := holidays.NewHoliday("", nil, d1); !errors.Is(err, holidays.ErrInvalidArgument) {
		t.Errorf("blank key: got %v, want ErrInvalidArgument", err)
	}
	if _, err := holidays.NewHoliday("k", nil, d1, holidays.WithDisplayLocale("bad_LOCALE")); !errors.Is(err, holidays.ErrUnknownLocale) {
		t.Errorf("unknown locale: got %v, want ErrUnknownLocale", err)
	}
	if _, err := h.Name("fr_FR"); !errors.Is(err, holidays.ErrMissingTranslation) {
		t.Errorf("missing translation: got %v, want ErrMissingTranslation", err)
	}
	if name, err := h.Name("fr_FR", holidays.LocaleKey); err != nil || name != "testHoliday" {
		t.Errorf("LocaleKey fallback: got (%q, %v), want (testHoliday, nil)", name, err)
	}

	// Substitute holiday on same date must fail
	if _, err := holidays.NewSubstituteHoliday(h, nil, d1); !errors.Is(err, holidays.ErrInvalidArgument) {
		t.Errorf("same date substitute: got %v, want ErrInvalidArgument", err)
	}

	d2 := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC)
	sub, err := holidays.NewSubstituteHoliday(h, nil, d2, holidays.WithDisplayLocale("en_US"), holidays.WithType(holidays.TypeOfficial))
	if err != nil {
		t.Fatalf("NewSubstituteHoliday: %v", err)
	}
	if sub.Key() != "substituteHoliday:testHoliday" {
		t.Errorf("sub.Key() = %q, want substituteHoliday:testHoliday", sub.Key())
	}
	if !sub.IsSubstitute() || sub.SubstitutedHoliday() != h {
		t.Errorf("substitute linkage broken")
	}
	sub.MergeGlobalTranslations(holidays.GlobalTranslations())
	if got := sub.DisplayName(); got != "Test Day observed" {
		t.Errorf("sub.DisplayName() = %q, want %q", got, "Test Day observed")
	}
	// Explicit locale without a substituteHoliday pattern falls back to key (matching PHP)
	if got, err := sub.Name("fr_FR"); err != nil || got != "substituteHoliday:testHoliday" {
		t.Errorf("sub.Name(fr_FR) = (%q, %v), want (substituteHoliday:testHoliday, nil)", got, err)
	}

	// JSON serialization
	raw, err := json.Marshal(sub.AsHoliday())
	if err != nil {
		t.Fatalf("MarshalJSON: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	if decoded["shortName"] != "substituteHoliday:testHoliday" {
		t.Errorf("JSON shortName = %v", decoded["shortName"])
	}
	if _, ok := decoded["substitutedHoliday"]; !ok {
		t.Errorf("JSON missing substitutedHoliday")
	}
}

func TestFiltersAndProviderMethods(t *testing.T) {
	p, err := holidays.Create("Belgium", 2026)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Between inclusive vs exclusive
	start := time.Date(2026, time.April, 5, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
	inc, err := p.Between(start, end)
	if err != nil {
		t.Fatalf("Between inclusive: %v", err)
	}
	if got := inc.HolidayNames(); !slices.Equal(got, []string{"easter", "easterMonday", "internationalWorkersDay"}) {
		t.Errorf("Between inclusive = %v", got)
	}
	exc, err := p.Between(start, end, false)
	if err != nil {
		t.Fatalf("Between exclusive: %v", err)
	}
	if got := exc.HolidayNames(); !slices.Equal(got, []string{"easterMonday"}) {
		t.Errorf("Between exclusive = %v", got)
	}
	if _, err := p.Between(end, start); !errors.Is(err, holidays.ErrInvalidArgument) {
		t.Errorf("reversed Between: got %v, want ErrInvalidArgument", err)
	}

	// On filter
	on := p.On(time.Date(2026, time.July, 21, 0, 0, 0, 0, time.UTC))
	if on.Count() != 1 || on.HolidayNames()[0] != "nationalDay" {
		t.Errorf("On(2026-07-21) = %v", on.HolidayNames())
	}

	// Standalone filters
	if holidays.OfficialHolidaysFilter(p.Holidays()).Count() != 10 {
		t.Errorf("OfficialHolidaysFilter count mismatch")
	}
	if holidays.ObservedHolidaysFilter(p.Holidays()).Count() != 2 {
		t.Errorf("ObservedHolidaysFilter count mismatch")
	}
	if holidays.BankHolidaysFilter(p.Holidays()).Count() != 0 {
		t.Errorf("BankHolidaysFilter count mismatch")
	}
	if holidays.SeasonalHolidaysFilter(p.Holidays()).Count() != 0 {
		t.Errorf("SeasonalHolidaysFilter count mismatch")
	}
	if holidays.OtherHolidaysFilter(p.Holidays()).Count() != 0 {
		t.Errorf("OtherHolidaysFilter count mismatch")
	}
	if holidays.OnFilter(p.Holidays(), time.Date(2026, time.December, 25, 0, 0, 0, 0, time.UTC)).Count() != 1 {
		t.Errorf("OnFilter count mismatch")
	}

	// WhenIs / WhatWeekDayIs
	when, err := p.WhenIs("nationalDay")
	if err != nil || when != "2026-07-21" {
		t.Errorf("WhenIs(nationalDay) = (%q, %v)", when, err)
	}
	wd, err := p.WhatWeekDayIs("nationalDay")
	if err != nil || wd != int(time.Tuesday) {
		t.Errorf("WhatWeekDayIs(nationalDay) = (%d, %v), want Tuesday(2)", wd, err)
	}
	if _, err := p.WhenIs(""); !errors.Is(err, holidays.ErrInvalidArgument) {
		t.Errorf("WhenIs blank: got %v", err)
	}
	if _, err := p.WhenIs("nonExistent"); !errors.Is(err, holidays.ErrHolidayNotFound) {
		t.Errorf("WhenIs missing: got %v", err)
	}

	// RemoveHoliday & Count recomputation
	if err := p.RemoveHoliday(""); !errors.Is(err, holidays.ErrInvalidArgument) {
		t.Errorf("RemoveHoliday blank: got %v", err)
	}
	if err := p.RemoveHoliday("nationalDay"); err != nil {
		t.Fatalf("RemoveHoliday: %v", err)
	}
	if p.Count() != 11 {
		t.Errorf("Count after removal = %d, want 11", p.Count())
	}

	// Year boundary errors on Next/Previous
	minP, _ := holidays.Create("Belgium", holidays.YearLowerBound)
	if _, err := minP.Previous("newYearsDay"); !errors.Is(err, holidays.ErrInvalidYear) {
		t.Errorf("Previous at YearLowerBound: got %v, want ErrInvalidYear", err)
	}
	maxP, _ := holidays.Create("Belgium", holidays.YearUpperBound)
	if _, err := maxP.Next("newYearsDay"); !errors.Is(err, holidays.ErrInvalidYear) {
		t.Errorf("Next at YearUpperBound: got %v, want ErrInvalidYear", err)
	}
}

func TestMovableFeastsAndDST(t *testing.T) {
	// Known Easter dates (Western & Orthodox) including leap years and pre/post-1752 transition
	westernCases := map[int]string{
		1752: "1752-03-29",
		1753: "1753-04-22",
		2000: "2000-04-23",
		2024: "2024-03-31",
		2025: "2025-04-20",
		2026: "2026-04-05",
		2027: "2027-03-28",
	}
	for year, want := range westernCases {
		got, err := holidays.CalculateEaster(year, "UTC")
		if err != nil {
			t.Fatalf("CalculateEaster(%d): %v", year, err)
		}
		if got.Format("2006-01-02") != want {
			t.Errorf("CalculateEaster(%d) = %s, want %s", year, got.Format("2006-01-02"), want)
		}
	}

	orthodoxCases := map[int]string{
		2024: "2024-05-05",
		2025: "2025-04-20",
		2026: "2026-04-12",
		2027: "2027-05-02",
	}
	for year, want := range orthodoxCases {
		got, err := holidays.CalculateOrthodoxEaster(year, "Europe/Athens")
		if err != nil {
			t.Fatalf("CalculateOrthodoxEaster(%d): %v", year, err)
		}
		if got.Format("2006-01-02") != want {
			t.Errorf("CalculateOrthodoxEaster(%d) = %s, want %s", year, got.Format("2006-01-02"), want)
		}
	}

	// DST transitions in Europe/Brussels for 2026: summer 2026-03-29, winter 2026-10-25
	summer, err := holidays.SummerTime(2026, "Europe/Brussels", "en_US")
	if err != nil || summer == nil || summer.String() != "2026-03-29" || summer.Type() != holidays.TypeSeason {
		t.Errorf("SummerTime(2026, Europe/Brussels) = (%v, %v), want 2026-03-29 season", summer, err)
	}
	winter, err := holidays.WinterTime(2026, "Europe/Brussels", "en_US")
	if err != nil || winter == nil || winter.String() != "2026-10-25" || winter.Type() != holidays.TypeSeason {
		t.Errorf("WinterTime(2026, Europe/Brussels) = (%v, %v), want 2026-10-25 season", winter, err)
	}
	// UTC has no DST
	noSummer, err := holidays.SummerTime(2026, "UTC", "en_US")
	if err != nil || noSummer != nil {
		t.Errorf("SummerTime(2026, UTC) = (%v, %v), want (nil, nil)", noSummer, err)
	}
}

func TestCustomProviderRegistration(t *testing.T) {
	err := holidays.RegisterProvider(holidays.ProviderDefinition{
		ID:       "ZZ-TEST",
		Name:     "CustomTestProvider",
		Timezone: "UTC",
		Sources:  []string{"https://example.test/holidays"},
		Init: func(p *holidays.Provider) error {
			h, err := holidays.NewHoliday("customDay", map[string]string{"en": "Custom Day"}, time.Date(p.Year(), time.February, 29, 0, 0, 0, 0, time.UTC))
			if err != nil {
				return err
			}
			p.AddHoliday(h)
			return nil
		},
	})
	if err != nil {
		t.Fatalf("RegisterProvider: %v", err)
	}
	t.Cleanup(func() { holidays.UnregisterProvider("CustomTestProvider") })

	p, err := holidays.CreateByISO3166_2("ZZ-TEST", 2024)
	if err != nil {
		t.Fatalf("CreateByISO3166_2(ZZ-TEST, 2024): %v", err)
	}
	if p.Count() != 1 || p.Holiday("customDay").String() != "2024-02-29" {
		t.Errorf("custom provider leap day = %v", p.HolidayDates())
	}
}
