// Provenance: ported from azuyalabs/yasumi 2.13.0 (commit d2fa2136388e068b9501fb0a55ffcb11293af468), MIT License.

package holidays

import (
	"maps"
	"math"
	"strconv"
	"time"
)

func init() {
	registerBuiltin(&ProviderDefinition{
		ID: "JP", Name: "Japan", Timezone: "Asia/Tokyo",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Japan",
			"https://ja.wikipedia.org/wiki/%E5%9B%BD%E6%B0%91%E3%81%AE%E7%A5%9D%E6%97%A5",
		},
		Init: initJapan,
	})
	registerBuiltin(&ProviderDefinition{
		ID: "KR", Name: "SouthKorea", Timezone: "Asia/Seoul",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_South_Korea",
			"https://ko.wikipedia.org/wiki/%EB%8C%80%ED%95%9C%EB%AF%BC%EA%B5%AD%EC%9D%98_%EA%B3%B5%ED%9C%B4%EC%9D%BC",
			"https://english.visitkorea.or.kr/svc/contents/contentsView.do?vcontsId=140038",
		},
		Init: initSouthKorea, AddHook: addSouthKoreaHoliday,
	})
}

func initJapan(p *Provider) error {
	y := p.year
	if y < 1948 {
		return nil
	}
	if err := p.addCommonAndChristian(NewYearsDay); err != nil {
		return err
	}
	holidays := []struct {
		key, english, japanese string
		month                  time.Month
		day, fromYear          int
	}{
		{"nationalFoundationDay", "National Foundation Day", "建国記念の日", time.February, 11, 1966},
		{"showaDay", "Showa Day", "昭和の日", time.April, 29, 2007},
		{"constitutionMemorialDay", "Constitution Memorial Day", "憲法記念日", time.May, 3, 1948},
		{"childrensDay", "Children’s Day", "こどもの日", time.May, 5, 1948},
		{"cultureDay", "Culture Day", "文化の日", time.November, 3, 1948},
		{"laborThanksgivingDay", "Labor Thanksgiving Day", "勤労感謝の日", time.November, 23, 1948},
	}
	for _, h := range holidays {
		if y >= h.fromYear {
			if err := p.addFixed(h.key, map[string]string{"en": h.english, "ja": h.japanese}, h.month, h.day); err != nil {
				return err
			}
		}
	}
	if err := addJapanEmperorsBirthday(p); err != nil {
		return err
	}
	if y <= 2150 {
		names := map[string]string{"en": "Vernal Equinox Day", "ja": "春分の日"}
		day := japanEquinoxDay(y, 20.8357, 20.8431, 21.8510)
		if err := p.addFixed("vernalEquinoxDay", names, time.March, day); err != nil {
			return err
		}
	}
	if err := addJapanComingOfAgeDay(p); err != nil {
		return err
	}
	if y >= 1989 {
		month, day := time.April, 29
		if y >= 2007 {
			month, day = time.May, 4
		}
		if err := p.addFixed("greeneryDay", map[string]string{"en": "Greenery Day", "ja": "みどりの日"}, month, day); err != nil {
			return err
		}
	}
	if err := addJapanMarineDay(p); err != nil {
		return err
	}
	if y >= 2016 {
		day := 11
		switch y {
		case 2020:
			day = 10
		case 2021:
			day = 8
		}
		if err := p.addFixed("mountainDay", map[string]string{"en": "Mountain Day", "ja": "山の日"}, time.August, day); err != nil {
			return err
		}
	}
	if err := addJapanRespectForTheAgedDay(p); err != nil {
		return err
	}
	if err := addJapanSportsDay(p); err != nil {
		return err
	}
	if y <= 2150 {
		names := map[string]string{"en": "Autumnal Equinox Day", "ja": "秋分の日"}
		day := japanEquinoxDay(y, 23.2588, 23.2488, 24.2488)
		if err := p.addFixed("autumnalEquinoxDay", names, time.September, day); err != nil {
			return err
		}
	}
	if err := addJapanSubstituteHolidays(p); err != nil {
		return err
	}
	if y == 2019 {
		if err := p.addFixed("coronationDay", map[string]string{"en": "Coronation Day", "ja": "即位の日"}, time.May, 1); err != nil {
			return err
		}
		names := map[string]string{"en": "Enthronement Proclamation Ceremony", "ja": "即位礼正殿の儀"}
		if err := p.addFixed("enthronementProclamationCeremony", names, time.October, 22); err != nil {
			return err
		}
	}
	return addJapanBridgeHolidays(p)
}

