// Provenance: movable-feast and common holiday calculations ported from
// azuyalabs/yasumi 2.13.0 (commit d2fa2136388e068b9501fb0a55ffcb11293af468), MIT License.
// Upstream files: src/Yasumi/Provider/ChristianHolidays.php,
// src/Yasumi/Provider/CommonHolidays.php, src/Yasumi/Provider/DateTimeZoneFactory.php.

package holidays

import (
	"fmt"
	"sync"
	"time"
)

var tzCache sync.Map // map[string]*time.Location

// loadLocation caches IANA timezones, matching Yasumi's DateTimeZoneFactory.
func loadLocation(tz string) (*time.Location, error) {
	if tz == "" {
		return time.UTC, nil
	}
	if v, ok := tzCache.Load(tz); ok {
		return v.(*time.Location), nil
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return nil, newError(ErrInvalidArgument, "loadLocation", "unknown timezone %q: %v", tz, err)
	}
	tzCache.Store(tz, loc)
	return loc, nil
}

// wallTimeIn constructs a local wall time (year, month, day, hour, min, sec,
// nsec) in loc. When the wall time falls inside a forward timezone offset jump
// (such as a midnight DST spring-forward in America/Fortaleza 1985-11-02, an
// LMT shift in America/Whitehorse 1900-08-20, or the skipped calendar day in
// Pacific/Apia 2011-12-30), Go's time.Date resolves backward into the
// pre-transition offset; we move forward by the exact offset delta
// (UTC(wall) - offBefore), matching PHP's DateTime normalization to the second.
func wallTimeIn(year int, month time.Month, day, hour, min, sec, nsec int, loc *time.Location) time.Time {
	if loc == nil {
		loc = time.UTC
	}
	// First normalize arbitrary calendar overflow/underflow in pure civil math.
	civil := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	cy, cm, cd := civil.Year(), civil.Month(), civil.Day()

	t := time.Date(cy, cm, cd, hour, min, sec, nsec, loc)
	if t.Year() == cy && t.Month() == cm && t.Day() == cd &&
		t.Hour() == hour && t.Minute() == min && t.Second() == sec {
		// On a fall-back overlap (for example Asia/Tehran 2022-09-21 23:30),
		// Go's time.Date selects the later offset while PHP selects the earlier
		// occurrence. Check whether the pre-transition offset yields the exact
		// same wall time at an earlier instant.
		_, offT := t.Zone()
		_, offPrev := t.Add(-24 * time.Hour).Zone()
		if offPrev > offT {
			earlier := time.Date(cy, cm, cd, hour, min, sec, nsec, time.UTC).
				Add(-time.Duration(offPrev) * time.Second).
				In(loc)
			if earlier.Before(t) &&
				earlier.Year() == cy && earlier.Month() == cm && earlier.Day() == cd &&
				earlier.Hour() == hour && earlier.Minute() == min && earlier.Second() == sec {
				return earlier
			}
		}
		return t
	}
	_, offBefore := t.Add(-24 * time.Hour).Zone()
	return time.Date(cy, cm, cd, hour, min, sec, nsec, time.UTC).
		Add(-time.Duration(offBefore) * time.Second).
		In(loc)
}

func midnightIn(year int, month time.Month, day int, loc *time.Location) time.Time {
	return wallTimeIn(year, month, day, 0, 0, 0, 0, loc)
}

func dateIn(year int, month time.Month, day int, tz string) (time.Time, error) {
	loc, err := loadLocation(tz)
	if err != nil {
		return time.Time{}, err
	}
	return midnightIn(year, month, day, loc), nil
}

func addDays(d time.Time, days int) time.Time {
	return midnightIn(d.Year(), d.Month(), d.Day()+days, d.Location())
}

// nthWeekdayOfMonth returns the nth (1-based) occurrence of weekday in year/month.
func nthWeekdayOfMonth(year int, month time.Month, weekday time.Weekday, n int, tz string) (time.Time, error) {
	loc, err := loadLocation(tz)
	if err != nil {
		return time.Time{}, err
	}
	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	offset := (int(weekday) - int(first.Weekday()) + 7) % 7
	day := 1 + offset + (n-1)*7
	return midnightIn(year, month, day, loc), nil
}

