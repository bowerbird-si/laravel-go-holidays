// Provenance: ported from azuyalabs/yasumi 2.13.0 (commit d2fa2136388e068b9501fb0a55ffcb11293af468), MIT License.

package holidays

import "time"

func init() {
	registerBuiltin(&ProviderDefinition{
		ID:       "AU",
		Name:     "Australia",
		Timezone: "Australia/Melbourne",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Australia"},
		Init:     initAustralia,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "AU-ACT",
		Name:     "Australia/AustralianCapitalTerritory",
		Timezone: "Australia/Sydney",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Australia"},
		Init:     initAustraliaAustralianCapitalTerritory,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "AU-NSW",
		Name:     "Australia/NewSouthWales",
		Timezone: "Australia/Sydney",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Australia"},
		Init:     initAustraliaNewSouthWales,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "AU-NT",
		Name:     "Australia/NorthernTerritory",
		Timezone: "Australia/Darwin",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Australia"},
		Init:     initAustraliaNorthernTerritory,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "AU-QLD",
		Name:     "Australia/Queensland",
		Timezone: "Australia/Brisbane",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Australia"},
		Init:     initAustraliaQueensland,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "AU-QLD-BRI",
		Name:     "Australia/Queensland/Brisbane",
		Timezone: "Australia/Brisbane",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Australia"},
		Init:     initAustraliaQueenslandBrisbane,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "AU-SA",
		Name:     "Australia/SouthAustralia",
		Timezone: "Australia/Adelaide",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Australia"},
		Init:     initAustraliaSouthAustralia,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "AU-TAS",
		Name:     "Australia/Tasmania",
		Timezone: "Australia/Hobart",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Australia"},
		Init:     initAustraliaTasmania,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "AU-TAS-CN",
		Name:     "Australia/Tasmania/CentralNorth",
		Timezone: "Australia/Hobart",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Australia"},
		Init:     initAustraliaTasmaniaCentralNorth,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "AU-TAS-FI",
		Name:     "Australia/Tasmania/FlindersIsland",
		Timezone: "Australia/Hobart",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Australia"},
		Init:     initAustraliaTasmaniaFlindersIsland,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "AU-TAS-KI",
		Name:     "Australia/Tasmania/KingIsland",
		Timezone: "Australia/Hobart",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Australia"},
		Init:     initAustraliaTasmaniaKingIsland,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "AU-TAS-NE",
		Name:     "Australia/Tasmania/Northeast",
		Timezone: "Australia/Hobart",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Australia"},
		Init:     initAustraliaTasmaniaNortheast,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "AU-TAS-NW",
		Name:     "Australia/Tasmania/Northwest",
		Timezone: "Australia/Hobart",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Australia"},
		Init:     initAustraliaTasmaniaNorthwest,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "AU-TAS-NW-CH",
		Name:     "Australia/Tasmania/Northwest/CircularHead",
		Timezone: "Australia/Hobart",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Australia"},
		Init:     initAustraliaTasmaniaNorthwestCircularHead,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "AU-TAS-SOU",
		Name:     "Australia/Tasmania/South",
		Timezone: "Australia/Hobart",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Australia"},
		Init:     initAustraliaTasmaniaSouth,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "AU-TAS-SOU-SE",
		Name:     "Australia/Tasmania/South/Southeast",
		Timezone: "Australia/Hobart",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Australia"},
		Init:     initAustraliaTasmaniaSouthSoutheast,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "AU-VIC",
		Name:     "Australia/Victoria",
		Timezone: "Australia/Melbourne",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Australia"},
		Init:     initAustraliaVictoria,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "AU-WA",
		Name:     "Australia/WesternAustralia",
		Timezone: "Australia/Perth",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Australia"},
		Init:     initAustraliaWesternAustralia,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "NZ",
		Name:     "NewZealand",
		Timezone: "Pacific/Auckland",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_New_Zealand"},
		Init:     initNewZealand,
	})
}

