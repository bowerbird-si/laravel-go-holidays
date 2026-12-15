// Provenance: ported from azuyalabs/yasumi 2.13.0 (commit d2fa2136388e068b9501fb0a55ffcb11293af468), MIT License.

package holidays

import "time"

func init() {
	registerBuiltin(&ProviderDefinition{
		ID:       "NL",
		Name:     "Netherlands",
		Timezone: "Europe/Amsterdam",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_the_Netherlands",
			"https://nl.wikipedia.org/wiki/Feestdagen_in_Nederland",
		},
		Init: initNetherlands,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "LU",
		Name:     "Luxembourg",
		Timezone: "Europe/Luxembourg",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Luxembourg",
			"https://lb.wikipedia.org/wiki/Gesetzlech_Feierdeeg_zu_L%C3%ABtzebuerg",
		},
		Init: initLuxembourg,
	})
	for _, region := range []struct {
		id   string
		name string
		init ProviderInitializer
	}{
		{"FR", "France", initFrance},
		{"FR-67", "France/BasRhin", initFranceAlsaceMoselle},
		{"FR-68", "France/HautRhin", initFranceAlsaceMoselle},
		{"FR-57", "France/Moselle", initFranceAlsaceMoselle},
	} {
		registerBuiltin(&ProviderDefinition{
			ID:       region.id,
			Name:     region.name,
			Timezone: "Europe/Paris",
			Sources: []string{
				"https://en.wikipedia.org/wiki/Public_holidays_in_France",
				"https://fr.wikipedia.org/wiki/F%C3%AAtes_et_jours_f%C3%A9ri%C3%A9s_en_France",
			},
			Init: region.init,
		})
	}
}

type holidayFeast = func(int, string, string, ...Type) (*Holiday, error)

func feastWithType(feast holidayFeast, holidayType Type) holidayFeast {
	return func(year int, timezone, locale string, _ ...Type) (*Holiday, error) {
		return feast(year, timezone, locale, holidayType)
	}
}

func initNetherlands(p *Provider) error {
	if err := p.addCommonAndChristian(
		NewYearsDay,
		feastWithType(InternationalWorkersDay, TypeOther),
		feastWithType(ValentinesDay, TypeOther),
	); err != nil {
		return err
	}
	if p.year >= 1931 {
		if err := p.add(WorldAnimalDay(p.year, p.timezone, p.locale, TypeOther)); err != nil {
			return err
		}
	}
	if err := p.addCommonAndChristian(
		feastWithType(StMartinsDay, TypeObservance),
		feastWithType(FathersDay, TypeOther),
		feastWithType(MothersDay, TypeOther),
		Easter,
		EasterMonday,
		Pentecost,
		PentecostMonday,
		AscensionDay,
		feastWithType(GoodFriday, TypeObservance),
		feastWithType(AshWednesday, TypeObservance),
		feastWithType(Epiphany, TypeOther),
		ChristmasDay,
		SecondChristmasDay,
	); err != nil {
		return err
	}

	easter, err := CalculateEaster(p.year, p.timezone)
	if err != nil {
		return err
	}
	carnivalNames := map[string]string{"en": "Carnival", "nl": "Carnaval"}
	for day, key := range []string{"carnivalDay", "secondCarnivalDay", "thirdCarnivalDay"} {
		if err := p.addDate(key, carnivalNames, addDays(easter, day-49), TypeObservance); err != nil {
			return err
		}
	}
	if err := p.addFixed("stNicholasDay", map[string]string{
		"en": "St. Nicholas’ Day",
		"nl": "Sinterklaas",
	}, time.December, 5, TypeObservance); err != nil {
		return err
	}
	if err := p.addFixed("halloween", map[string]string{
		"en": "Halloween",
		"nl": "Halloween",
	}, time.October, 31, TypeObservance); err != nil {
		return err
	}
	princesDay, err := nthWeekdayOfMonth(p.year, time.September, time.Tuesday, 3, p.timezone)
	if err != nil {
		return err
	}
	if err := p.addDate("princesDay", map[string]string{
		"en": "Prince’s Day",
		"nl": "Prinsjesdag",
	}, princesDay, TypeOther); err != nil {
		return err
	}
	if err := addNetherlandsMonarchDay(p); err != nil {
		return err
	}
	if p.year >= 1947 {
		if err := p.addFixed("commemorationDay", map[string]string{
			"en": "Commemoration Day",
			"nl": "dodenherdenking",
		}, time.May, 4, TypeObservance); err != nil {
			return err
		}
		liberationType := TypeObservance
		if p.year%5 == 0 {
			liberationType = TypeOfficial
		}
		if err := p.addFixed("liberationDay", map[string]string{
			"en": "Liberation Day",
			"nl": "Bevrijdingsdag",
		}, time.May, 5, liberationType); err != nil {
			return err
		}
	}
	return addNetherlandsEquivalentDays(p)
}