// lastWeekdayOfMonth returns the last occurrence of weekday in year/month.
func lastWeekdayOfMonth(year int, month time.Month, weekday time.Weekday, tz string) (time.Time, error) {
	loc, err := loadLocation(tz)
	if err != nil {
		return time.Time{}, err
	}
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC)
	offset := (int(last.Weekday()) - int(weekday) + 7) % 7
	return midnightIn(year, month, last.Day()-offset, loc), nil
}

// nextWeekday returns the strictly next occurrence of weekday after d
// (matching PHP's $date->modify('next <weekday>') / '<date> next <weekday>').
func nextWeekday(d time.Time, weekday time.Weekday) time.Time {
	diff := (int(weekday) - int(d.Weekday()) + 7) % 7
	if diff == 0 {
		diff = 7
	}
	return addDays(d, diff)
}

// nextOrSameWeekday returns d if d is already weekday, otherwise the next weekday.
func nextOrSameWeekday(d time.Time, weekday time.Weekday) time.Time {
	diff := (int(weekday) - int(d.Weekday()) + 7) % 7
	return addDays(d, diff)
}

// previousWeekday returns the strictly previous occurrence of weekday before d
// (matching PHP's $date->modify('previous <weekday>') / '<date> previous <weekday>').
func previousWeekday(d time.Time, weekday time.Weekday) time.Time {
	diff := (int(d.Weekday()) - int(weekday) + 7) % 7
	if diff == 0 {
		diff = 7
	}
	return addDays(d, -diff)
}

// parseYMD parses "YYYY-M-D" or "YYYY-MM-DD" into a midnight time.Time in tz.
func parseYMD(s, tz string) (time.Time, error) {
	var y, m, d int
	if _, err := fmt.Sscanf(s, "%d-%d-%d", &y, &m, &d); err != nil {
		return time.Time{}, newError(ErrInvalidArgument, "parseYMD", "invalid date %q: %v", s, err)
	}
	return dateIn(y, time.Month(m), d, tz)
}

// CalculateEaster calculates Western Easter Sunday for year in timezone.
// Uses the Julian algorithm for years <= 1752 and the Gregorian algorithm for
// years > 1752, matching PHP's easter_days and Yasumi's ChristianHolidays::calculateEaster
// across [YearLowerBound, YearUpperBound].
//
// PHP equivalent: ChristianHolidays::calculateEaster.
func CalculateEaster(year int, timezone string) (time.Time, error) {
	loc, err := loadLocation(timezone)
	if err != nil {
		return time.Time{}, err
	}

	golden := (year % 19) + 1
	var dom, pfm int
	if year <= 1752 {
		dom = (year + year/4 + 5) % 7
		if dom < 0 {
			dom += 7
		}
		pfm = (3 - (11 * golden) - 7) % 30
	} else {
		dom = (year + year/4 - year/100 + year/400) % 7
		if dom < 0 {
			dom += 7
		}
		solar := (year-1600)/100 - (year-1600)/400
		lunar := (((year - 1400) / 100) * 8) / 25
		pfm = (3 - (11 * golden) + solar - lunar) % 30
	}
	if pfm < 0 {
		pfm += 30
	}
	if pfm == 29 || (pfm == 28 && golden > 11) {
		pfm--
	}

	tmp := (4 - pfm - dom) % 7
	if tmp < 0 {
		tmp += 7
	}
	easterDays := pfm + tmp + 1

	return midnightIn(year, time.March, 21+easterDays, loc), nil
}

// CalculateOrthodoxEaster calculates Orthodox Easter Sunday on the Gregorian
// calendar for year in timezone using Meeus's Julian algorithm and the
// Julian-to-Gregorian century offset.
//
// PHP equivalent: ChristianHolidays::calculateOrthodoxEaster.
func CalculateOrthodoxEaster(year int, timezone string) (time.Time, error) {
	loc, err := loadLocation(timezone)
	if err != nil {
		return time.Time{}, err
	}

	a := year % 4
	b := year % 7
	c := year % 19
	d := (19*c + 15) % 30
	e := (2*a + 4*b - d + 34) % 7
	month := (d + e + 114) / 31
	day := ((d + e + 114) % 31) + 1

	julianToGregorian := year/100 - year/400 - 2

	return midnightIn(year, time.Month(month), day+julianToGregorian, loc), nil
}

