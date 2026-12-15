// Provenance: ported from azuyalabs/yasumi 2.13.0 (commit d2fa2136388e068b9501fb0a55ffcb11293af468), MIT License.

package holidays

import "time"

func init() {
	registerBuiltin(&ProviderDefinition{
		ID:       "IE",
		Name:     "Ireland",
		Timezone: "Europe/Dublin",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Ireland",
			"https://www.irishstatutebook.ie/eli/1997/act/20/schedule/2/enacted/en/html",
			"https://www.irishstatutebook.ie/eli/2022/si/50/made/en/html",
		},
		Init: initIreland,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "GB",
		Name:     "UnitedKingdom",
		Timezone: "Europe/London",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_the_United_Kingdom",
			"https://bank-holidays.uk/history-of-bank-holidays/",
		},
		Init: initUnitedKingdom,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "GB-ENG",
		Name:     "UnitedKingdom/England",
		Timezone: "Europe/London",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_the_United_Kingdom",
			"https://bank-holidays.uk/history-of-bank-holidays/",
		},
		Init: initUnitedKingdomEngland,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "GB-NIR",
		Name:     "UnitedKingdom/NorthernIreland",
		Timezone: "Europe/London",
		Sources:  []string{"https://nextbankholidays.co.uk/guides/battle-of-the-boyne/"},
		Init:     initUnitedKingdomNorthernIreland,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "GB-SCT",
		Name:     "UnitedKingdom/Scotland",
		Timezone: "Europe/London",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_and_bank_holidays_in_Scotland",
			"https://bank-holidays.uk/history-of-bank-holidays/",
		},
		Init: initUnitedKingdomScotland,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "GB-WLS",
		Name:     "UnitedKingdom/Wales",
		Timezone: "Europe/London",
		Sources:  []string{"https://en.wikipedia.org/wiki/Holidays_in_Wales"},
		Init:     initUnitedKingdomWales,
	})
}

func initUnitedKingdom(p *Provider) error {
	return initUnitedKingdomCalendar(p, false)
}

func initUnitedKingdomCalendar(p *Provider, scotland bool) error {
	if err := addUKNewYearsDay(p); err != nil {
		return err
	}
	if err := addUKMayDay(p); err != nil {
		return err
	}
	if err := addUKSpringBankHoliday(p); err != nil {
		return err
	}
	if err := addUKSummerBankHoliday(p, scotland); err != nil {
		return err
	}

	christmasType := TypeOfficial
	if scotland {
		christmasType = TypeBank
	}
	if err := p.add(GoodFriday(p.year, p.timezone, p.locale, christmasType)); err != nil {
		return err
	}
	if err := addUKChristmasHolidays(p, christmasType); err != nil {
		return err
	}

	if p.year == 2022 {
		if err := p.addFixed("platinumJubileeBankHoliday", map[string]string{"en": "Platinum Jubilee Bank Holiday"}, time.June, 3, TypeBank); err != nil {
			return err
		}
	}
	if err := addRegionalEasterOffset(p, "motheringSunday", map[string]string{"en": "Mothering Sunday"}, -21, TypeOther); err != nil {
		return err
	}
	switch p.year {
	case 2022:
		return p.addFixed("queenElizabethFuneralBankHoliday", map[string]string{"en": "Queen Elizabeth II’s State Funeral Bank Holiday"}, time.September, 19, TypeBank)
	case 2023:
		return p.addFixed("kingCharlesCoronationBankHoliday", map[string]string{"en": "King Charles III’s Coronation Bank Holiday"}, time.May, 8, TypeBank)
	}
	return nil
}

func addUKNewYearsDay(p *Provider) error {
	if p.year < 1871 {
		return nil
	}
	date, err := dateIn(p.year, time.January, 1, p.timezone)
	if err != nil {
		return err
	}
	if p.IsWeekendDay(date) {
		date = nextWeekday(date, time.Monday)
	}
	return p.addDate("newYearsDay", nil, date, ukNewYearType(p.year))
}

func ukNewYearType(year int) Type {
	if year < 1974 {
		return TypeObservance
	}
	return TypeBank
}