func japanEquinoxDay(year int, through1979, through2099, through2150 float64) int {
	const gradient = 0.242194
	base, leapBase := through2099, 1980
	switch {
	case year <= 1979:
		base, leapBase = through1979, 1983
	case year > 2099:
		base = through2150
	}
	return int(math.Floor(base + gradient*float64(year-1980) - math.Floor(float64(year-leapBase)/4)))
}

func addJapanEmperorsBirthday(p *Provider) error {
	names := map[string]string{"en": "Emperor’s Birthday", "ja": "天皇誕生日"}
	switch {
	case p.year >= 2020:
		return p.addFixed("emperorsBirthday", names, time.February, 23)
	case p.year >= 1989 && p.year < 2019:
		return p.addFixed("emperorsBirthday", names, time.December, 23)
	case p.year >= 1949 && p.year <= 1988:
		return p.addFixed("emperorsBirthday", names, time.April, 29)
	default:
		return nil
	}
}

func addJapanComingOfAgeDay(p *Provider) error {
	names := map[string]string{"en": "Coming of Age Day", "ja": "成人の日"}
	if p.year >= 2000 {
		return addJapanMondayHoliday(p, "comingOfAgeDay", names, time.January, 2)
	}
	return p.addFixed("comingOfAgeDay", names, time.January, 15)
}

func addJapanMarineDay(p *Provider) error {
	names := map[string]string{"en": "Marine Day", "ja": "海の日"}
	switch {
	case p.year == 2020:
		return p.addFixed("marineDay", names, time.July, 23)
	case p.year == 2021:
		return p.addFixed("marineDay", names, time.July, 22)
	case p.year >= 2003:
		return addJapanMondayHoliday(p, "marineDay", names, time.July, 3)
	case p.year >= 1996:
		return p.addFixed("marineDay", names, time.July, 20)
	default:
		return nil
	}
}

func addJapanRespectForTheAgedDay(p *Provider) error {
	names := map[string]string{"en": "Respect for the Aged Day", "ja": "敬老の日"}
	switch {
	case p.year >= 2003:
		return addJapanMondayHoliday(p, "respectfortheAgedDay", names, time.September, 3)
	case p.year >= 1966:
		return p.addFixed("respectfortheAgedDay", names, time.September, 15)
	default:
		return nil
	}
}

func addJapanSportsDay(p *Provider) error {
	names := map[string]string{"en": "Health And Sports Day", "ja": "体育の日"}
	if p.year >= 2020 {
		names = map[string]string{"en": "Sports Day", "ja": "スポーツの日"}
	}
	switch {
	case p.year == 2020:
		return p.addFixed("sportsDay", names, time.July, 24)
	case p.year == 2021:
		return p.addFixed("sportsDay", names, time.July, 23)
	case p.year >= 2000:
		return addJapanMondayHoliday(p, "sportsDay", names, time.October, 2)
	case p.year >= 1966:
		return p.addFixed("sportsDay", names, time.October, 10)
	default:
		return nil
	}
}

func addJapanMondayHoliday(p *Provider, key string, names map[string]string, month time.Month, n int) error {
	date, err := nthWeekdayOfMonth(p.year, month, time.Monday, n, p.timezone)
	if err != nil {
		return err
	}
	return p.addDate(key, names, date)
}

