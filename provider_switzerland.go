// Provenance: ported from azuyalabs/yasumi 2.13.0 (commit d2fa2136388e068b9501fb0a55ffcb11293af468), MIT License.

package holidays

import (
	"slices"
	"time"
)

func init() {
	newYearChristmasAscension := []holidayFeast{NewYearsDay, ChristmasDay, AscensionDay}
	easterAndPentecostMondays := []holidayFeast{EasterMonday, PentecostMonday}
	catholicFeasts := []holidayFeast{CorpusChristi, AssumptionOfMary, AllSaintsDay, ImmaculateConception}

	// Keep the feast lists in upstream insertion order for holidays on the same date.
	withGoodFriday := slices.Concat([]holidayFeast{GoodFriday}, newYearChristmasAscension)
	withGoodFridayAndMondays := slices.Concat(withGoodFriday, easterAndPentecostMondays)
	withStStephensDay := slices.Concat([]holidayFeast{GoodFriday, StStephensDay}, newYearChristmasAscension, easterAndPentecostMondays)
	withWorkersDay := slices.Concat([]holidayFeast{GoodFriday, InternationalWorkersDay, StStephensDay}, newYearChristmasAscension, easterAndPentecostMondays)
	withCatholicFeasts := slices.Concat([]holidayFeast{GoodFriday}, catholicFeasts, []holidayFeast{StStephensDay}, newYearChristmasAscension, easterAndPentecostMondays)
	withAllSaintsDay := slices.Concat([]holidayFeast{GoodFriday, AllSaintsDay, StStephensDay}, newYearChristmasAscension, easterAndPentecostMondays)

	for _, region := range []struct {
		id         string
		name       string
		feasts     []holidayFeast
		additional []ProviderInitializer
	}{
		{id: "CH", name: "Switzerland"},
		{id: "CH-AG", name: "Switzerland/Aargau", feasts: withGoodFriday},
		{id: "CH-AR", name: "Switzerland/AppenzellAusserrhoden", feasts: withStStephensDay},
		{id: "CH-AI", name: "Switzerland/AppenzellInnerrhoden", feasts: withCatholicFeasts},
		{id: "CH-BL", name: "Switzerland/BaselLandschaft", feasts: withWorkersDay},
		{id: "CH-BS", name: "Switzerland/BaselStadt", feasts: withWorkersDay},
		{
			id: "CH-BE", name: "Switzerland/Bern",
			feasts:     withStStephensDay,
			additional: []ProviderInitializer{addSwissBerchtoldsTag},
		},
		{
			id: "CH-FR", name: "Switzerland/Fribourg",
			feasts:     slices.Concat(withGoodFriday, catholicFeasts, easterAndPentecostMondays),
			additional: []ProviderInitializer{addSwissBerchtoldsTag, addSwissDecember26th},
		},
		{
			id: "CH-GE", name: "Switzerland/Geneva",
			feasts:     withGoodFridayAndMondays,
			additional: []ProviderInitializer{addSwissGenevaFeasts},
		},
		{
			id: "CH-GL", name: "Switzerland/Glarus",
			feasts:     withAllSaintsDay,
			additional: []ProviderInitializer{addSwissBerchtoldsTag, addSwissNafelserFahrt},
		},
		{id: "CH-GR", name: "Switzerland/Grisons", feasts: withStStephensDay},
		{
			id: "CH-JU", name: "Switzerland/Jura",
			feasts: slices.Concat(
				[]holidayFeast{GoodFriday, InternationalWorkersDay, CorpusChristi, AssumptionOfMary, AllSaintsDay},
				newYearChristmasAscension,
				[]holidayFeast{Easter, EasterMonday, Pentecost, PentecostMonday},
			),
			additional: []ProviderInitializer{addSwissBerchtoldsTag, addSwissPlebisciteJurassien, addSwissBettagsMontag},
		},
		{
			id: "CH-LU", name: "Switzerland/Lucerne",
			feasts:     withCatholicFeasts,
			additional: []ProviderInitializer{addSwissBerchtoldsTag},
		},
		{
			id: "CH-NE", name: "Switzerland/Neuchatel",
			feasts:     []holidayFeast{GoodFriday, InternationalWorkersDay, AscensionDay, EasterMonday, PentecostMonday},
			additional: []ProviderInitializer{addSwissBettagsMontag, addSwissNeuchatelFeasts},
		},
		{
			id: "CH-NW", name: "Switzerland/Nidwalden",
			feasts: slices.Concat([]holidayFeast{StJosephsDay}, withCatholicFeasts),
		},
		{
			id: "CH-OW", name: "Switzerland/Obwalden",
			feasts:     withCatholicFeasts,
			additional: []ProviderInitializer{addSwissBerchtoldsTag, addSwissBruderKlausenFest},
		},
		{
			id: "CH-SH", name: "Switzerland/Schaffhausen",
			feasts:     withWorkersDay,
			additional: []ProviderInitializer{addSwissBerchtoldsTag},
		},
		{
			id: "CH-SZ", name: "Switzerland/Schwyz",
			feasts: slices.Concat([]holidayFeast{Epiphany, StJosephsDay}, withCatholicFeasts),
		},
		{
			id: "CH-SO", name: "Switzerland/Solothurn",
			feasts:     withGoodFriday,
			additional: []ProviderInitializer{addSwissBerchtoldsTag},
		},
		{id: "CH-SG", name: "Switzerland/StGallen", feasts: withAllSaintsDay},
		{
			id: "CH-TG", name: "Switzerland/Thurgau",
			feasts:     withWorkersDay,
			additional: []ProviderInitializer{addSwissBerchtoldsTag},
		},
		{
			id: "CH-TI", name: "Switzerland/Ticino",
			feasts: slices.Concat(
				catholicFeasts, []holidayFeast{StStephensDay}, newYearChristmasAscension, easterAndPentecostMondays,
				[]holidayFeast{Epiphany, StJosephsDay, InternationalWorkersDay},
			),
			additional: []ProviderInitializer{addSwissStPeterPaul},
		},
		{
			id: "CH-UR", name: "Switzerland/Uri",
			feasts: slices.Concat(withCatholicFeasts, []holidayFeast{StJosephsDay, Epiphany}),
		},
		{
			id: "CH-VS", name: "Switzerland/Valais",
			feasts: slices.Concat(catholicFeasts, []holidayFeast{StJosephsDay}, newYearChristmasAscension),
		},
		{
			id: "CH-VD", name: "Switzerland/Vaud",
			feasts:     withGoodFridayAndMondays,
			additional: []ProviderInitializer{addSwissBerchtoldsTag, addSwissBettagsMontag},
		},
		{
			id: "CH-ZG", name: "Switzerland/Zug",
			feasts:     withCatholicFeasts,
			additional: []ProviderInitializer{addSwissBerchtoldsTag},
		},
		{id: "CH-ZH", name: "Switzerland/Zurich", feasts: withWorkersDay},
	} {
		registerBuiltin(&ProviderDefinition{
			ID:       region.id,
			Name:     region.name,
			Timezone: "Europe/Zurich",
			Sources: []string{
				"https://en.wikipedia.org/wiki/Public_holidays_in_Switzerland",
				"https://fr.wikipedia.org/wiki/Jours_f%C3%A9ri%C3%A9s_en_Suisse",
				"https://it.wikipedia.org/wiki/Festivit%C3%A0_in_Svizzera",
			},
			Init: func(p *Provider) error {
				if err := addSwissNationalDay(p); err != nil {
					return err
				}
				for _, feast := range region.feasts {
					if err := p.add(feast(p.year, p.timezone, p.locale, TypeOther)); err != nil {
						return err
					}
				}
				for _, add := range region.additional {
					if err := add(p); err != nil {
						return err
					}
				}
				return nil
			},
		})
	}
}