func initAustralia(p *Provider) error {
	if err := addAustralianNewYearHolidays(p); err != nil {
		return err
	}
	if err := addRegionalFixedWithSubstitute(p, "australiaDay", map[string]string{"en": "Australia Day"}, time.January, 26, time.Monday, TypeOfficial); err != nil {
		return err
	}
	if err := addAustralianAnzacDay(p); err != nil {
		return err
	}
	if p.year == 2022 {
		if err := p.addFixed("nationalDayOfMourning", map[string]string{"en": "National Day of Mourning"}, time.September, 22); err != nil {
			return err
		}
	}
	if err := p.addCommonAndChristian(GoodFriday, EasterMonday); err != nil {
		return err
	}
	return addAustralianChristmasHolidays(p)
}

func addAustralianNewYearHolidays(p *Provider) error {
	if err := p.addFixed("newYearsDay", nil, time.January, 1); err != nil {
		return err
	}
	date := p.Holiday("newYearsDay").Date()
	if p.IsWeekendDay(date) {
		return p.addDate("newYearsHoliday", map[string]string{"en": "New Year’s Holiday"}, nextWeekday(date, time.Monday))
	}
	return nil
}

func addAustralianAnzacDay(p *Provider) error {
	if p.year < 1921 {
		return nil
	}
	if err := p.addFixed("anzacDay", nil, time.April, 25); err != nil {
		return err
	}
	easter, err := CalculateEaster(p.year, p.timezone)
	if err != nil {
		return err
	}
	easterMonday := addDays(easter, 1)
	if anzac := p.Holiday("anzacDay").Date(); anzac.Equal(easter) || anzac.Equal(easterMonday) {
		return p.addDate("easterTuesday", map[string]string{"en": "Easter Tuesday"}, addDays(easterMonday, 1))
	}
	return nil
}

func addAustralianAnzacDayMonday(p *Provider, includeSaturday bool) error {
	date, err := dateIn(p.year, time.April, 25, p.timezone)
	if err != nil {
		return err
	}
	if date.Weekday() == time.Sunday || (includeSaturday && date.Weekday() == time.Saturday) {
		return p.addDate("anzacDayMonday", map[string]string{"en": "ANZAC Day"}, nextWeekday(date, time.Monday))
	}
	return nil
}

func addAustralianChristmasHolidays(p *Provider) error {
	if err := p.addFixed("christmasDay", nil, time.December, 25); err != nil {
		return err
	}
	if err := p.addFixed("secondChristmasDay", nil, time.December, 26); err != nil {
		return err
	}
	christmas := p.Holiday("christmasDay").Date()
	boxing := p.Holiday("secondChristmasDay").Date()
	if p.IsWeekendDay(christmas) {
		if err := p.addDate("christmasHoliday", map[string]string{"en": "Christmas Holiday"}, addDays(christmas, 2)); err != nil {
			return err
		}
	}
	if p.IsWeekendDay(boxing) {
		return p.addDate("secondChristmasHoliday", map[string]string{"en": "Boxing Day Holiday"}, addDays(boxing, 2))
	}
	return nil
}

func addAustralianEasterSaturday(p *Provider) error {
	return addRegionalEasterOffset(p, "easterSaturday", map[string]string{"en": "Easter Saturday"}, -1)
}

func addAustralianEasterSunday(p *Provider) error {
	return addRegionalEasterOffset(p, "easter", map[string]string{"en": "Easter Sunday"}, 0)
}

func addAustralianMonarchsBirthdayOn(p *Provider, date time.Time) error {
	name := "Queen’s Birthday"
	if p.year >= 2023 {
		name = "King’s Birthday"
	}
	names := map[string]string{"en": name}
	if err := p.addDate("monarchsBirthday", names, date); err != nil {
		return err
	}
	return p.addDate("queensBirthday", names, date)
}

func addAustralianMonarchsBirthday(p *Provider, month time.Month, occurrence int) error {
	date, err := nthWeekdayOfMonth(p.year, month, time.Monday, occurrence, p.timezone)
	if err != nil {
		return err
	}
	return addAustralianMonarchsBirthdayOn(p, date)
}