func addUKMayDay(p *Provider) error {
	const key = "mayDayBankHoliday"
	names := map[string]string{"en": "May Day Bank Holiday"}
	switch {
	case p.year < 1978:
		return nil
	case p.year == 1995 || p.year == 2020:
		return p.addFixed(key, names, time.May, 8, TypeBank)
	default:
		return addRegionalWeekday(p, key, names, time.May, time.Monday, 1, 0, TypeBank)
	}
}

func addUKSpringBankHoliday(p *Provider) error {
	const key = "springBankHoliday"
	names := map[string]string{"en": "Spring Bank Holiday"}
	switch {
	case p.year < 1965:
		return nil
	case p.year == 2002 || p.year == 2012:
		return p.addFixed(key, names, time.June, 4, TypeBank)
	case p.year == 2022:
		return p.addFixed(key, names, time.June, 2, TypeBank)
	default:
		date, err := lastWeekdayOfMonth(p.year, time.May, time.Monday, p.timezone)
		if err != nil {
			return err
		}
		return p.addDate(key, names, date, TypeBank)
	}
}

func addUKSummerBankHoliday(p *Provider, scotland bool) error {
	const key = "summerBankHoliday"
	names := map[string]string{"en": "Summer Bank Holiday"}
	switch {
	case p.year < 1871:
		return nil
	case scotland || p.year < 1965:
		return addRegionalWeekday(p, key, map[string]string{"en": "August Bank Holiday"}, time.August, time.Monday, 1, 0, TypeBank)
	case p.year == 1968 || p.year == 1969:
		return addRegionalWeekday(p, key, names, time.September, time.Monday, 1, 0, TypeBank)
	default:
		date, err := lastWeekdayOfMonth(p.year, time.August, time.Monday, p.timezone)
		if err != nil {
			return err
		}
		return p.addDate(key, names, date, TypeBank)
	}
}

func addUKChristmasHolidays(p *Provider, christmasType Type) error {
	if err := p.add(ChristmasDay(p.year, p.timezone, p.locale, christmasType)); err != nil {
		return err
	}
	if err := p.add(SecondChristmasDay(p.year, p.timezone, p.locale, TypeBank)); err != nil {
		return err
	}
	return addUKTwoDaySubstitutes(p, "christmasDay", "secondChristmasDay", TypeBank)
}

func addUKTwoDaySubstitutes(p *Provider, firstKey, secondKey string, holidayType Type) error {
	for _, key := range []string{firstKey, secondKey} {
		h := p.Holiday(key)
		if p.IsWeekendDay(h.Date()) {
			if err := p.addSub(h, nil, addDays(h.Date(), 2), holidayType); err != nil {
				return err
			}
		}
	}
	return nil
}

func initUnitedKingdomEngland(p *Provider) error {
	if err := initUnitedKingdom(p); err != nil {
		return err
	}
	return p.add(EasterMonday(p.year, p.timezone, p.locale, TypeBank))
}

func initUnitedKingdomWales(p *Provider) error {
	return initUnitedKingdomEngland(p)
}

func initUnitedKingdomNorthernIreland(p *Provider) error {
	if err := initUnitedKingdomEngland(p); err != nil {
		return err
	}
	if err := addNorthernIrishStPatricksDay(p); err != nil {
		return err
	}
	if p.year < 1926 {
		return nil
	}
	return addRegionalFixedWithSubstitute(p, "battleOfTheBoyne", map[string]string{"en": "Battle of the Boyne"}, time.July, 12, time.Monday, TypeBank)
}

func addNorthernIrishStPatricksDay(p *Provider) error {
	if p.year < 1971 {
		return nil
	}
	return addRegionalFixedWithSubstitute(p, "stPatricksDay", map[string]string{"en": "St. Patrick’s Day"}, time.March, 17, time.Monday, TypeBank)
}

func initUnitedKingdomScotland(p *Provider) error {
	if err := initUnitedKingdomCalendar(p, true); err != nil {
		return err
	}
	if p.year >= 1871 {
		holidayType := ukNewYearType(p.year)
		if err := p.add(NewYearsDay(p.year, p.timezone, p.locale, holidayType)); err != nil {
			return err
		}
		if err := p.addFixed("secondNewYearsDay", nil, time.January, 2, holidayType); err != nil {
			return err
		}
		if err := addUKTwoDaySubstitutes(p, "newYearsDay", "secondNewYearsDay", holidayType); err != nil {
			return err
		}
	}
	if p.year < 2007 {
		return nil
	}
	return addRegionalFixedWithSubstitute(p, "stAndrewsDay", nil, time.November, 30, time.Monday, TypeBank)
}