func addNetherlandsMonarchDay(p *Provider) error {
	if p.year >= 2014 {
		date, err := dateIn(p.year, time.April, 27, p.timezone)
		if err != nil {
			return err
		}
		if date.Weekday() == time.Sunday {
			date = addDays(date, -1)
		}
		return p.addDate("kingsDay", map[string]string{"en": "Kings Day", "nl": "Koningsdag"}, date)
	}
	if p.year < 1891 {
		return nil
	}

	month, day := time.April, 30
	if p.year <= 1948 {
		month, day = time.August, 31
	}
	date, err := dateIn(p.year, month, day, p.timezone)
	if err != nil {
		return err
	}
	if date.Weekday() == time.Sunday {
		if p.year < 1980 {
			date = addDays(date, 1)
		} else {
			date = addDays(date, -1)
		}
	}
	return p.addDate("queensDay", map[string]string{"en": "Queen’s Day", "nl": "Koninginnedag"}, date)
}

func addNetherlandsEquivalentDays(p *Provider) error {
	var dayAfterAscension int
	switch p.year {
	case 2026:
		if err := p.addFixed("dayAfterNewYearsDay", nil, time.January, 2, TypeOther); err != nil {
			return err
		}
		dayAfterAscension = 15
	case 2027:
		dayAfterAscension = 7
	case 2028:
		if err := p.addFixed("dayAfterKingsDay", map[string]string{
			"en": "Day after Kings Day",
			"nl": "Dag na Koningsdag",
		}, time.April, 28, TypeOther); err != nil {
			return err
		}
		dayAfterAscension = 26
	default:
		return nil
	}
	return p.addFixed("dayAfterAscensionDay", map[string]string{
		"en": "Day after Ascension Day",
		"nl": "Dag na Hemelvaart",
	}, time.May, dayAfterAscension, TypeOther)
}

func initLuxembourg(p *Provider) error {
	if err := p.addCommonAndChristian(NewYearsDay, EasterMonday, InternationalWorkersDay); err != nil {
		return err
	}
	if p.year >= 2019 {
		if err := p.addFixed("europeDay", map[string]string{
			"en_US": "Europe day",
			"fr":    "La Journée de l’Europe",
		}, time.May, 9); err != nil {
			return err
		}
	}
	if err := p.addCommonAndChristian(AscensionDay, PentecostMonday); err != nil {
		return err
	}
	if err := p.addFixed("nationalDay", map[string]string{
		"en_US": "National day",
		"fr":    "La Fête nationale",
	}, time.June, 23); err != nil {
		return err
	}
	return p.addCommonAndChristian(AssumptionOfMary, AllSaintsDay, ChristmasDay, SecondChristmasDay)
}

func initFrance(p *Provider) error {
	if err := p.addCommonAndChristian(NewYearsDay); err != nil {
		return err
	}
	if p.year >= 1945 {
		if err := p.addCommonAndChristian(VictoryInEuropeDay); err != nil {
			return err
		}
	}
	if err := p.addCommonAndChristian(EasterMonday, InternationalWorkersDay, AscensionDay, AssumptionOfMary, AllSaintsDay); err != nil {
		return err
	}
	if p.year >= 1919 {
		if err := p.addCommonAndChristian(ArmisticeDay); err != nil {
			return err
		}
	}
	if err := p.addCommonAndChristian(ChristmasDay); err != nil {
		return err
	}
	if p.year >= 1790 {
		if err := p.addFixed("bastilleDay", map[string]string{
			"en": "Bastille Day",
			"fr": "La Fête nationale",
		}, time.July, 14); err != nil {
			return err
		}
	}
	pentecostMondayType := TypeOfficial
	if p.year >= 2004 {
		pentecostMondayType = TypeObservance
	}
	return p.add(PentecostMonday(p.year, p.timezone, p.locale, pentecostMondayType))
}

func initFranceAlsaceMoselle(p *Provider) error {
	if err := initFrance(p); err != nil {
		return err
	}
	return p.addCommonAndChristian(GoodFriday, StStephensDay)
}