func defaultType(t Type, fallback Type) Type {
	if t == "" {
		return fallback
	}
	return t
}

func fixedHoliday(key string, year int, month time.Month, day int, timezone, locale string, holidayType Type) (*Holiday, error) {
	d, err := dateIn(year, month, day, timezone)
	if err != nil {
		return nil, err
	}
	return NewHoliday(key, nil, d, WithDisplayLocale(locale), WithType(defaultType(holidayType, TypeOfficial)))
}

func easterOffsetHoliday(key string, year, offsetDays int, timezone, locale string, holidayType Type) (*Holiday, error) {
	easter, err := CalculateEaster(year, timezone)
	if err != nil {
		return nil, err
	}
	return NewHoliday(key, nil, addDays(easter, offsetDays), WithDisplayLocale(locale), WithType(defaultType(holidayType, TypeOfficial)))
}

// Common holiday helpers (PHP equivalent: Yasumi\Provider\CommonHolidays).

// NewYearsDay returns New Year's Day (January 1).
// PHP equivalent: CommonHolidays::newYearsDay.
func NewYearsDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("newYearsDay", year, time.January, 1, timezone, locale, firstType(holidayType, TypeOfficial))
}

// InternationalWorkersDay returns International Workers' Day (May 1).
// PHP equivalent: CommonHolidays::internationalWorkersDay.
func InternationalWorkersDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("internationalWorkersDay", year, time.May, 1, timezone, locale, firstType(holidayType, TypeOfficial))
}

// StMartinsDay returns St. Martin's Day (November 11).
// PHP equivalent: CommonHolidays::stMartinsDay.
func StMartinsDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("stMartinsDay", year, time.November, 11, timezone, locale, firstType(holidayType, TypeOfficial))
}

// InternationalWomensDay returns International Women's Day (March 8).
// PHP equivalent: CommonHolidays::internationalWomensDay.
func InternationalWomensDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("internationalWomensDay", year, time.March, 8, timezone, locale, firstType(holidayType, TypeOfficial))
}

// NewYearsEve returns New Year's Eve (December 31).
// PHP equivalent: CommonHolidays::newYearsEve.
func NewYearsEve(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("newYearsEve", year, time.December, 31, timezone, locale, firstType(holidayType, TypeOfficial))
}

// ValentinesDay returns Valentine's Day (February 14).
// PHP equivalent: CommonHolidays::valentinesDay.
func ValentinesDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("valentinesDay", year, time.February, 14, timezone, locale, firstType(holidayType, TypeOfficial))
}

// WorldAnimalDay returns World Animal Day (October 4).
// PHP equivalent: CommonHolidays::worldAnimalDay.
func WorldAnimalDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("worldAnimalDay", year, time.October, 4, timezone, locale, firstType(holidayType, TypeOfficial))
}

// FathersDay returns Father's Day (third Sunday of June).
// PHP equivalent: CommonHolidays::fathersDay.
func FathersDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	d, err := nthWeekdayOfMonth(year, time.June, time.Sunday, 3, timezone)
	if err != nil {
		return nil, err
	}
	return NewHoliday("fathersDay", nil, d, WithDisplayLocale(locale), WithType(firstType(holidayType, TypeOfficial)))
}

// MothersDay returns Mother's Day (second Sunday of May).
// PHP equivalent: CommonHolidays::mothersDay.
func MothersDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	d, err := nthWeekdayOfMonth(year, time.May, time.Sunday, 2, timezone)
	if err != nil {
		return nil, err
	}
	return NewHoliday("mothersDay", nil, d, WithDisplayLocale(locale), WithType(firstType(holidayType, TypeOfficial)))
}

// VictoryInEuropeDay returns Victory in Europe Day (May 8).
// PHP equivalent: CommonHolidays::victoryInEuropeDay.
func VictoryInEuropeDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("victoryInEuropeDay", year, time.May, 8, timezone, locale, firstType(holidayType, TypeOfficial))
}

// ArmisticeDay returns Armistice Day (November 11).
// PHP equivalent: CommonHolidays::armisticeDay.
func ArmisticeDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("armisticeDay", year, time.November, 11, timezone, locale, firstType(holidayType, TypeOfficial))
}