func initAustraliaAustralianCapitalTerritory(p *Provider) error {
	if err := initAustralia(p); err != nil {
		return err
	}
	if err := addAustralianEasterSunday(p); err != nil {
		return err
	}
	if err := addAustralianEasterSaturday(p); err != nil {
		return err
	}
	if err := addAustralianMonarchsBirthday(p, time.June, 2); err != nil {
		return err
	}
	if err := addRegionalWeekday(p, "labourDay", nil, time.October, time.Monday, 1, 0); err != nil {
		return err
	}
	canberraOccurrence := 2
	if p.year < 2007 {
		canberraOccurrence = 3
	}
	if err := addRegionalWeekday(p, "canberraDay", map[string]string{"en": "Canberra Day"}, time.March, time.Monday, canberraOccurrence, 0); err != nil {
		return err
	}
	if p.year >= 2018 {
		date, err := dateIn(p.year, time.May, 27, p.timezone)
		if err != nil {
			return err
		}
		date = nextOrSameWeekday(date, time.Monday)
		if err := p.addDate("reconciliationDay", map[string]string{"en": "Reconciliation Day"}, date); err != nil {
			return err
		}
	}
	if p.year >= 2020 {
		return addAustralianAnzacDayMonday(p, true)
	}
	return nil
}

func initAustraliaNewSouthWales(p *Provider) error {
	if err := initAustralia(p); err != nil {
		return err
	}
	if err := p.add(Easter(p.year, p.timezone, p.locale)); err != nil {
		return err
	}
	if err := addAustralianEasterSaturday(p); err != nil {
		return err
	}
	if err := addAustralianMonarchsBirthday(p, time.June, 2); err != nil {
		return err
	}
	if err := addRegionalWeekday(p, "labourDay", nil, time.October, time.Monday, 1, 0); err != nil {
		return err
	}
	if err := addRegionalWeekday(p, "bankHoliday", map[string]string{"en": "Bank Holiday"}, time.August, time.Monday, 1, 0, TypeBank); err != nil {
		return err
	}
	if p.year >= 2026 && p.year <= 2027 {
		return addAustralianAnzacDayMonday(p, true)
	}
	return nil
}

func initAustraliaNorthernTerritory(p *Provider) error {
	if err := initAustralia(p); err != nil {
		return err
	}
	if err := addAustralianEasterSaturday(p); err != nil {
		return err
	}
	if err := addAustralianEasterSunday(p); err != nil {
		return err
	}
	if err := addAustralianAnzacDayMonday(p, false); err != nil {
		return err
	}
	if err := addAustralianMonarchsBirthday(p, time.June, 2); err != nil {
		return err
	}
	if err := addRegionalWeekday(p, "mayDay", map[string]string{"en": "May Day"}, time.May, time.Monday, 1, 0); err != nil {
		return err
	}
	return addRegionalWeekday(p, "picnicDay", map[string]string{"en": "Picnic Day"}, time.August, time.Monday, 1, 0)
}

func initAustraliaQueensland(p *Provider) error {
	if err := initAustralia(p); err != nil {
		return err
	}
	if err := addAustralianEasterSaturday(p); err != nil {
		return err
	}
	if p.year >= 2017 {
		if err := addAustralianEasterSunday(p); err != nil {
			return err
		}
	}

	birthdayMonth, birthdayOccurrence := time.October, 1
	labourMonth := time.May
	if p.year < 2012 || (p.year >= 2013 && p.year <= 2015) {
		birthdayMonth, birthdayOccurrence = time.June, 2
	}
	if p.year >= 2013 && p.year <= 2015 {
		labourMonth = time.October
	}
	if err := addAustralianMonarchsBirthday(p, birthdayMonth, birthdayOccurrence); err != nil {
		return err
	}
	return addRegionalWeekday(p, "labourDay", nil, labourMonth, time.Monday, 1, 0)
}

func initAustraliaQueenslandBrisbane(p *Provider) error {
	if err := initAustraliaQueensland(p); err != nil {
		return err
	}
	// The show is held on the Wednesday after the first Friday on or after August 5.
	date, err := dateIn(p.year, time.August, 5, p.timezone)
	if err != nil {
		return err
	}
	date = addDays(nextOrSameWeekday(date, time.Friday), 5)
	return p.addDate("peoplesDay", map[string]string{"en": "Ekka People’s Day"}, date)
}