func addJapanSubstituteHolidays(p *Provider) error {
	holidays := p.Holidays()
	dates := make(map[string]bool, len(holidays))
	for _, holiday := range holidays {
		dates[holiday.String()] = true
	}
	for _, holiday := range holidays {
		if holiday.Date().Weekday() != time.Sunday || holiday.String() < "1973-04-12" {
			continue
		}
		date := addDays(holiday.Date(), 1)
		if p.year >= 2007 {
			for dates[date.Format(time.DateOnly)] {
				date = addDays(date, 1)
			}
		} else if dates[date.Format(time.DateOnly)] {
			continue
		}
		if err := p.addSub(holiday, nil, date); err != nil {
			return err
		}
	}
	return nil
}

func addJapanBridgeHolidays(p *Provider) error {
	if p.year < 1986 {
		return nil
	}
	holidays := p.Holidays()
	counter := 1
	for i := 1; i < len(holidays); i++ {
		bridge := addDays(holidays[i-1].Date(), 1)
		if !addDays(bridge, 1).Equal(holidays[i].Date()) {
			continue
		}
		if p.year < 2007 && bridge.Weekday() == time.Sunday {
			continue
		}
		names := map[string]string{"en": "Bridge Public holiday", "ja": "国民の休日"}
		if err := p.addDate("bridgeDay"+strconv.Itoa(counter), names, bridge); err != nil {
			return err
		}
		counter++
	}
	return nil
}

func initSouthKorea(p *Provider) error {
	y := p.year
	if y < 1949 {
		return nil
	}
	arborMonth, arborDay := time.April, 5
	if y == 1960 {
		arborMonth, arborDay = time.March, 21
	}
	// The order follows HOLIDAY_NAMES, which also breaks ties on shared dates.
	rules := []struct {
		key      string
		month    time.Month
		day      int
		lunarKey string
		skip     bool
	}{
		{"newYearsDay", time.January, 1, "", false},
		{"dayAfterNewYearsDay", time.January, 2, "", y > 1998},
		{"twoDaysLaterNewYearsDay", time.January, 3, "", y > 1989},
		{"seollal", 0, 0, "seollal", false},
		{"dayBeforeSeollal", 0, -1, "seollal", y < 1989},
		{"dayAfterSeollal", 0, 1, "seollal", y < 1989},
		{"independenceMovementDay", time.March, 1, "", false},
		{"arborDay", arborMonth, arborDay, "", y >= 2006},
		{"buddhasBirthday", 0, 0, "buddhasBirthday", false},
		{"labourDay", time.May, 1, "", y < 2026},
		{"childrensDay", time.May, 5, "", y < 1975},
		{"memorialDay", time.June, 6, "", y < 1956},
		{"constitutionDay", time.July, 17, "", y >= 2008 && y < 2026},
		{"liberationDay", time.August, 15, "", false},
		{"chuseok", 0, 0, "chuseok", false},
		{"dayBeforeChuseok", 0, -1, "chuseok", y < 1989},
		{"dayAfterChuseok", 0, 1, "chuseok", y < 1986},
		{"armedForcesDay", time.October, 1, "", y < 1976 || y > 1990},
		{"nationalFoundationDay", time.October, 3, "", false},
		{"hangulDay", time.October, 9, "", y > 1990 && y < 2013},
		{"unitedNationsDay", time.October, 24, "", y < 1950 || y > 1975},
		{"christmasDay", time.December, 25, "", false},
	}
	for _, rule := range rules {
		if rule.skip {
			continue
		}
		names := southKoreaTranslations(rule.key, y)
		if rule.lunarKey == "" {
			if err := p.addFixed(rule.key, names, rule.month, rule.day); err != nil {
				return err
			}
			continue
		}
		lunarDate, ok := southKoreaLunarHoliday[rule.lunarKey][y]
		if !ok {
			continue
		}
		date, err := parseYMD(lunarDate, p.timezone)
		if err != nil {
			return err
		}
		if err := p.addDate(rule.key, names, addDays(date, rule.day)); err != nil {
			return err
		}
	}
	return addSouthKoreaSubstitutes(p)
}