// SummerTime returns the daylight saving time start date for year in timezone,
// or (nil, nil) if timezone has no transition into DST during year.
// PHP equivalent: CommonHolidays::summerTime.
func SummerTime(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	d, found, err := calculateDSTTransition(year, timezone, true)
	if err != nil || !found {
		return nil, err
	}
	return NewHoliday("summerTime", nil, d, WithDisplayLocale(locale), WithType(firstType(holidayType, TypeSeason)))
}

// WinterTime returns the standard time start date for year in timezone, or
// (nil, nil) if timezone has no transition out of DST during year.
// PHP equivalent: CommonHolidays::winterTime.
func WinterTime(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	d, found, err := calculateDSTTransition(year, timezone, false)
	if err != nil || !found {
		return nil, err
	}
	return NewHoliday("winterTime", nil, d, WithDisplayLocale(locale), WithType(firstType(holidayType, TypeSeason)))
}

func calculateDSTTransition(year int, timezone string, summer bool) (time.Time, bool, error) {
	loc, err := loadLocation(timezone)
	if err != nil {
		return time.Time{}, false, err
	}
	start := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC).In(loc)
	end := time.Date(year, time.December, 31, 23, 59, 59, 0, time.UTC).In(loc)

	prevDST := start.IsDST()
	// Walk day by day in UTC (365/366 steps) and narrow to exact transition when IsDST flips.
	for cur := start; !cur.After(end); {
		next := cur.Add(24 * time.Hour)
		if next.After(end) {
			next = end
		}
		if next.IsDST() != prevDST {
			// Binary search to the second for the exact transition instant.
			lo, hi := cur, next
			for hi.Sub(lo) > time.Second {
				mid := lo.Add(hi.Sub(lo) / 2)
				if mid.IsDST() == prevDST {
					lo = mid
				} else {
					hi = mid
				}
			}
			newDST := hi.IsDST()
			if newDST == summer {
				utc := hi.UTC()
				return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, loc), true, nil
			}
			prevDST = newDST
		}
		if next.Equal(end) {
			break
		}
		cur = next
	}
	return time.Time{}, false, nil
}

// Christian holiday helpers (PHP equivalent: Yasumi\Provider\ChristianHolidays).

// CorpusChristi returns Corpus Christi (60 days after Western Easter, default [TypeOther]).
// PHP equivalent: ChristianHolidays::corpusChristi.
func CorpusChristi(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return easterOffsetHoliday("corpusChristi", year, 60, timezone, locale, firstType(holidayType, TypeOther))
}

// AllSaintsDay returns All Saints' Day (November 1).
// PHP equivalent: ChristianHolidays::allSaintsDay.
func AllSaintsDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("allSaintsDay", year, time.November, 1, timezone, locale, firstType(holidayType, TypeOfficial))
}

// AssumptionOfMary returns the Assumption of Mary (August 15).
// PHP equivalent: ChristianHolidays::assumptionOfMary.
func AssumptionOfMary(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("assumptionOfMary", year, time.August, 15, timezone, locale, firstType(holidayType, TypeOfficial))
}

// GoodFriday returns Good Friday (2 days before Western Easter).
// PHP equivalent: ChristianHolidays::goodFriday.
func GoodFriday(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return easterOffsetHoliday("goodFriday", year, -2, timezone, locale, firstType(holidayType, TypeOfficial))
}

// Epiphany returns Epiphany (January 6).
// PHP equivalent: ChristianHolidays::epiphany.
func Epiphany(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("epiphany", year, time.January, 6, timezone, locale, firstType(holidayType, TypeOfficial))
}

// StJosephsDay returns St. Joseph's Day (March 19).
// PHP equivalent: ChristianHolidays::stJosephsDay.
func StJosephsDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("stJosephsDay", year, time.March, 19, timezone, locale, firstType(holidayType, TypeOfficial))
}

// StGeorgesDay returns St. George's Day (April 23).
// PHP equivalent: ChristianHolidays::stGeorgesDay.
func StGeorgesDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("stGeorgesDay", year, time.April, 23, timezone, locale, firstType(holidayType, TypeOfficial))
}