func addSwissNationalDay(p *Provider) error {
	if p.year < 1899 && p.year != 1891 {
		return nil
	}
	holidayType := TypeOfficial
	if p.year < 1994 {
		holidayType = TypeObservance
	}
	return p.addFixed("swissNationalDay", map[string]string{
		"en": "National Day",
		"fr": "Jour de la fête nationale",
		"de": "Bundesfeiertag",
		"it": "Giorno festivo federale",
		"rm": "Fiasta naziunala",
	}, time.August, 1, holidayType)
}

func addSwissBerchtoldsTag(p *Provider) error {
	return p.addFixed("berchtoldsTag", map[string]string{
		"de": "Berchtoldstag",
		"fr": "Jour de la Saint-Berthold",
		"en": "Berchtoldstag",
	}, time.January, 2, TypeOther)
}

func addSwissBettagsMontag(p *Provider) error {
	if p.year < 1832 {
		return nil
	}
	sunday, err := nthWeekdayOfMonth(p.year, time.September, time.Sunday, 3, p.timezone)
	if err != nil {
		return err
	}
	return p.addDate("bettagsMontag", map[string]string{
		"fr": "Jeûne fédéral",
		"de": "Eidgenössischer Dank-, Buss- und Bettag",
		"it": "Festa federale di ringraziamento, pentimento e preghiera",
	}, addDays(sunday, 1), TypeOther)
}