func initIreland(p *Provider) error {
	if p.year >= 1974 {
		if err := addRegionalFixedWithSubstitute(p, "newYearsDay", nil, time.January, 1, time.Monday, TypeOfficial); err != nil {
			return err
		}
	}
	if p.year >= 2023 {
		if err := addIrishStBrigidsDay(p); err != nil {
			return err
		}
	}
	if err := p.add(GoodFriday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.add(Easter(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.add(EasterMonday(p.year, p.timezone, p.locale)); err != nil {
		return err
	}
	if err := p.add(Pentecost(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if p.year <= 1973 {
		if err := p.add(PentecostMonday(p.year, p.timezone, p.locale)); err != nil {
			return err
		}
	}
	if err := addRegionalFixedWithSubstitute(p, "christmasDay", map[string]string{"en": "Christmas Day", "ga": "Lá Nollag"}, time.December, 25, time.Tuesday, TypeOfficial); err != nil {
		return err
	}
	if err := addRegionalFixedWithSubstitute(p, "stStephensDay", nil, time.December, 26, time.Monday, TypeOfficial); err != nil {
		return err
	}
	if p.year >= 1903 {
		if err := addRegionalFixedWithSubstitute(p, "stPatricksDay", map[string]string{"en": "St. Patrick’s Day", "ga": "Lá Fhéile Pádraig"}, time.March, 17, time.Monday, TypeOfficial); err != nil {
			return err
		}
	}
	if p.year >= 1994 {
		if err := addRegionalWeekday(p, "mayDay", map[string]string{"en": "May Day", "ga": "Lá Bealtaine"}, time.May, time.Monday, 1, 0); err != nil {
			return err
		}
	}
	if p.year >= 1974 {
		if err := addRegionalWeekday(p, "juneHoliday", map[string]string{"en": "June Holiday", "ga": "Lá Saoire i mí an Mheithimh"}, time.June, time.Monday, 1, 0); err != nil {
			return err
		}
	}
	if err := addRegionalWeekday(p, "augustHoliday", map[string]string{"en": "August Holiday", "ga": "Lá Saoire i mí Lúnasa"}, time.August, time.Monday, 1, 0); err != nil {
		return err
	}
	if p.year >= 1977 {
		date, err := lastWeekdayOfMonth(p.year, time.October, time.Monday, p.timezone)
		if err != nil {
			return err
		}
		return p.addDate("octoberHoliday", map[string]string{"en": "October Holiday", "ga": "Lá Saoire i mí Dheireadh Fómhair"}, date)
	}
	return nil
}

func addIrishStBrigidsDay(p *Provider) error {
	date, err := dateIn(p.year, time.February, 1, p.timezone)
	if err != nil {
		return err
	}
	if date.Weekday() != time.Friday {
		date = nextOrSameWeekday(date, time.Monday)
	}
	return p.addDate("stBrigidsDay", map[string]string{"en": "Saint Brigid’s Day", "ga": "Lá Fhéile Bríde"}, date)
}

func addRegionalFixedWithSubstitute(p *Provider, key string, names map[string]string, month time.Month, day int, weekday time.Weekday, holidayType Type) error {
	if err := p.addFixed(key, names, month, day, holidayType); err != nil {
		return err
	}
	h := p.Holiday(key)
	if p.IsWeekendDay(h.Date()) {
		return p.addSub(h, nil, nextWeekday(h.Date(), weekday), holidayType)
	}
	return nil
}

func addRegionalWeekday(p *Provider, key string, names map[string]string, month time.Month, weekday time.Weekday, occurrence, offset int, holidayType ...Type) error {
	date, err := nthWeekdayOfMonth(p.year, month, weekday, occurrence, p.timezone)
	if err != nil {
		return err
	}
	if offset != 0 {
		date = addDays(date, offset)
	}
	return p.addDate(key, names, date, holidayType...)
}

func addRegionalEasterOffset(p *Provider, key string, names map[string]string, offset int, holidayType ...Type) error {
	date, err := CalculateEaster(p.year, p.timezone)
	if err != nil {
		return err
	}
	if offset != 0 {
		date = addDays(date, offset)
	}
	return p.addDate(key, names, date, holidayType...)
}