// ReformationDay returns Reformation Day (October 31).
// PHP equivalent: ChristianHolidays::reformationDay.
func ReformationDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("reformationDay", year, time.October, 31, timezone, locale, firstType(holidayType, TypeOfficial))
}

// Easter returns Western Easter Sunday.
// PHP equivalent: ChristianHolidays::easter.
func Easter(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return easterOffsetHoliday("easter", year, 0, timezone, locale, firstType(holidayType, TypeOfficial))
}

// Pentecost returns Pentecost Sunday (49 days after Western Easter).
// PHP equivalent: ChristianHolidays::pentecost.
func Pentecost(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return easterOffsetHoliday("pentecost", year, 49, timezone, locale, firstType(holidayType, TypeOfficial))
}

// EasterMonday returns Easter Monday (1 day after Western Easter).
// PHP equivalent: ChristianHolidays::easterMonday.
func EasterMonday(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return easterOffsetHoliday("easterMonday", year, 1, timezone, locale, firstType(holidayType, TypeOfficial))
}

// AscensionDay returns Ascension Day (39 days after Western Easter).
// PHP equivalent: ChristianHolidays::ascensionDay.
func AscensionDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return easterOffsetHoliday("ascensionDay", year, 39, timezone, locale, firstType(holidayType, TypeOfficial))
}

// PentecostMonday returns Pentecost Monday / Whitmonday (50 days after Western Easter).
// PHP equivalent: ChristianHolidays::pentecostMonday.
func PentecostMonday(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return easterOffsetHoliday("pentecostMonday", year, 50, timezone, locale, firstType(holidayType, TypeOfficial))
}

// ChristmasEve returns Christmas Eve (December 24, default [TypeObservance]).
// PHP equivalent: ChristianHolidays::christmasEve.
func ChristmasEve(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("christmasEve", year, time.December, 24, timezone, locale, firstType(holidayType, TypeObservance))
}

// ChristmasDay returns Christmas Day (December 25).
// PHP equivalent: ChristianHolidays::christmasDay.
func ChristmasDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("christmasDay", year, time.December, 25, timezone, locale, firstType(holidayType, TypeOfficial))
}

// SecondChristmasDay returns Second Christmas Day / Boxing Day (December 26).
// PHP equivalent: ChristianHolidays::secondChristmasDay.
func SecondChristmasDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("secondChristmasDay", year, time.December, 26, timezone, locale, firstType(holidayType, TypeOfficial))
}

// AshWednesday returns Ash Wednesday (46 days before Western Easter).
// PHP equivalent: ChristianHolidays::ashWednesday.
func AshWednesday(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return easterOffsetHoliday("ashWednesday", year, -46, timezone, locale, firstType(holidayType, TypeOfficial))
}

// ImmaculateConception returns the Feast of the Immaculate Conception (December 8).
// PHP equivalent: ChristianHolidays::immaculateConception.
func ImmaculateConception(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("immaculateConception", year, time.December, 8, timezone, locale, firstType(holidayType, TypeOfficial))
}

// StStephensDay returns St. Stephen's Day (December 26).
// PHP equivalent: ChristianHolidays::stStephensDay.
func StStephensDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("stStephensDay", year, time.December, 26, timezone, locale, firstType(holidayType, TypeOfficial))
}

// MaundyThursday returns Maundy Thursday (3 days before Western Easter).
// PHP equivalent: ChristianHolidays::maundyThursday.
func MaundyThursday(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return easterOffsetHoliday("maundyThursday", year, -3, timezone, locale, firstType(holidayType, TypeOfficial))
}

// StJohnsDay returns St. John's Day (June 24).
// PHP equivalent: ChristianHolidays::stJohnsDay.
func StJohnsDay(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("stJohnsDay", year, time.June, 24, timezone, locale, firstType(holidayType, TypeOfficial))
}

// Annunciation returns the Feast of the Annunciation (March 25).
// PHP equivalent: ChristianHolidays::annunciation.
func Annunciation(year int, timezone, locale string, holidayType ...Type) (*Holiday, error) {
	return fixedHoliday("annunciation", year, time.March, 25, timezone, locale, firstType(holidayType, TypeOfficial))
}

func firstType(ts []Type, fallback Type) Type {
	if len(ts) > 0 && ts[0] != "" {
		return ts[0]
	}
	return fallback
}