func addSwissDecember26th(p *Provider) error {
	return p.addFixed("december26th", map[string]string{
		"en": "December 26th",
		"fr": "26 décembre",
	}, time.December, 26, TypeOther)
}

func addSwissGenevaFeasts(p *Provider) error {
	if p.year >= 1840 {
		sunday, err := nthWeekdayOfMonth(p.year, time.September, time.Sunday, 1, p.timezone)
		if err != nil {
			return err
		}
		holidayType := TypeOther
		if p.year > 1869 && p.year < 1966 {
			holidayType = TypeObservance
		}
		if err := p.addDate("jeuneGenevois", map[string]string{
			"fr": "Jeûne genevois",
		}, addDays(sunday, 4), holidayType); err != nil {
			return err
		}
	}
	if p.year > 1813 {
		return p.addFixed("restaurationGenevoise", map[string]string{
			"fr": "Restauration de la République",
		}, time.December, 31, TypeOther)
	}
	return nil
}

func addSwissNafelserFahrt(p *Provider) error {
	if p.year < 1389 {
		return nil
	}
	date, err := nthWeekdayOfMonth(p.year, time.April, time.Thursday, 1, p.timezone)
	if err != nil {
		return err
	}
	return p.addDate("nafelserFahrt", map[string]string{"de": "Näfelser Fahrt"}, date, TypeOther)
}

func addSwissPlebisciteJurassien(p *Provider) error {
	if p.year <= 1974 {
		return nil
	}
	return p.addFixed("plebisciteJurassien", map[string]string{
		"fr": "Commémoration du plébiscite jurassien",
	}, time.June, 23, TypeOther)
}

func addSwissNeuchatelFeasts(p *Provider) error {
	if p.year > 1848 {
		if err := p.addFixed("instaurationRepublique", map[string]string{
			"fr": "Instauration de la République",
		}, time.March, 1, TypeOther); err != nil {
			return err
		}
	}
	newYearsDay, err := NewYearsDay(p.year, p.timezone, p.locale, TypeOther)
	if err != nil {
		return err
	}
	p.AddHoliday(newYearsDay)
	if newYearsDay.Date().Weekday() == time.Sunday {
		if err := p.addFixed("january2nd", map[string]string{
			"en": "January 2nd",
			"fr": "2 janvier",
		}, time.January, 2, TypeOther); err != nil {
			return err
		}
	}
	christmasDay, err := ChristmasDay(p.year, p.timezone, p.locale, TypeOther)
	if err != nil {
		return err
	}
	p.AddHoliday(christmasDay)
	if christmasDay.Date().Weekday() == time.Sunday {
		return addSwissDecember26th(p)
	}
	return nil
}

func addSwissBruderKlausenFest(p *Provider) error {
	if p.year < 1649 {
		return nil
	}
	day := 21
	if p.year >= 1947 {
		day = 25
	}
	return p.addFixed("bruderKlausenFest", map[string]string{
		"de": "Bruder-Klausen-Fest",
	}, time.September, day, TypeOther)
}

func addSwissStPeterPaul(p *Provider) error {
	return p.addFixed("stPeterPaul", map[string]string{
		"it": "Santi Pietro e Paolo",
		"en": "Feast of Saints Peter and Paul",
		"fr": "Solennité des saints Pierre et Paul",
		"de": "St. Peter und Paul",
	}, time.June, 29, TypeOther)
}
