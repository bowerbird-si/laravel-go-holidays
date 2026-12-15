package holidays_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	holidays "github.com/bowerbird-si/laravel-go-holidays"
)

func loadFixture[T any](t *testing.T, name string) T {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "conformance", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal fixture %s: %v", name, err)
	}
	return out
}

// holidayTuple matches PHP's [key, date, type, substitutedKeyOrNull].
type holidayTuple [4]any

func parseHolidayTuples(t *testing.T, raw []holidayTuple) []expectedHoliday {
	t.Helper()
	out := make([]expectedHoliday, len(raw))
	for i, tup := range raw {
		key, _ := tup[0].(string)
		date, _ := tup[1].(string)
		typ, _ := tup[2].(string)
		var subOf string
		if tup[3] != nil {
			subOf, _ = tup[3].(string)
		}
		out[i] = expectedHoliday{key: key, date: date, typ: typ, subOf: subOf}
	}
	return out
}

type expectedHoliday struct {
	key   string
	date  string
	typ   string
	subOf string
}

func assertHolidaySliceMatches(t *testing.T, label string, got []*holidays.Holiday, want []expectedHoliday) {
	t.Helper()
	if len(got) != len(want) {
		gotKeys := make([]string, len(got))
		for i, h := range got {
			gotKeys[i] = h.Key() + ":" + h.String()
		}
		wantKeys := make([]string, len(want))
		for i, h := range want {
			wantKeys[i] = h.key + ":" + h.date
		}
		t.Fatalf("%s: holiday len got=%d want=%d\n  got : %v\n  want: %v", label, len(got), len(want), gotKeys, wantKeys)
	}
	for i, w := range want {
		g := got[i]
		if g.Key() != w.key || g.String() != w.date || string(g.Type()) != w.typ {
			t.Errorf("%s[%d]: got (%q, %s, %s), want (%q, %s, %s)", label, i, g.Key(), g.String(), g.Type(), w.key, w.date, w.typ)
		}
		if w.subOf == "" {
			if g.IsSubstitute() {
				t.Errorf("%s[%d] %s: expected regular holiday, got substitute of %q", label, i, g.Key(), g.SubstitutedHoliday().Key())
			}
		} else {
			if !g.IsSubstitute() || g.SubstitutedHoliday() == nil || g.SubstitutedHoliday().Key() != w.subOf {
				gotSub := ""
				if g.SubstitutedHoliday() != nil {
					gotSub = g.SubstitutedHoliday().Key()
				}
				t.Errorf("%s[%d] %s: expected substitute of %q, got %q", label, i, g.Key(), w.subOf, gotSub)
			}
		}
	}
}

func parseFixtureDate(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		t.Fatalf("parse date %q: %v", s, err)
	}
	return d
}

// ---------------------------------------------------------------------------
// factory.json
// ---------------------------------------------------------------------------

type factoryFile struct {
	Cases []json.RawMessage `json:"cases"`
}