func southKoreaTranslations(key string, year int) map[string]string {
	names := southKoreaHolidayNames[key]
	var koreanName string
	switch {
	case key == "seollal" && year >= 1985 && year <= 1988:
		koreanName = "민속의 날"
	case key == "arborDay" && year == 1960:
		koreanName = "사방의 날"
	case key == "buddhasBirthday" && year < 2018:
		koreanName = "석가탄신일"
	}
	if koreanName == "" {
		return names
	}
	override := maps.Clone(names)
	override["ko"] = koreanName
	return override
}

func addSouthKoreaHoliday(p *Provider, h *Holiday) error {
	// PHP builds the holiday with the provider's translations before adding it.
	if h != nil {
		p.addHolidayRaw(h)
	}
	return nil
}

type southKoreaHistoricalSubstitute struct {
	key   string
	month time.Month
	day   int
}

var southKoreaHistoricalSubstitutes = map[int][]southKoreaHistoricalSubstitute{
	1959: {{"arborDay", time.April, 6}},
	1960: {
		{"constitutionDay", time.July, 18},
		{"hangulDay", time.October, 10},
		{"christmasDay", time.December, 26},
	},
	1989: {{"armedForcesDay", time.October, 2}},
	2014: {{"dayBeforeChuseok", time.September, 10}},
	2015: {{"chuseok", time.September, 29}},
	2016: {{"dayBeforeSeollal", time.February, 10}},
	2017: {
		{"dayAfterSeollal", time.January, 30},
		{"dayBeforeChuseok", time.October, 6},
	},
	2018: {
		{"childrensDay", time.May, 7},
		{"dayBeforeChuseok", time.September, 26},
	},
	2019: {{"childrensDay", time.May, 6}},
	2020: {{"dayAfterSeollal", time.January, 27}},
	2021: {
		{"liberationDay", time.August, 16},
		{"nationalFoundationDay", time.October, 4},
		{"hangulDay", time.October, 11},
	},
	2022: {
		{"dayAfterChuseok", time.September, 12},
		{"hangulDay", time.October, 10},
	},
}

func addSouthKoreaSubstitutes(p *Provider) error {
	if p.year < 2023 {
		for _, record := range southKoreaHistoricalSubstitutes[p.year] {
			original := p.Holiday(record.key)
			if original == nil {
				continue
			}
			date, err := dateIn(p.year, record.month, record.day, p.timezone)
			if err != nil {
				return err
			}
			if err := p.addSub(original, nil, date, original.Type()); err != nil {
				return err
			}
		}
		return nil
	}

	holidays := p.Holidays()
	for len(holidays) > 0 {
		day := holidays[0].String()
		end := 1
		for end < len(holidays) && holidays[end].String() == day {
			end++
		}
		originals := holidays[:end]
		holidays = holidays[end:]
		weekend := p.IsWeekendDay(originals[0].Date())
		if !weekend {
			// On a weekday, the last holiday retains the shared date.
			originals = originals[:len(originals)-1]
		}
		for _, original := range originals {
			saturday, eligible := southKoreaSubstitutePolicy(original.Key(), p.year)
			if !eligible || (weekend && original.Date().Weekday() == time.Saturday && !saturday) {
				continue
			}
			date := addDays(original.Date(), 1)
			for !p.IsWorkingDay(date) {
				date = addDays(date, 1)
			}
			if err := p.addSub(original, nil, date, original.Type()); err != nil {
				return err
			}
		}
	}
	return nil
}

func southKoreaSubstitutePolicy(key string, year int) (saturday, eligible bool) {
	switch key {
	case "dayBeforeSeollal", "seollal", "dayAfterSeollal", "dayBeforeChuseok", "chuseok", "dayAfterChuseok":
		return false, true
	case "childrensDay", "independenceMovementDay", "liberationDay", "nationalFoundationDay",
		"hangulDay", "buddhasBirthday", "christmasDay":
		return true, true
	case "labourDay", "constitutionDay":
		return year > 2025, year > 2025
	default:
		return false, false
	}
}