func initAustraliaSouthAustralia(p *Provider) error {
	if err := initAustralia(p); err != nil {
		return err
	}
	if err := addAustralianEasterSaturday(p); err != nil {
		return err
	}
	if p.year >= 2024 {
		if err := addAustralianEasterSunday(p); err != nil {
			return err
		}
	}
	if err := addAustralianMonarchsBirthday(p, time.June, 2); err != nil {
		return err
	}
	if err := addRegionalWeekday(p, "labourDay", map[string]string{"en": "Labour Day"}, time.October, time.Monday, 1, 0); err != nil {
		return err
	}
	if p.year >= 1973 {
		month, occurrence := time.March, 2
		if p.year < 2006 {
			month, occurrence = time.May, 3
		}
		if err := addRegionalWeekday(p, "adelaideCup", map[string]string{"en": "Adelaide Cup"}, month, time.Monday, occurrence, 0); err != nil {
			return err
		}
	}
	for _, key := range []string{"christmasDay", "secondChristmasDay", "christmasHoliday", "secondChristmasHoliday"} {
		if err := p.RemoveHoliday(key); err != nil {
			return err
		}
	}
	return addSouthAustralianProclamationDay(p)
}

func addSouthAustralianProclamationDay(p *Provider) error {
	const key = "proclamationDay"
	names := map[string]string{"en": "Proclamation Day"}
	if err := p.addFixed("christmasDay", nil, time.December, 25); err != nil {
		return err
	}
	christmas := p.Holiday("christmasDay").Date()
	if p.year >= 2024 && christmas.Weekday() == time.Friday {
		return addRegionalFixedWithSubstitute(p, key, names, time.December, 26, time.Monday, TypeOfficial)
	}

	offset := 1
	christmasHolidayOffset := 0
	switch christmas.Weekday() {
	case time.Sunday:
		offset, christmasHolidayOffset = 2, 1
	case time.Friday:
		offset = 3
	case time.Saturday:
		offset, christmasHolidayOffset = 3, 2
	}
	if christmasHolidayOffset != 0 {
		if err := p.addDate("christmasHoliday", map[string]string{"en": "Christmas Holiday"}, addDays(christmas, christmasHolidayOffset)); err != nil {
			return err
		}
	}
	return p.addDate(key, names, addDays(christmas, offset))
}

func initAustraliaTasmania(p *Provider) error {
	if err := initAustralia(p); err != nil {
		return err
	}
	if err := addRegionalWeekday(p, "eightHourDay", map[string]string{"en": "Eight Hour Day"}, time.March, time.Monday, 2, 0); err != nil {
		return err
	}
	if err := addAustralianMonarchsBirthday(p, time.June, 2); err != nil {
		return err
	}
	return addRegionalWeekday(p, "recreationDay", map[string]string{"en": "Recreation Day"}, time.November, time.Monday, 1, 0)
}

func initAustraliaTasmaniaCentralNorth(p *Provider) error {
	if err := initAustraliaTasmania(p); err != nil {
		return err
	}
	date, err := dateIn(p.year, time.December, 2, p.timezone)
	if err != nil {
		return err
	}
	return p.addDate("devonportShow", map[string]string{"en": "Devonport Show"}, previousWeekday(date, time.Friday))
}

func initAustraliaTasmaniaFlindersIsland(p *Provider) error {
	if err := initAustraliaTasmania(p); err != nil {
		return err
	}
	return addRegionalWeekday(p, "flindersIslandShow", map[string]string{"en": "Flinders Island Show"}, time.October, time.Saturday, 3, -1)
}

func initAustraliaTasmaniaKingIsland(p *Provider) error {
	if err := initAustraliaTasmania(p); err != nil {
		return err
	}
	return addRegionalWeekday(p, "kingIslandShow", map[string]string{"en": "King Island Show"}, time.March, time.Tuesday, 1, 0)
}

func initAustraliaTasmaniaNortheast(p *Provider) error {
	if err := initAustraliaTasmania(p); err != nil {
		return err
	}
	return addRegionalWeekday(p, "launcestonShow", map[string]string{"en": "Royal Launceston Show"}, time.October, time.Saturday, 2, -2)
}