func TestConformanceFactory(t *testing.T) {
	f := loadFixture[factoryFile](t, "factory.json")
	for _, raw := range f.Cases {
		var hdr struct {
			ID   string `json:"id"`
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(raw, &hdr); err != nil {
			t.Fatalf("unmarshal factory header: %v", err)
		}
		t.Run(hdr.ID, func(t *testing.T) {
			switch hdr.Kind {
			case "providers_map":
				var c struct {
					Count     int               `json:"count"`
					Providers map[string]string `json:"providers"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				got := holidays.Providers()
				if len(got) != c.Count {
					t.Fatalf("Providers() len = %d, want %d", len(got), c.Count)
				}
				for iso, name := range c.Providers {
					if got[iso] != name {
						t.Errorf("Providers()[%q] = %q, want %q", iso, got[iso], name)
					}
				}

			case "available_locales":
				var c struct {
					Count   int      `json:"count"`
					Locales []string `json:"locales"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				got := holidays.AvailableLocales()
				if len(got) != c.Count {
					t.Fatalf("AvailableLocales() len = %d, want %d", len(got), c.Count)
				}
				if !slices.Equal(got, c.Locales) {
					t.Fatalf("AvailableLocales() differs from PHP fixture")
				}

			case "constants":
				var c struct {
					DefaultLocale  string `json:"default_locale"`
					YearLowerBound int    `json:"year_lower_bound"`
					YearUpperBound int    `json:"year_upper_bound"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				if holidays.DefaultLocale != c.DefaultLocale {
					t.Errorf("DefaultLocale = %q, want %q", holidays.DefaultLocale, c.DefaultLocale)
				}
				if holidays.YearLowerBound != c.YearLowerBound {
					t.Errorf("YearLowerBound = %d, want %d", holidays.YearLowerBound, c.YearLowerBound)
				}
				if holidays.YearUpperBound != c.YearUpperBound {
					t.Errorf("YearUpperBound = %d, want %d", holidays.YearUpperBound, c.YearUpperBound)
				}

			case "create_ok":
				var c struct {
					Method       string         `json:"method"`
					Arg          string         `json:"arg"`
					Year         int            `json:"year"`
					Locale       string         `json:"locale"`
					ResolvedYear int            `json:"resolved_year"`
					Count        int            `json:"count"`
					Holidays     []holidayTuple `json:"holidays"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				var (
					p   *holidays.Provider
					err error
				)
				switch c.Method {
				case "create":
					p, err = holidays.Create(c.Arg, c.Year, holidays.WithLocale(c.Locale))
				case "createByISO3166_2":
					p, err = holidays.CreateByISO3166_2(c.Arg, c.Year, holidays.WithLocale(c.Locale))
				default:
					t.Fatalf("unexpected method %q", c.Method)
				}
				if err != nil {
					t.Fatalf("%s(%q, %d, %q) failed: %v", c.Method, c.Arg, c.Year, c.Locale, err)
				}
				if p.Year() != c.ResolvedYear {
					t.Errorf("Year() = %d, want %d", p.Year(), c.ResolvedYear)
				}
				if p.Count() != c.Count {
					t.Errorf("Count() = %d, want %d", p.Count(), c.Count)
				}
				assertHolidaySliceMatches(t, hdr.ID, p.Holidays(), parseHolidayTuples(t, c.Holidays))

			case "error":
				var c struct {
					ID        string `json:"id"`
					Exception string `json:"exception"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				checkFactoryErrorCase(t, c.ID)

			default:
				t.Fatalf("unhandled factory fixture kind %q", hdr.Kind)
			}
		})
	}
}

func checkFactoryErrorCase(t *testing.T, id string) {
	t.Helper()
	switch id {
	case "factory-err-unknown-provider":
		if _, err := holidays.Create("Atlantis", 2026); !errors.Is(err, holidays.ErrProviderNotFound) {
			t.Fatalf("got %v, want ErrProviderNotFound", err)
		}
	case "factory-err-abstract-provider":
		if _, err := holidays.Create("AbstractProvider", 2026); !errors.Is(err, holidays.ErrProviderNotFound) {
			t.Fatalf("got %v, want ErrProviderNotFound", err)
		}
	case "factory-err-unknown-iso":
		if _, err := holidays.CreateByISO3166_2("ZZ", 2026); !errors.Is(err, holidays.ErrProviderNotFound) {
			t.Fatalf("got %v, want ErrProviderNotFound", err)
		}
	case "factory-err-year-too-low":
		if _, err := holidays.Create("Belgium", 999); !errors.Is(err, holidays.ErrInvalidYear) {
			t.Fatalf("got %v, want ErrInvalidYear", err)
		}
	case "factory-err-year-too-high":
		if _, err := holidays.Create("Belgium", 10000); !errors.Is(err, holidays.ErrInvalidYear) {
			t.Fatalf("got %v, want ErrInvalidYear", err)
		}
	case "factory-err-unknown-locale":
		if _, err := holidays.Create("Belgium", 2026, holidays.WithLocale("xx_YY")); !errors.Is(err, holidays.ErrUnknownLocale) {
			t.Fatalf("got %v, want ErrUnknownLocale", err)
		}
	case "factory-err-holiday-blank-key":
		if _, err := holidays.NewHoliday("", nil, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)); !errors.Is(err, holidays.ErrInvalidArgument) {
			t.Fatalf("got %v, want ErrInvalidArgument", err)
		}
	case "factory-err-substitute-same-date":
		d := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		h, err := holidays.NewHoliday("newYearsDay", nil, d)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := holidays.NewSubstituteHoliday(h, nil, d); !errors.Is(err, holidays.ErrInvalidArgument) {
			t.Fatalf("got %v, want ErrInvalidArgument", err)
		}
	case "factory-err-when-is-missing":
		p, err := holidays.Create("Belgium", 2026)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := p.WhenIs("doesNotExist"); !errors.Is(err, holidays.ErrHolidayNotFound) {
			t.Fatalf("got %v, want ErrHolidayNotFound", err)
		}
	case "factory-err-when-is-blank":
		p, err := holidays.Create("Belgium", 2026)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := p.WhenIs(""); !errors.Is(err, holidays.ErrInvalidArgument) {
			t.Fatalf("got %v, want ErrInvalidArgument", err)
		}
	case "factory-err-between-inverted":
		p, err := holidays.Create("Belgium", 2026)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := p.Between(time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)); !errors.Is(err, holidays.ErrInvalidArgument) {
			t.Fatalf("got %v, want ErrInvalidArgument", err)
		}
	case "factory-err-missing-translation":
		p, err := holidays.Create("Belgium", 2026)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := p.Holiday("nationalDay").Name("ja_JP"); !errors.Is(err, holidays.ErrMissingTranslation) {
			t.Fatalf("got %v, want ErrMissingTranslation", err)
		}
	default:
		t.Fatalf("unhandled factory error case %q", id)
	}
}

// ---------------------------------------------------------------------------
// calendar.json
// ---------------------------------------------------------------------------

type calendarFile struct {
	Cases []json.RawMessage `json:"cases"`
}

func TestConformanceCalendar(t *testing.T) {
	f := loadFixture[calendarFile](t, "calendar.json")
	for _, raw := range f.Cases {
		var hdr struct {
			ID   string `json:"id"`
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(raw, &hdr); err != nil {
			t.Fatal(err)
		}
		t.Run(hdr.ID, func(t *testing.T) {
			switch hdr.Kind {
			case "western_easter":
				var c struct {
					Dates map[string]string `json:"dates"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				for ys, want := range c.Dates {
					y, _ := strconv.Atoi(ys)
					got, err := holidays.CalculateEaster(y, "UTC")
					if err != nil {
						t.Fatalf("CalculateEaster(%d): %v", y, err)
					}
					if got.Format("2006-01-02") != want {
						t.Errorf("CalculateEaster(%d) = %s, want %s", y, got.Format("2006-01-02"), want)
					}
				}

			case "orthodox_easter":
				var c struct {
					Dates map[string]string `json:"dates"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				for ys, want := range c.Dates {
					y, _ := strconv.Atoi(ys)
					got, err := holidays.CalculateOrthodoxEaster(y, "UTC")
					if err != nil {
						t.Fatalf("CalculateOrthodoxEaster(%d): %v", y, err)
					}
					if got.Format("2006-01-02") != want {
						t.Errorf("CalculateOrthodoxEaster(%d) = %s, want %s", y, got.Format("2006-01-02"), want)
					}
				}

			case "christian_helpers":
				var c struct {
					Year     int `json:"year"`
					Holidays map[string]struct {
						Date string `json:"date"`
						Type string `json:"type"`
					} `json:"holidays"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				fns := map[string]func(int, string, string, ...holidays.Type) (*holidays.Holiday, error){
					"corpusChristi":        holidays.CorpusChristi,
					"allSaintsDay":         holidays.AllSaintsDay,
					"assumptionOfMary":     holidays.AssumptionOfMary,
					"goodFriday":           holidays.GoodFriday,
					"epiphany":             holidays.Epiphany,
					"stJosephsDay":         holidays.StJosephsDay,
					"stGeorgesDay":         holidays.StGeorgesDay,
					"reformationDay":       holidays.ReformationDay,
					"easter":               holidays.Easter,
					"pentecost":            holidays.Pentecost,
					"easterMonday":         holidays.EasterMonday,
					"ascensionDay":         holidays.AscensionDay,
					"pentecostMonday":      holidays.PentecostMonday,
					"christmasEve":         holidays.ChristmasEve,
					"christmasDay":         holidays.ChristmasDay,
					"secondChristmasDay":   holidays.SecondChristmasDay,
					"ashWednesday":         holidays.AshWednesday,
					"immaculateConception": holidays.ImmaculateConception,
					"stStephensDay":        holidays.StStephensDay,
					"maundyThursday":       holidays.MaundyThursday,
					"stJohnsDay":           holidays.StJohnsDay,
					"annunciation":         holidays.Annunciation,
				}
				for key, want := range c.Holidays {
					fn, ok := fns[key]
					if !ok {
						t.Fatalf("missing christian helper mapping for %q", key)
					}
					got, err := fn(c.Year, "UTC", holidays.DefaultLocale)
					if err != nil {
						t.Fatalf("%s(%d): %v", key, c.Year, err)
					}
					if got.String() != want.Date || string(got.Type()) != want.Type {
						t.Errorf("%s(%d): got (%s, %s), want (%s, %s)", key, c.Year, got.String(), got.Type(), want.Date, want.Type)
					}
				}

			case "common_helpers":
				var c struct {
					Year     int `json:"year"`
					Holidays map[string]struct {
						Date string `json:"date"`
						Type string `json:"type"`
					} `json:"holidays"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				fns := map[string]func(int, string, string, ...holidays.Type) (*holidays.Holiday, error){
					"newYearsDay":             holidays.NewYearsDay,
					"internationalWorkersDay": holidays.InternationalWorkersDay,
					"stMartinsDay":            holidays.StMartinsDay,
					"internationalWomensDay":  holidays.InternationalWomensDay,
					"newYearsEve":             holidays.NewYearsEve,
					"valentinesDay":           holidays.ValentinesDay,
					"worldAnimalDay":          holidays.WorldAnimalDay,
					"fathersDay":              holidays.FathersDay,
					"mothersDay":              holidays.MothersDay,
					"victoryInEuropeDay":      holidays.VictoryInEuropeDay,
					"armisticeDay":            holidays.ArmisticeDay,
				}
				for key, want := range c.Holidays {
					fn, ok := fns[key]
					if !ok {
						t.Fatalf("missing common helper mapping for %q", key)
					}
					got, err := fn(c.Year, "UTC", holidays.DefaultLocale)
					if err != nil {
						t.Fatalf("%s(%d): %v", key, c.Year, err)
					}
					if got.String() != want.Date || string(got.Type()) != want.Type {
						t.Errorf("%s(%d): got (%s, %s), want (%s, %s)", key, c.Year, got.String(), got.Type(), want.Date, want.Type)
					}
				}

			case "dst_transitions":
				var c struct {
					Timezone string  `json:"timezone"`
					Year     int     `json:"year"`
					Summer   *string `json:"summer"`
					Winter   *string `json:"winter"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				gotSummer, err := holidays.SummerTime(c.Year, c.Timezone, holidays.DefaultLocale)
				if err != nil {
					t.Fatalf("SummerTime(%d, %s): %v", c.Year, c.Timezone, err)
				}
				if c.Summer == nil {
					if gotSummer != nil {
						t.Errorf("SummerTime(%d, %s) = %s, want nil", c.Year, c.Timezone, gotSummer)
					}
				} else if gotSummer == nil || gotSummer.String() != *c.Summer {
					t.Errorf("SummerTime(%d, %s) = %v, want %s", c.Year, c.Timezone, gotSummer, *c.Summer)
				}
				gotWinter, err := holidays.WinterTime(c.Year, c.Timezone, holidays.DefaultLocale)
				if err != nil {
					t.Fatalf("WinterTime(%d, %s): %v", c.Year, c.Timezone, err)
				}
				if c.Winter == nil {
					if gotWinter != nil {
						t.Errorf("WinterTime(%d, %s) = %s, want nil", c.Year, c.Timezone, gotWinter)
					}
				} else if gotWinter == nil || gotWinter.String() != *c.Winter {
					t.Errorf("WinterTime(%d, %s) = %v, want %s", c.Year, c.Timezone, gotWinter, *c.Winter)
				}

			case "japan_equinox":
				var c struct {
					Dates map[string]struct {
						Vernal   string `json:"vernal"`
						Autumnal string `json:"autumnal"`
					} `json:"dates"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				for ys, want := range c.Dates {
					y, _ := strconv.Atoi(ys)
					p, err := holidays.Create("Japan", y)
					if err != nil {
						t.Fatalf("Japan %d: %v", y, err)
					}
					v := p.Holiday("vernalEquinoxDay")
					if want.Vernal != "" && (v == nil || v.String() != want.Vernal) {
						t.Errorf("Japan %d vernal = %v, want %s", y, v, want.Vernal)
					}
					a := p.Holiday("autumnalEquinoxDay")
					if want.Autumnal != "" && (a == nil || a.String() != want.Autumnal) {
						t.Errorf("Japan %d autumnal = %v, want %s", y, a, want.Autumnal)
					}
				}

			case "south_korea_lunar":
				var c struct {
					Dates map[string]map[string]string `json:"dates"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				for ys, keys := range c.Dates {
					y, _ := strconv.Atoi(ys)
					p, err := holidays.Create("SouthKorea", y)
					if err != nil {
						t.Fatalf("SouthKorea %d: %v", y, err)
					}
					for k, wantDate := range keys {
						h := p.Holiday(k)
						if h == nil || h.String() != wantDate {
							t.Errorf("SouthKorea %d %s = %v, want %s", y, k, h, wantDate)
						}
					}
				}

			case "new_zealand_matariki":
				var c struct {
					Dates map[string]string `json:"dates"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				for ys, wantDate := range c.Dates {
					y, _ := strconv.Atoi(ys)
					p, err := holidays.Create("NewZealand", y)
					if err != nil {
						t.Fatalf("NewZealand %d: %v", y, err)
					}
					h := p.Holiday("matariki")
					if wantDate == "" {
						if h != nil {
							t.Errorf("NewZealand %d matariki = %s, want nil", y, h)
						}
					} else if h == nil || h.String() != wantDate {
						t.Errorf("NewZealand %d matariki = %v, want %s", y, h, wantDate)
					}
				}

			default:
				t.Fatalf("unhandled calendar fixture kind %q", hdr.Kind)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// filters-and-methods.json
// ---------------------------------------------------------------------------

type filtersFile struct {
	Cases []json.RawMessage `json:"cases"`
}

type filterBucket struct {
	Count    int            `json:"count"`
	Holidays []holidayTuple `json:"holidays"`
}

func TestConformanceFiltersAndMethods(t *testing.T) {
	f := loadFixture[filtersFile](t, "filters-and-methods.json")
	for _, raw := range f.Cases {
		var hdr struct {
			ID   string `json:"id"`
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(raw, &hdr); err != nil {
			t.Fatal(err)
		}
		t.Run(hdr.ID, func(t *testing.T) {
			switch hdr.Kind {
			case "filters":
				var c struct {
					Provider         string            `json:"provider"`
					Year             int               `json:"year"`
					TotalCount       int               `json:"total_count"`
					HolidayNames     []string          `json:"holiday_names"`
					HolidayDates     map[string]string `json:"holiday_dates"`
					Official         filterBucket      `json:"official"`
					Observed         filterBucket      `json:"observed"`
					Seasonal         filterBucket      `json:"seasonal"`
					Bank             filterBucket      `json:"bank"`
					Other            filterBucket      `json:"other"`
					BetweenStart     string            `json:"between_start"`
					BetweenEnd       string            `json:"between_end"`
					BetweenInclusive filterBucket      `json:"between_inclusive"`
					BetweenExclusive filterBucket      `json:"between_exclusive"`
					OnDate           string            `json:"on_date"`
					On               filterBucket      `json:"on"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				p, err := holidays.Create(c.Provider, c.Year)
				if err != nil {
					t.Fatalf("Create(%q, %d): %v", c.Provider, c.Year, err)
				}
				if p.Count() != c.TotalCount {
					t.Errorf("Count() = %d, want %d", p.Count(), c.TotalCount)
				}
				if !slices.Equal(p.HolidayNames(), c.HolidayNames) {
					t.Errorf("HolidayNames() = %v, want %v", p.HolidayNames(), c.HolidayNames)
				}
				gotDates := p.HolidayDates()
				if len(gotDates) != len(c.HolidayDates) {
					t.Errorf("HolidayDates len = %d, want %d", len(gotDates), len(c.HolidayDates))
				}
				for k, v := range c.HolidayDates {
					if gotDates[k] != v {
						t.Errorf("HolidayDates[%q] = %q, want %q", k, gotDates[k], v)
					}
				}

				checkBucket := func(name string, got *holidays.HolidayList, want filterBucket) {
					t.Helper()
					if got.Count() != want.Count {
						t.Errorf("%s Count() = %d, want %d", name, got.Count(), want.Count)
					}
					assertHolidaySliceMatches(t, hdr.ID+"."+name, got.Holidays(), parseHolidayTuples(t, want.Holidays))
				}
				checkBucket("official", p.Official(), c.Official)
				checkBucket("observed", p.Observed(), c.Observed)
				checkBucket("seasonal", p.Seasonal(), c.Seasonal)
				checkBucket("bank", p.Bank(), c.Bank)
				checkBucket("other", p.Other(), c.Other)

				bs := parseFixtureDate(t, c.BetweenStart)
				be := parseFixtureDate(t, c.BetweenEnd)
				inc, err := p.Between(bs, be, true)
				if err != nil {
					t.Fatal(err)
				}
				checkBucket("between_inclusive", inc, c.BetweenInclusive)
				exc, err := p.Between(bs, be, false)
				if err != nil {
					t.Fatal(err)
				}
				checkBucket("between_exclusive", exc, c.BetweenExclusive)

				onList := p.On(parseFixtureDate(t, c.OnDate))
				checkBucket("on", onList, c.On)

			case "working_day":
				var c struct {
					Provider  string `json:"provider"`
					Direction string `json:"direction"`
					Start     string `json:"start"`
					Days      int    `json:"days"`
					Result    string `json:"result"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				start := parseFixtureDate(t, c.Start)
				var (
					got time.Time
					err error
				)
				switch c.Direction {
				case "next":
					got, err = holidays.NextWorkingDay(c.Provider, start, c.Days)
				case "prev":
					got, err = holidays.PrevWorkingDay(c.Provider, start, c.Days)
				default:
					t.Fatalf("unknown direction %q", c.Direction)
				}
				if err != nil {
					t.Fatalf("%sWorkingDay(%q, %s, %d): %v", c.Direction, c.Provider, c.Start, c.Days, err)
				}
				if got.Format("2006-01-02") != c.Result {
					t.Errorf("%sWorkingDay(%q, %s, %d) = %s, want %s", c.Direction, c.Provider, c.Start, c.Days, got.Format("2006-01-02"), c.Result)
				}

			case "day_queries":
				var c struct {
					Provider string `json:"provider"`
					Year     int    `json:"year"`
					Results  map[string]struct {
						IsHoliday    bool `json:"is_holiday"`
						IsWeekend    bool `json:"is_weekend"`
						IsWorkingDay bool `json:"is_working_day"`
					} `json:"results"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				p, err := holidays.Create(c.Provider, c.Year)
				if err != nil {
					t.Fatal(err)
				}
				for ds, want := range c.Results {
					d := parseFixtureDate(t, ds)
					if p.IsHoliday(d) != want.IsHoliday {
						t.Errorf("%s IsHoliday(%s) = %v, want %v", c.Provider, ds, p.IsHoliday(d), want.IsHoliday)
					}
					if p.IsWeekendDay(d) != want.IsWeekend {
						t.Errorf("%s IsWeekendDay(%s) = %v, want %v", c.Provider, ds, p.IsWeekendDay(d), want.IsWeekend)
					}
					if p.IsWorkingDay(d) != want.IsWorkingDay {
						t.Errorf("%s IsWorkingDay(%s) = %v, want %v", c.Provider, ds, p.IsWorkingDay(d), want.IsWorkingDay)
					}
				}

			case "weekend_data":
				var c struct {
					Table map[string][]int `json:"table"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				got := holidays.WeekendData()
				if len(got) != len(c.Table) {
					t.Fatalf("WeekendData len = %d, want %d", len(got), len(c.Table))
				}
				for iso, wantDays := range c.Table {
					gotDays := got[iso]
					gotInts := make([]int, len(gotDays))
					for i, wd := range gotDays {
						gotInts[i] = int(wd)
					}
					if !slices.Equal(gotInts, wantDays) {
						t.Errorf("WeekendData[%q] = %v, want %v", iso, gotInts, wantDays)
					}
				}

			case "provider_methods":
				var c struct {
					Provider       string            `json:"provider"`
					Year           int               `json:"year"`
					WhenIs         map[string]string `json:"when_is"`
					WhatWeekDayIs  map[string]int    `json:"what_weekday_is"`
					NextEaster     string            `json:"next_easter"`
					PreviousEaster string            `json:"previous_easter"`
					Sources        []string          `json:"sources"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				p, err := holidays.Create(c.Provider, c.Year)
				if err != nil {
					t.Fatal(err)
				}
				for k, want := range c.WhenIs {
					got, err := p.WhenIs(k)
					if err != nil || got != want {
						t.Errorf("WhenIs(%q) = (%q, %v), want %q", k, got, err, want)
					}
				}
				for k, want := range c.WhatWeekDayIs {
					got, err := p.WhatWeekDayIs(k)
					if err != nil || got != want {
						t.Errorf("WhatWeekDayIs(%q) = (%d, %v), want %d", k, got, err, want)
					}
				}
				if nextH, err := p.Next("easter"); err != nil || nextH == nil || nextH.String() != c.NextEaster {
					t.Errorf("Next(easter) = (%v, %v), want %s", nextH, err, c.NextEaster)
				}
				if prevH, err := p.Previous("easter"); err != nil || prevH == nil || prevH.String() != c.PreviousEaster {
					t.Errorf("Previous(easter) = (%v, %v), want %s", prevH, err, c.PreviousEaster)
				}
				if !slices.Equal(p.Sources(), c.Sources) {
					t.Errorf("Sources() = %v, want %v", p.Sources(), c.Sources)
				}

			case "mutate":
				var c struct {
					Provider string `json:"provider"`
					Year     int    `json:"year"`
					Removed  string `json:"removed"`
					Added    struct {
						Key  string `json:"key"`
						Date string `json:"date"`
						Type string `json:"type"`
					} `json:"added"`
					Count        int               `json:"count"`
					HolidayNames []string          `json:"holiday_names"`
					HolidayDates map[string]string `json:"holiday_dates"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				p, err := holidays.Create(c.Provider, c.Year)
				if err != nil {
					t.Fatal(err)
				}
				if err := p.RemoveHoliday(c.Removed); err != nil {
					t.Fatal(err)
				}
				added, err := holidays.NewHoliday(c.Added.Key, nil, parseFixtureDate(t, c.Added.Date), holidays.WithType(holidays.Type(c.Added.Type)))
				if err != nil {
					t.Fatal(err)
				}
				p.AddHoliday(added)
				if p.Count() != c.Count {
					t.Errorf("Count() = %d, want %d", p.Count(), c.Count)
				}
				if !slices.Equal(p.HolidayNames(), c.HolidayNames) {
					t.Errorf("HolidayNames() = %v, want %v", p.HolidayNames(), c.HolidayNames)
				}
				for k, v := range c.HolidayDates {
					if p.HolidayDates()[k] != v {
						t.Errorf("HolidayDates[%q] = %q, want %q", k, p.HolidayDates()[k], v)
					}
				}

			default:
				t.Fatalf("unhandled filters-and-methods kind %q", hdr.Kind)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// translations.json
// ---------------------------------------------------------------------------

type translationsFile struct {
	Cases []json.RawMessage `json:"cases"`
}

func TestConformanceTranslations(t *testing.T) {
	f := loadFixture[translationsFile](t, "translations.json")
	for _, raw := range f.Cases {
		var hdr struct {
			ID   string `json:"id"`
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(raw, &hdr); err != nil {
			t.Fatal(err)
		}
		t.Run(hdr.ID, func(t *testing.T) {
			switch hdr.Kind {
			case "global_bundle":
				var c struct {
					KeyCount     int                          `json:"key_count"`
					Translations map[string]map[string]string `json:"translations"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				global := holidays.GlobalTranslations()
				if len(c.Translations) != c.KeyCount {
					t.Fatalf("fixture key count mismatch")
				}
				for key, wantMap := range c.Translations {
					gotMap := global.Translations(key)
					if len(gotMap) != len(wantMap) {
						t.Errorf("global[%q] len = %d, want %d", key, len(gotMap), len(wantMap))
					}
					for loc, wantVal := range wantMap {
						gotVal, ok := global.Translation(key, loc)
						if !ok || gotVal != wantVal {
							t.Errorf("global[%q][%q] = (%q, %v), want %q", key, loc, gotVal, ok, wantVal)
						}
					}
				}

			case "provider_translations":
				var c struct {
					Provider string                       `json:"provider"`
					Year     int                          `json:"year"`
					Locales  map[string]map[string]string `json:"locales"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				for loc, expectedNames := range c.Locales {
					p, err := holidays.Create(c.Provider, c.Year, holidays.WithLocale(loc))
					if err != nil {
						t.Fatalf("Create(%q, %d, %q): %v", c.Provider, c.Year, loc, err)
					}
					for key, wantName := range expectedNames {
						h := p.Holiday(key)
						if h == nil {
							t.Errorf("%s %d (%s): missing holiday %q", c.Provider, c.Year, loc, key)
							continue
						}
						if got := h.DisplayName(); got != wantName {
							t.Errorf("%s %d (%s) %s: got %q, want %q", c.Provider, c.Year, loc, key, got, wantName)
						}
					}
				}

			case "fallback_resolution":
				var c struct {
					BeNationalDefaultNlBe      string `json:"be_national_default_nl_be"`
					BeNationalEmptyArray       string `json:"be_national_empty_array"`
					BeNationalExplicitFrBe     string `json:"be_national_explicit_fr_be"`
					BeNationalExplicitFallback string `json:"be_national_explicit_list_fallback"`
					BeNationalKeyPseudoLocale  string `json:"be_national_key_pseudo_locale"`
					UsSubDefault               string `json:"us_sub_default"`
					UsSubFr                    string `json:"us_sub_fr"`
					UsSubNl                    string `json:"us_sub_nl"`
					UsSubUnknownExplicit       string `json:"us_sub_unknown_explicit"`
					CustomSubOverrideEn        string `json:"custom_sub_override_en"`
					CustomSubOverrideFr        string `json:"custom_sub_override_fr"`
				}
				if err := json.Unmarshal(raw, &c); err != nil {
					t.Fatal(err)
				}
				be, err := holidays.Create("Belgium", 2026, holidays.WithLocale("nl_BE"))
				if err != nil {
					t.Fatal(err)
				}
				nat := be.Holiday("nationalDay")
				checkName := func(label string, got string, err error, want string) {
					t.Helper()
					if err != nil || got != want {
						t.Errorf("%s: got (%q, %v), want %q", label, got, err, want)
					}
				}
				n, err := nat.Name()
				checkName("be_national_default_nl_be", n, err, c.BeNationalDefaultNlBe)
				n, err = nat.Name([]string{}...)
				checkName("be_national_empty_array", n, err, c.BeNationalEmptyArray)
				n, err = nat.Name("fr_BE")
				checkName("be_national_explicit_fr_be", n, err, c.BeNationalExplicitFrBe)
				n, err = nat.Name("ja_JP", "de_CH")
				checkName("be_national_explicit_list_fallback", n, err, c.BeNationalExplicitFallback)
				n, err = nat.Name(holidays.LocaleKey)
				checkName("be_national_key_pseudo_locale", n, err, c.BeNationalKeyPseudoLocale)

				us, err := holidays.Create("USA", 2026, holidays.WithLocale("en_US"))
				if err != nil {
					t.Fatal(err)
				}
				sub := us.Holiday("substituteHoliday:independenceDay")
				if sub == nil {
					t.Fatal("USA 2026 missing substituteHoliday:independenceDay")
				}
				n, err = sub.Name()
				checkName("us_sub_default", n, err, c.UsSubDefault)
				n, err = sub.Name("fr_FR")
				checkName("us_sub_fr", n, err, c.UsSubFr)
				n, err = sub.Name("nl_BE")
				checkName("us_sub_nl", n, err, c.UsSubNl)
				n, err = sub.Name("xx_YY")
				checkName("us_sub_unknown_explicit", n, err, c.UsSubUnknownExplicit)

				orig, err := holidays.NewHoliday("customDay", map[string]string{"en": "Custom Day"}, time.Date(2026, 7, 4, 0, 0, 0, 0, time.UTC))
				if err != nil {
					t.Fatal(err)
				}
				customSub, err := holidays.NewSubstituteHoliday(orig, map[string]string{"en": "Custom Observed"}, time.Date(2026, 7, 3, 0, 0, 0, 0, time.UTC))
				if err != nil {
					t.Fatal(err)
				}
				customSub.MergeGlobalTranslations(holidays.GlobalTranslations())
				n, err = customSub.Name("en_US")
				checkName("custom_sub_override_en", n, err, c.CustomSubOverrideEn)
				n, err = customSub.Name("fr_FR")
				checkName("custom_sub_override_fr", n, err, c.CustomSubOverrideFr)

			default:
				t.Fatalf("unhandled translations fixture kind %q", hdr.Kind)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// providers-grid.json (all 160 providers across 46 curated years)
// ---------------------------------------------------------------------------

type providerGridFile struct {
	Cases []struct {
		ID       string   `json:"id"`
		Provider string   `json:"provider"`
		ISO      string   `json:"iso"`
		Sources  []string `json:"sources"`
		Years    map[string]struct {
			Count    int            `json:"count"`
			Holidays []holidayTuple `json:"holidays"`
		} `json:"years"`
	} `json:"cases"`
}

func TestConformanceProvidersGrid(t *testing.T) {
	f := loadFixture[providerGridFile](t, "providers-grid.json")
	if len(f.Cases) != 160 {
		t.Fatalf("expected 160 providers in providers-grid.json, got %d", len(f.Cases))
	}
	for _, c := range f.Cases {
		t.Run(c.ID, func(t *testing.T) {
			checkedSources := false
			for ys, wantYear := range c.Years {
				y, err := strconv.Atoi(ys)
				if err != nil {
					t.Fatalf("bad year %q: %v", ys, err)
				}
				p, err := holidays.Create(c.Provider, y)
				if err != nil {
					t.Fatalf("Create(%q, %d): %v", c.Provider, y, err)
				}
				if !checkedSources {
					checkedSources = true
					if c.ISO != "" && p.ID() != c.ISO {
						t.Errorf("%s ID() = %q, want %q", c.Provider, p.ID(), c.ISO)
					}
					if !slices.Equal(p.Sources(), c.Sources) {
						t.Errorf("%s Sources() = %v, want %v", c.Provider, p.Sources(), c.Sources)
					}
				}
				if p.Count() != wantYear.Count {
					t.Errorf("%s %d Count() = %d, want %d", c.Provider, y, p.Count(), wantYear.Count)
				}
				assertHolidaySliceMatches(t, c.Provider+" "+ys, p.Holidays(), parseHolidayTuples(t, wantYear.Holidays))
			}
		})
	}
}

// ---------------------------------------------------------------------------
// providers-full-range.json (22 flagship providers across 1900-2100)
// ---------------------------------------------------------------------------

type providerFullRangeFile struct {
	Cases []struct {
		ID       string `json:"id"`
		Provider string `json:"provider"`
		Years    map[string]struct {
			Count    int            `json:"count"`
			Holidays []holidayTuple `json:"holidays"`
		} `json:"years"`
	} `json:"cases"`
}

func TestConformanceProvidersFullRange(t *testing.T) {
	f := loadFixture[providerFullRangeFile](t, "providers-full-range.json")
	for _, c := range f.Cases {
		t.Run(c.ID, func(t *testing.T) {
			for ys, wantYear := range c.Years {
				y, err := strconv.Atoi(ys)
				if err != nil {
					t.Fatalf("bad year %q: %v", ys, err)
				}
				p, err := holidays.Create(c.Provider, y)
				if err != nil {
					t.Fatalf("Create(%q, %d): %v", c.Provider, y, err)
				}
				if p.Count() != wantYear.Count {
					t.Errorf("%s %d Count() = %d, want %d", c.Provider, y, p.Count(), wantYear.Count)
				}
				assertHolidaySliceMatches(t, c.Provider+" "+ys, p.Holidays(), parseHolidayTuples(t, wantYear.Holidays))
			}
		})
	}
}

// Ensure manifest.json case count stays consistent with the synced files.
func TestConformanceManifestCount(t *testing.T) {
	manifest := loadFixture[struct {
		TotalCases int            `json:"total_cases"`
		Files      map[string]int `json:"files"`
	}](t, "manifest.json")

	sum := 0
	for fn, n := range manifest.Files {
		if !strings.HasSuffix(fn, ".json") {
			t.Errorf("unexpected file %q in manifest", fn)
		}
		sum += n
	}
	if sum != manifest.TotalCases || manifest.TotalCases != 268 {
		t.Errorf("manifest total_cases = %d (sum=%d), want 268", manifest.TotalCases, sum)
	}
}