func initAustraliaTasmaniaNorthwest(p *Provider) error {
	if err := initAustraliaTasmania(p); err != nil {
		return err
	}
	return addRegionalWeekday(p, "burnieShow", map[string]string{"en": "Burnie Show"}, time.October, time.Saturday, 1, -1)
}

func initAustraliaTasmaniaNorthwestCircularHead(p *Provider) error {
	if err := initAustraliaTasmaniaNorthwest(p); err != nil {
		return err
	}
	return addRegionalWeekday(p, "agfest", map[string]string{"en": "AGFEST"}, time.May, time.Thursday, 1, 1)
}

func initAustraliaTasmaniaSouth(p *Provider) error {
	if err := initAustraliaTasmania(p); err != nil {
		return err
	}
	return addRegionalWeekday(p, "hobartShow", map[string]string{"en": "Royal Hobart Show"}, time.October, time.Saturday, 4, -2)
}

func initAustraliaTasmaniaSouthSoutheast(p *Provider) error {
	if err := initAustraliaTasmaniaSouth(p); err != nil {
		return err
	}
	if err := p.RemoveHoliday("recreationDay"); err != nil {
		return err
	}
	return addRegionalWeekday(p, "hobartRegatta", map[string]string{"en": "Royal Hobart Regatta"}, time.February, time.Monday, 2, 0)
}

func initAustraliaVictoria(p *Provider) error {
	if err := initAustralia(p); err != nil {
		return err
	}
	if err := addAustralianEasterSunday(p); err != nil {
		return err
	}
	if err := addAustralianEasterSaturday(p); err != nil {
		return err
	}
	if err := addRegionalWeekday(p, "labourDay", nil, time.March, time.Monday, 2, 0); err != nil {
		return err
	}
	if err := addAustralianMonarchsBirthday(p, time.June, 2); err != nil {
		return err
	}
	if err := addRegionalWeekday(p, "melbourneCup", map[string]string{"en": "Melbourne Cup"}, time.November, time.Tuesday, 1, 0); err != nil {
		return err
	}
	if match, ok := australianAFLGrandFinalDates[p.year]; ok {
		return p.addFixed("aflGrandFinalFriday", map[string]string{"en": "AFL Grand Final Friday"}, match.month, match.day)
	}
	return nil
}

func initAustraliaWesternAustralia(p *Provider) error {
	if err := initAustralia(p); err != nil {
		return err
	}
	if p.year >= 2022 {
		if err := addAustralianEasterSunday(p); err != nil {
			return err
		}
	}
	if err := addWesternAustralianMonarchsBirthday(p); err != nil {
		return err
	}
	if err := addRegionalWeekday(p, "labourDay", nil, time.March, time.Monday, 1, 0); err != nil {
		return err
	}
	if err := addRegionalWeekday(p, "westernAustraliaDay", map[string]string{"en": "Western Australia Day"}, time.June, time.Monday, 1, 0); err != nil {
		return err
	}
	if p.year >= 1972 {
		return addAustralianAnzacDayMonday(p, true)
	}
	return nil
}

func addWesternAustralianMonarchsBirthday(p *Provider) error {
	var date time.Time
	var err error
	switch p.year {
	case 2011:
		date, err = dateIn(p.year, time.October, 28, p.timezone)
	case 2012:
		date, err = dateIn(p.year, time.October, 1, p.timezone)
	case 2024:
		date, err = dateIn(p.year, time.September, 23, p.timezone)
	default:
		date, err = lastWeekdayOfMonth(p.year, time.September, time.Monday, p.timezone)
	}
	if err != nil {
		return err
	}
	return addAustralianMonarchsBirthdayOn(p, date)
}

func initNewZealand(p *Provider) error {
	if err := addNewZealandNewYearHolidays(p); err != nil {
		return err
	}
	if p.year >= 1974 {
		if err := addNewZealandObservedDate(p, "waitangiDay", time.February, 6); err != nil {
			return err
		}
	}
	if p.year >= 1921 {
		if err := addNewZealandObservedDate(p, "anzacDay", time.April, 25); err != nil {
			return err
		}
	}
	if p.year >= 1952 {
		if err := addRegionalWeekday(p, "queensBirthday", nil, time.June, time.Monday, 1, 0); err != nil {
			return err
		}
	}
	if matariki, ok := newZealandMatarikiDates[p.year]; ok {
		if err := p.addFixed("matariki", nil, matariki.month, matariki.day); err != nil {
			return err
		}
	}
	if p.year >= 1900 {
		weekday, occurrence := time.Monday, 4
		if p.year < 1910 {
			weekday, occurrence = time.Wednesday, 2
		}
		if err := addRegionalWeekday(p, "labourDay", nil, time.October, weekday, occurrence, 0); err != nil {
			return err
		}
	}
	if err := p.addCommonAndChristian(GoodFriday, EasterMonday); err != nil {
		return err
	}
	return addNewZealandChristmasHolidays(p)
}

func addNewZealandObservedDate(p *Provider, key string, month time.Month, day int) error {
	date, err := dateIn(p.year, month, day, p.timezone)
	if err != nil {
		return err
	}
	if p.year >= 2015 && !p.IsWorkingDay(date) {
		date = nextWeekday(date, time.Monday)
	}
	return p.addDate(key, nil, date)
}

func addNewZealandNewYearHolidays(p *Provider) error {
	first, err := dateIn(p.year, time.January, 1, p.timezone)
	if err != nil {
		return err
	}
	second := addDays(first, 1)
	switch first.Weekday() {
	case time.Sunday:
		first, second = addDays(first, 1), addDays(second, 1)
	case time.Friday:
		second = addDays(second, 2)
	case time.Saturday:
		first, second = addDays(first, 2), addDays(second, 2)
	}
	if err := p.addDate("newYearsDay", nil, first); err != nil {
		return err
	}
	return p.addDate("dayAfterNewYearsDay", nil, second)
}

func addNewZealandChristmasHolidays(p *Provider) error {
	christmas, err := dateIn(p.year, time.December, 25, p.timezone)
	if err != nil {
		return err
	}
	boxing := addDays(christmas, 1)
	if p.IsWeekendDay(christmas) {
		christmas = addDays(christmas, 2)
	}
	if p.IsWeekendDay(boxing) {
		boxing = addDays(boxing, 2)
	}
	if err := p.addDate("christmasDay", nil, christmas); err != nil {
		return err
	}
	return p.addDate("secondChristmasDay", nil, boxing)
}

var australianAFLGrandFinalDates = map[int]struct {
	month time.Month
	day   int
}{
	2015: {time.October, 2},
	2016: {time.September, 30},
	2017: {time.September, 29},
	2018: {time.September, 28},
	2019: {time.September, 27},
	2020: {time.September, 25},
	2021: {time.September, 24},
	2022: {time.September, 23},
	2023: {time.September, 29},
	2024: {time.September, 27},
	2025: {time.September, 26},
}

var newZealandMatarikiDates = map[int]struct {
	month time.Month
	day   int
}{
	2022: {time.June, 24},
	2023: {time.July, 14},
	2024: {time.June, 28},
	2025: {time.June, 20},
	2026: {time.July, 10},
	2027: {time.June, 25},
	2028: {time.July, 14},
	2029: {time.July, 6},
	2030: {time.June, 21},
	2031: {time.July, 11},
	2032: {time.July, 2},
	2033: {time.June, 24},
	2034: {time.July, 7},
	2035: {time.June, 29},
	2036: {time.July, 18},
	2037: {time.July, 10},
	2038: {time.June, 25},
	2039: {time.July, 15},
	2040: {time.July, 6},
	2041: {time.July, 19},
	2042: {time.July, 11},
	2043: {time.July, 3},
	2044: {time.June, 24},
	2045: {time.July, 7},
	2046: {time.June, 29},
	2047: {time.July, 19},
	2048: {time.July, 3},
	2049: {time.June, 25},
	2050: {time.July, 15},
	2051: {time.June, 30},
	2052: {time.June, 21},
}
