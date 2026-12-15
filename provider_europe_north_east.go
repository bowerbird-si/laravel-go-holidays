// Provenance: ported from azuyalabs/yasumi 2.13.0 (commit d2fa2136388e068b9501fb0a55ffcb11293af468), MIT License.

package holidays

import "time"

func init() {
	registerBuiltin(&ProviderDefinition{
		ID:       "DK",
		Name:     "Denmark",
		Timezone: "Europe/Copenhagen",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Denmark",
		},
		Init: initDenmark,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "EE",
		Name:     "Estonia",
		Timezone: "Europe/Tallinn",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Estonia",
			"https://et.wikipedia.org/wiki/Eesti_riigip%C3%BChad",
		},
		Init: initEstonia,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "FI",
		Name:     "Finland",
		Timezone: "Europe/Helsinki",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Finland",
			"https://fi.wikipedia.org/wiki/Suomen_juhlap%C3%A4iv%C3%A4t",
		},
		Init: initFinland,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "LV",
		Name:     "Latvia",
		Timezone: "Europe/Riga",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Latvia",
			"https://lt.wikipedia.org/wiki/S%C4%85ra%C5%A1as:Latvijos_%C5%A1vent%C4%97s",
			"https://www.mfa.gov.lv/en/11-national-hollidays-and-remembrance-days",
			"https://likumi.lv/ta/id/72608-par-svetku-atceres-un-atzimejamam-dienam",
		},
		Init: initLatvia,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "LT",
		Name:     "Lithuania",
		Timezone: "Europe/Vilnius",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Lithuania",
			"https://lt.wikipedia.org/wiki/S%C4%85ra%C5%A1as:Lietuvos_%C5%A1vent%C4%97s",
			"https://e-seimas.lrs.lt/portal/legalAct/lt/TAD/10c6bfd07bd511e6a0f68fd135e6f40c/asr",
		},
		Init: initLithuania,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "NO",
		Name:     "Norway",
		Timezone: "Europe/Oslo",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Norway",
			"https://no.wikipedia.org/wiki/Helligdager_i_Norge",
		},
		Init: initNorway,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "SE",
		Name:     "Sweden",
		Timezone: "Europe/Stockholm",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Sweden",
			"https://sv.wikipedia.org/wiki/Helgdagar_i_Sverige",
		},
		Init: initSweden,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "CZ",
		Name:     "CzechRepublic",
		Timezone: "Europe/Prague",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_the_Czech_Republic",
			"https://cs.wikipedia.org/wiki/%C4%8Cesk%C3%BD_st%C3%A1tn%C3%AD_sv%C3%A1tek",
			"https://www.e-sbirka.cz/sb/2000/245/0000-00-00?zalozka=text#par_2",
		},
		Init: initCzechRepublic,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "HU",
		Name:     "Hungary",
		Timezone: "Europe/Budapest",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Hungary",
			"https://hu.wikipedia.org/wiki/Magyarorsz%C3%A1gi_%C3%BCnnepek_%C3%A9s_eml%C3%A9knapok_list%C3%A1ja",
			"https://njt.jog.gov.hu/jogszabaly/2026-72-00-00",
		},
		Init: initHungary,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "PL",
		Name:     "Poland",
		Timezone: "Europe/Warsaw",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Poland",
			"https://pl.wikipedia.org/wiki/Dni_wolne_od_pracy_w_Polsce",
		},
		Init: initPoland,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "SK",
		Name:     "Slovakia",
		Timezone: "Europe/Bratislava",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Slovakia",
			"https://cs.wikipedia.org/wiki/St%C3%A1tn%C3%AD_sv%C3%A1tky_Slovenska",
		},
		Init: initSlovakia,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "SI",
		Name:     "Slovenia",
		Timezone: "Europe/Ljubljana",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Slovenia",
			"https://www.gov.si/en/topics/public-holidays/",
		},
		Init: initSlovenia,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "HR",
		Name:     "Croatia",
		Timezone: "Europe/Zagreb",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Croatia",
			"https://sh.wikipedia.org/wiki/Praznici_u_Hrvatskoj",
			"https://hr.wikipedia.org/wiki/Blagdani_i_spomendani_u_Hrvatskoj",
		},
		Init: initCroatia,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "BA",
		Name:     "Bosnia",
		Timezone: "Europe/Sarajevo",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Bosnia_and_Herzegovina",
			"https://bs.wikipedia.org/wiki/Praznici_i_blagdani_u_Bosni_i_Hercegovini",
		},
		Init: initBosnia,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "BG",
		Name:     "Bulgaria",
		Timezone: "Europe/Sofia",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Bulgaria",
			"https://bg.wikipedia.org/wiki/%D0%9E%D1%84%D0%B8%D1%86%D0%B8%D0%B0%D0%BB%D0%BD%D0%B8_%D0%BF%D1%80%D0%B0%D0%B7%D0%BD%D0%B8%D1%86%D0%B8_%D0%B2_%D0%91%D1%8A%D0%BB%D0%B3%D0%B0%D1%80%D0%B8%D1%8F",
		},
		Init: initBulgaria,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "RO",
		Name:     "Romania",
		Timezone: "Europe/Bucharest",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Romania",
			"https://ro.wikipedia.org/wiki/S%C4%83rb%C4%83tori_publice_%C3%AEn_Rom%C3%A2nia",
		},
		Init: initRomania,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "GR",
		Name:     "Greece",
		Timezone: "Europe/Athens",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Greece",
			"https://el.wikipedia.org/wiki/%CE%95%CF%80%CE%AF%CF%83%CE%B7%CE%BC%CE%B5%CF%82_%CE%B1%CF%81%CE%B3%CE%AF%CE%B5%CF%82_%CF%83%CF%84%CE%B7%CE%BD_%CE%95%CE%BB%CE%BB%CE%AC%CE%B4%CE%B1",
		},
		Init: initGreece,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "IT",
		Name:     "Italy",
		Timezone: "Europe/Rome",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Italy",
			"https://it.wikipedia.org/wiki/Festivit%C3%A0_in_Italia",
			"https://www.normattiva.it/uri-res/N2Ls?urn:nir:stato:legge:2025-10-08;151",
		},
		Init: initItaly,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "SM",
		Name:     "SanMarino",
		Timezone: "Europe/San_Marino",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_San_Marino",
			"https://it.wikipedia.org/wiki/Festivit%C3%A0_di_San_Marino",
		},
		Init: initSanMarino,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "PT",
		Name:     "Portugal",
		Timezone: "Europe/Lisbon",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Portugal",
			"https://pt.wikipedia.org/wiki/Feriados_em_Portugal",
			"https://diariodarepublica.pt/dr/legislacao-consolidada/lei/2009-34546475-73982045",
		},
		Init: initPortugal,
	})
}

func initDenmark(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, MaundyThursday, GoodFriday, Easter, EasterMonday, AscensionDay, Pentecost, PentecostMonday, ChristmasDay, SecondChristmasDay)
	if c.year >= 1686 && c.year < 2024 {
		// PHP's "fourth friday" is relative to the Western Easter date.
		easter := c.westernEaster()
		c.add("greatPrayerDay", map[string]string{"da": "store bededag"}, addDays(nextWeekday(easter, time.Friday), 21))
	}
	c.standard(InternationalWorkersDay, TypeObservance)
	c.common(ChristmasEve)
	c.standard(NewYearsEve, TypeObservance)
	if c.year >= 1849 {
		c.add("constitutionDay", map[string]string{"da": "grundlovsdag"}, c.date(time.June, 5), TypeObservance)
	}
	return c.err
}

func initEstonia(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay)
	if c.year >= 1918 {
		c.addDefaultLocale("independenceDay", map[string]string{
			"en": "Independence Day",
			"et": "Iseseisvuspäev",
		}, c.date(time.February, 24))
	}
	c.common(GoodFriday, Easter, InternationalWorkersDay, Pentecost)
	if c.year >= 1934 {
		c.addDefaultLocale("victoryDay", map[string]string{
			"en": "Victory Day",
			"et": "Võidupüha",
		}, c.date(time.June, 23))
	}
	c.common(StJohnsDay)
	if c.year >= 1991 {
		c.addDefaultLocale("restorationOfIndependenceDay", map[string]string{
			"en": "Day of Restoration of Independence",
			"et": "Taasiseseisvumispäev",
		}, c.date(time.August, 20))
	}
	c.standard(ChristmasEve, TypeOfficial)
	c.common(ChristmasDay, SecondChristmasDay)
	return c.err
}

func initFinland(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, InternationalWorkersDay, Epiphany, GoodFriday, Easter, EasterMonday, AscensionDay, Pentecost)
	midsummer := c.date(time.June, 24)
	if c.year >= 1955 {
		midsummer = nextOrSameWeekday(c.date(time.June, 20), time.Saturday)
	}
	c.add("stJohnsDay", nil, midsummer)
	c.add("allSaintsDay", nil, nextOrSameWeekday(c.date(time.October, 31), time.Saturday))
	c.common(ChristmasDay, SecondChristmasDay)
	if c.year >= 1917 {
		c.add("independenceDay", map[string]string{"fi": "Itsenäisyyspäivä"}, c.date(time.December, 6))
	}
	return c.err
}

func initLatvia(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, GoodFriday, Easter, EasterMonday, Pentecost, InternationalWorkersDay)
	if c.year >= 1990 {
		date := c.date(time.May, 4)
		if !c.IsWorkingDay(date) {
			date = nextWeekday(date, time.Monday)
		}
		c.addDefaultLocale("restorationOfIndependenceOfLatviaDay", map[string]string{
			"en": "Restoration of Independence day",
			"lv": "Latvijas Republikas Neatkarības atjaunošanas diena",
		}, date)
	}
	if c.year >= 1992 {
		c.common(MothersDay)
	}
	c.addDefaultLocale("midsummerEveDay", map[string]string{
		"en": "Midsummer Eve",
		"lv": "Līgo Diena",
	}, c.date(time.June, 23))
	c.common(StJohnsDay)
	if c.year >= 1918 {
		date := c.date(time.November, 18)
		if !c.IsWorkingDay(date) {
			date = nextWeekday(date, time.Monday)
		}
		c.addDefaultLocale("proclamationOfTheRepublicOfLatviaDay", map[string]string{
			"en": "Proclamation Day of the Republic of Latvia",
			"lv": "Latvijas Republikas proklamēšanas diena",
		}, date)
	}
	c.standard(ChristmasEve, TypeOfficial)
	c.common(ChristmasDay, SecondChristmasDay, NewYearsEve)
	return c.err
}

func initLithuania(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay)
	if c.year >= 1918 {
		c.addDefaultLocale("restorationOfTheStateOfLithuaniaDay", map[string]string{
			"en": "Day of Restoration of the State of Lithuania",
			"lt": "Lietuvos valstybės atkūrimo diena",
		}, c.date(time.February, 16))
	}
	if c.year >= 1990 {
		c.addDefaultLocale("restorationOfIndependenceOfLithuaniaDay", map[string]string{
			"en": "Day of Restoration of Independence of Lithuania",
			"lt": "Lietuvos nepriklausomybės atkūrimo diena",
		}, c.date(time.March, 11))
	}
	c.common(Easter, EasterMonday, InternationalWorkersDay)
	c.addDefaultLocale("mothersDay", nil, c.nthWeekday(time.May, time.Sunday, 1))
	c.addDefaultLocale("fathersDay", nil, c.nthWeekday(time.June, time.Sunday, 1))
	c.common(StJohnsDay)
	if c.year >= 1253 {
		c.add("statehoodDay", map[string]string{
			"en": "Statehood Day (Lithuania)",
			"lt": "Valstybės (Lietuvos karaliaus Mindaugo karūnavimo) diena",
		}, c.date(time.July, 6))
	}
	c.common(AssumptionOfMary, AllSaintsDay)
	if c.year >= 2020 {
		c.add("allSoulsDay", nil, c.date(time.November, 2))
	}
	c.standard(ChristmasEve, TypeOfficial)
	c.common(ChristmasDay, SecondChristmasDay)
	return c.err
}

func initNorway(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, InternationalWorkersDay, MaundyThursday, GoodFriday, Easter, EasterMonday, AscensionDay, Pentecost, PentecostMonday, ChristmasDay, SecondChristmasDay)
	if c.year >= 1836 {
		c.add("constitutionDay", map[string]string{"nb": "grunnlovsdagen"}, c.date(time.May, 17))
	}
	return c.err
}

func initSweden(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, InternationalWorkersDay, Epiphany)
	c.add("epiphanyEve", nil, c.date(time.January, 5), TypeObservance)
	c.add("walpurgisEve", nil, c.date(time.April, 30), TypeObservance)
	c.common(GoodFriday, Easter, EasterMonday, AscensionDay, Pentecost)
	stJohns := nextOrSameWeekday(c.date(time.June, 20), time.Saturday)
	c.add("stJohnsDay", nil, stJohns)
	c.add("stJohnsEve", nil, addDays(stJohns, -1), TypeObservance)
	allSaints := nextOrSameWeekday(c.date(time.October, 31), time.Saturday)
	c.add("allSaintsDay", nil, allSaints)
	c.add("allSaintsEve", nil, addDays(allSaints, -1), TypeObservance)
	c.common(ChristmasEve, ChristmasDay, SecondChristmasDay)
	c.standard(NewYearsEve, TypeObservance)
	if c.year >= 1916 {
		holidayName := "Svenska flaggans dag"
		if c.year >= 1983 {
			holidayName = "Sveriges nationaldag"
		}
		c.add("nationalDay", map[string]string{"sv": holidayName}, c.date(time.June, 6))
	}
	return c.err
}

func initCzechRepublic(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay)
	c.add("czechRenewalOfIndependentStateDay", map[string]string{
		"cs": "Den obnovy samostatného českého státu",
		"en": "Day of renewal of the independent Czech state",
	}, c.date(time.January, 1))
	c.common(GoodFriday, EasterMonday, InternationalWorkersDay, VictoryInEuropeDay)
	c.add("saintsCyrilAndMethodiusDay", map[string]string{
		"cs": "Den slovanských věrozvěstů Cyrila a Metoděje",
		"en": "Saints Cyril and Methodius Day",
	}, c.date(time.July, 5))
	c.add("janHusDay", map[string]string{
		"cs": "Den upálení mistra Jana Husa",
		"en": "Jan Hus Day",
	}, c.date(time.July, 6))
	c.add("czechStateHoodDay", map[string]string{
		"cs": "Den české státnosti",
		"en": "St. Wenceslas Day (Czech Statehood Day)",
	}, c.date(time.September, 28))
	c.add("independentCzechoslovakStateDay", map[string]string{
		"cs": "Den vzniku samostatného československého státu",
		"en": "Independent Czechoslovak State Day",
	}, c.date(time.October, 28))
	c.add("struggleForFreedomAndDemocracyDay", map[string]string{
		"cs": "Den boje za svobodu a demokracii",
		"en": "Struggle for Freedom and Democracy Day",
	}, c.date(time.November, 17))
	c.standard(ChristmasEve, TypeOfficial)
	c.common(ChristmasDay, SecondChristmasDay)
	return c.err
}

func initHungary(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, InternationalWorkersDay)
	if c.year >= 2017 {
		c.common(GoodFriday)
	}
	c.common(Easter, EasterMonday)
	c.standard(Pentecost, TypeObservance)
	c.common(PentecostMonday, AllSaintsDay)
	if c.year >= 2026 {
		c.standard(ChristmasEve, TypeOfficial)
	}
	c.common(ChristmasDay, SecondChristmasDay)
	if c.year >= 1927 {
		c.add("memorialDay1848", map[string]string{
			"en": "Memorial day of the 1848 Revolution",
			"hu": "Az 1848-as forradalom ünnepe",
		}, c.date(time.March, 15))
	}
	if c.year >= 1891 {
		c.add("stateFoundation", map[string]string{
			"en": "State Foundation Day",
			"hu": "Az államalapítás ünnepe",
		}, c.date(time.August, 20))
	}
	if c.year >= 1991 {
		c.add("memorialDay1956", map[string]string{
			"en": "Memorial day of the 1956 Revolution",
			"hu": "Az 1956-os forradalom ünnepe",
		}, c.date(time.October, 23))
	}
	return c.err
}

func initPoland(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, InternationalWorkersDay, AllSaintsDay, AssumptionOfMary, ChristmasDay)
	c.standard(CorpusChristi, TypeOfficial)
	c.common(Easter, EasterMonday, Epiphany, Pentecost, SecondChristmasDay)
	if c.year >= 2025 {
		c.standard(ChristmasEve, TypeOfficial)
	}
	if c.year >= 1918 {
		c.add("independenceDay", map[string]string{
			"en": "Independence Day",
			"pl": "Narodowe Święto Niepodległości",
		}, c.date(time.November, 11))
	}
	if c.year >= 1791 {
		c.add("constitutionDay", map[string]string{
			"en": "Constitution Day",
			"pl": "Święto Narodowe Trzeciego Maja",
		}, c.date(time.May, 3))
	}
	return c.err
}

func initSlovakia(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.add("slovakIndependenceDay", map[string]string{
		"sk": "Deň vzniku Slovenskej republiky",
		"en": "Day of the Establishment of the Slovak Republic",
	}, c.date(time.January, 1))
	c.standard(Epiphany, TypeBank)
	c.standard(InternationalWorkersDay, TypeBank)
	if c.year < 2025 || c.year > 2026 {
		c.standard(VictoryInEuropeDay, TypeBank)
	}
	c.add("saintsCyrilAndMethodiusDay", map[string]string{
		"sk": "Sviatok svätého Cyrila a Metoda",
		"cs": "Den slovanských věrozvěstů Cyrila a Metoděje",
		"en": "Saints Cyril and Methodius Day",
	}, c.date(time.July, 5))
	c.add("slovakNationalUprisingDay", map[string]string{
		"sk": "Výročie Slovenského národného povstania",
		"en": "Slovak National Uprising Day",
	}, c.date(time.August, 29))
	if c.year < 2024 {
		c.add("slovakConstitutionDay", map[string]string{
			"sk": "Deň Ústavy Slovenskej republiky",
			"en": "Day of the Constitution of the Slovak Republic",
		}, c.date(time.September, 1))
	}
	if c.year < 2025 || c.year > 2026 {
		c.add("ourLadyOfSorrowsDay", map[string]string{
			"sk": "Sviatok Sedembolestnej Panny Márie",
			"en": "Our Lady of Sorrows Day",
		}, c.date(time.September, 15), TypeBank)
	}
	if c.year == 2018 {
		c.add("declarationOfTheSlovakNation", map[string]string{
			"sk": "Výročie Deklarácie slovenského národa",
			"en": "Anniversary of the Declaration of the Slovak Nation",
		}, c.date(time.October, 30))
	}
	c.standard(AllSaintsDay, TypeBank)
	if c.year < 2025 {
		c.add("struggleForFreedomAndDemocracyDay", map[string]string{
			"sk": "Deň boja za slobodu a demokraciu",
			"cs": "Den boje za svobodu a demokracii",
			"en": "Struggle for Freedom and Democracy Day",
		}, c.date(time.November, 17))
	}
	c.standard(ChristmasEve, TypeBank)
	c.standard(ChristmasDay, TypeBank)
	c.standard(SecondChristmasDay, TypeBank)
	c.standard(GoodFriday, TypeBank)
	c.standard(EasterMonday, TypeBank)
	return c.err
}

func initSlovenia(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, InternationalWorkersDay, Easter, EasterMonday, Pentecost, AssumptionOfMary, ChristmasDay)
	c.add("secondNewYearsDay", map[string]string{
		"en": "Second New Year’s Day",
		"sl": "Novo leto (2. dan)",
	}, c.date(time.January, 2))
	if c.year >= 1991 {
		c.add("preserenDay", map[string]string{
			"en": "Prešeren Day, Slovenian Cultural Holiday",
			"sl": "Prešernov dan, slovenski kulturni praznik",
		}, c.date(time.February, 8))
	}
	if c.year >= 1945 {
		c.add("uprisingAgainstOccupation", map[string]string{
			"en": "Day of Uprising Against Occupation",
			"sl": "Dan upora proti okupatorju",
		}, c.date(time.April, 27))
	}
	c.add("labourDay", map[string]string{
		"en": "Labour Day",
		"sl": "Praznik dela (2. dan)",
	}, c.date(time.May, 2))
	if c.year >= 1991 {
		c.add("statehoodDay", map[string]string{
			"en": "Statehood Day",
			"sl": "Dan državnosti",
		}, c.date(time.June, 25))
	}
	if c.year >= 1992 {
		c.add("reformationDay", map[string]string{
			"en": "Reformation Day",
			"sl": "Dan reformacije",
		}, c.date(time.October, 31))
	}
	c.add("remembranceDay", map[string]string{
		"en": "Day of Remembrance for the Dead",
		"sl": "Dan spomina na mrtve",
	}, c.date(time.November, 1))
	if c.year >= 1991 {
		c.add("independenceDay", map[string]string{
			"en": "Independence and Unity Day",
			"sl": "Dan samostojnosti in enotnosti",
		}, c.date(time.December, 26))
	}
	return c.err
}

func initCroatia(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, InternationalWorkersDay, Epiphany, Easter, EasterMonday)
	c.standard(CorpusChristi, TypeOfficial)
	c.common(AssumptionOfMary, AllSaintsDay, ChristmasDay, StStephensDay)
	if c.year >= 1941 {
		c.add("antifascistStruggleDay", map[string]string{
			"en": "Day of Antifascist Struggle",
			"hr": "Dan antifašističke borbe",
		}, c.date(time.June, 22))
	}
	if c.year >= 1991 {
		statehood := c.date(time.June, 25)
		if c.year >= 2020 {
			statehood = c.date(time.May, 30)
		}
		c.add("statehoodDay", map[string]string{"en": "Statehood Day", "hr": "Dan državnosti"}, statehood)
	}
	if c.year >= 1995 {
		names := map[string]string{"en": "Homeland Thanksgiving Day", "hr": "Dan domovinske zahvalnosti"}
		if c.year >= 2020 {
			names = map[string]string{
				"en": "Victory and Homeland Thanksgiving Day and the Day of Croatian Defenders",
				"hr": "Dan pobjede i domovinske zahvalnosti i Dan hrvatskih branitelja",
			}
		}
		c.add("homelandThanksgiving", names, c.date(time.August, 5))
	}
	if c.year >= 1991 && c.year < 2020 {
		c.add("independenceDay", map[string]string{
			"en": "Independence Day",
			"hr": "Dan neovisnosti",
		}, c.date(time.October, 8))
	}
	if c.year >= 2020 {
		c.add("remembranceDay", map[string]string{
			"en": "Remembrance Day for Homeland War Victims and Remembrance Day for the Victims of Vukovar and Skabrnja",
			"hr": "Dan sjećanja na žrtve Domovinskog rata i Dan sjećanja na žrtvu Vukovara i Škabrnje",
		}, c.date(time.November, 18))
	}
	return c.err
}

func initBosnia(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, InternationalWorkersDay, Easter, AllSaintsDay, ChristmasDay)
	c.addDefaultLocale("orthodoxChristmasDay", map[string]string{
		"en":      "Orthodox Christmas Day",
		"bs_Latn": "Pravoslavni Božić",
	}, c.date(time.January, 7))
	if c.year >= 1992 {
		c.add("independenceDay", map[string]string{
			"en":      "Independence Day",
			"bs_Latn": "Dan Nezavisnosti",
		}, c.date(time.March, 1))
	}
	if c.year >= 1943 {
		c.add("statehoodDay", map[string]string{
			"en":      "Statehood Day",
			"bs_Latn": "Dan državnosti",
		}, c.date(time.November, 25))
	}
	c.add("dayAfterNewYearsDay", map[string]string{
		"en":      "Day after New Year’s Day",
		"bs_Latn": "Nova godina - drugi dan",
	}, c.date(time.January, 2))
	c.add("secondLabourDay", map[string]string{
		"en":      "Second Labour Day",
		"bs_Latn": "Praznik rada - drugi dan",
	}, c.date(time.May, 2))
	return c.err
}

func initBulgaria(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, InternationalWorkersDay, StGeorgesDay)
	c.standard(ChristmasEve, TypeOfficial)
	c.common(ChristmasDay, SecondChristmasDay)
	if c.year >= 1990 {
		c.add("educationCultureSlavonicLiteratureDay", map[string]string{
			"en": "Bulgarian Education and Culture and Slavonic Literature Day",
			"bg": "Ден на българската просвета и култура и на славянската писменост",
		}, c.date(time.May, 24))
	}
	if c.year >= 1908 {
		c.add("independenceDay", map[string]string{
			"en": "Independence Day",
			"bg": "Ден на Независимостта на България",
		}, c.date(time.September, 22))
	}
	if c.year >= 1990 {
		c.add("liberationDay", map[string]string{
			"en": "Liberation Day",
			"bg": "Ден на Освобождението на България от османско иго",
		}, c.date(time.March, 3))
	}
	orthodoxEaster := c.orthodoxEaster()
	c.add("orthodoxEaster", map[string]string{
		"en": "Orthodox Easter",
		"bg": "Великден",
	}, orthodoxEaster)
	c.add("orthodoxGoodFriday", map[string]string{
		"en": "Orthodox Good Friday",
		"bg": "Разпети петък",
	}, addDays(orthodoxEaster, -2))
	c.add("orthodoxEasterMonday", map[string]string{
		"en": "Orthodox Easter Monday",
		"bg": "Велики понеделник",
	}, addDays(orthodoxEaster, 1))
	c.add("stGeorgesDay", map[string]string{"bg": "Гергьовден, ден на храбростта и Българската армия"}, c.date(time.May, 6))
	if c.year >= 1885 {
		c.add("unificationDay", map[string]string{
			"en": "Unification Day",
			"bg": "Ден на Съединението",
		}, c.date(time.September, 6))
	}
	return c.err
}

func initRomania(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, InternationalWorkersDay)
	easter := c.orthodoxEaster()
	c.add("easter", nil, easter)
	c.add("easterMonday", nil, addDays(easter, 1))
	c.common(ChristmasDay, SecondChristmasDay)
	if c.year >= 2024 {
		c.common(Epiphany)
		c.add("stJohnsDay", nil, c.date(time.January, 7))
	}
	if c.year >= 2008 {
		c.add("pentecost", nil, addDays(easter, 49))
		c.add("pentecostMonday", nil, addDays(easter, 50))
		c.common(AssumptionOfMary)
	}
	c.add("dayAfterNewYearsDay", nil, c.date(time.January, 2))
	if c.year > 2014 {
		c.add("unitedPrincipalitiesDay", map[string]string{
			"en": "Union Day / Small Union",
			"ro": "Unirea Principatelor Române / Mica Unire",
		}, c.date(time.January, 24))
	}
	if c.year >= 2012 {
		c.add("stAndrewsDay", nil, c.date(time.November, 30))
	}
	var nationalDay time.Time
	switch {
	case c.year >= 1990:
		nationalDay = c.date(time.December, 1)
	case c.year >= 1948:
		nationalDay = c.date(time.August, 23)
	case c.year >= 1866:
		nationalDay = c.date(time.May, 10)
	}
	if !nationalDay.IsZero() {
		c.add("nationalDay", map[string]string{"en": "National Day", "ro": "Ziua Națională"}, nationalDay)
	}
	if c.year >= 2016 {
		c.add("constantinBrancusiDay", map[string]string{
			"en": "Constantin Brâncuși day",
			"ro": "Ziua Constantin Brâncuși",
		}, c.date(time.February, 19), TypeObservance)
	}
	if c.year >= 1950 {
		holidayType := TypeOfficial
		if c.year <= 2016 {
			holidayType = TypeObservance
		}
		c.add("childrensDay", map[string]string{
			"en": "International Children’s Day",
			"ro": "Ziua Copilului",
		}, c.date(time.June, 1), holidayType)
	}
	return c.err
}

func initGreece(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, InternationalWorkersDay, Epiphany, Annunciation)
	easter := c.orthodoxEaster()
	c.add("goodFriday", nil, addDays(easter, -2))
	c.add("easter", nil, easter)
	c.add("easterMonday", nil, addDays(easter, 1))
	c.add("ascensionDay", nil, addDays(easter, 39))
	c.add("pentecost", nil, addDays(easter, 49))
	c.add("pentecostMonday", nil, addDays(easter, 50))
	c.common(AssumptionOfMary, ChristmasDay)
	c.add("threeHolyHierarchs", map[string]string{"el": "Τριών Ιεραρχών"}, c.date(time.January, 30), TypeOther)
	c.add("cleanMonday", map[string]string{"el": "Καθαρά Δευτέρα"}, addDays(easter, -48))
	if c.year >= 1821 {
		c.add("independenceDay", map[string]string{"el": "Εικοστή Πέμπτη Μαρτίου"}, c.date(time.March, 25))
	}
	if c.year >= 1940 {
		c.add("ohiDay", map[string]string{"el": "Επέτειος του Όχι"}, c.date(time.October, 28))
	}
	if c.year >= 1973 {
		c.add("polytechnio", map[string]string{"el": "Πολυτεχνείο"}, c.date(time.November, 17), TypeOther)
	}
	return c.err
}

func initItaly(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, Epiphany, Easter, EasterMonday, InternationalWorkersDay, AssumptionOfMary, AllSaintsDay, ImmaculateConception, ChristmasDay, StStephensDay)
	if c.year >= 1949 {
		c.add("liberationDay", map[string]string{"it": "Festa della Liberazione"}, c.date(time.April, 25))
	}
	if c.year >= 1946 {
		c.add("republicDay", map[string]string{"it": "Festa della Repubblica"}, c.date(time.June, 2))
	}
	if c.year >= 2026 {
		c.add("sanFrancescoAssisi", map[string]string{"it": "Festa di San Francesco d’Assisi"}, c.date(time.October, 4))
	}
	return c.err
}

func initSanMarino(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, InternationalWorkersDay, Epiphany, Easter, EasterMonday)
	c.standard(CorpusChristi, TypeOfficial)
	c.common(AssumptionOfMary, AllSaintsDay, ImmaculateConception, ChristmasDay, StStephensDay)
	c.add("feastOfSaintAgatha", map[string]string{
		"it": "Festa di Sant’Agata",
		"en": "Feast of Saint Agatha",
	}, c.date(time.February, 5))
	if c.year >= 1906 {
		c.add("anniversaryOfArengo", map[string]string{
			"it": "Anniversario dell’Arengo",
			"en": "Anniversary of the Arengo",
		}, c.date(time.March, 25))
	}
	c.add("investitureCaptainsRegentApril", map[string]string{
		"it": "Investitura dei Capitani Reggenti",
		"en": "Investiture of the Captains Regent",
	}, c.date(time.April, 1))
	if c.year >= 1944 {
		c.add("fallOfFascism", map[string]string{
			"it": "Caduta del Fascismo",
			"en": "Fall of Fascism",
		}, c.date(time.July, 28))
	}
	c.add("foundationDay", map[string]string{
		"it": "Anniversario della Fondazione della Repubblica",
		"en": "Foundation Day",
	}, c.date(time.September, 3))
	c.add("investitureCaptainsRegentOctober", map[string]string{
		"it": "Investitura dei Capitani Reggenti",
		"en": "Investiture of the Captains Regent",
	}, c.date(time.October, 1))
	c.add("commemorationOfTheFallen", map[string]string{
		"it": "Commemorazione dei Defunti",
		"en": "Commemoration of the Fallen",
	}, c.date(time.November, 2))
	return c.err
}

func initPortugal(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, GoodFriday, Easter)
	if c.year >= 1974 {
		c.add("25thApril", map[string]string{"pt": "Dia da Liberdade"}, c.date(time.April, 25))
	}
	c.common(InternationalWorkersDay)
	if c.year <= 2012 || c.year >= 2016 {
		c.standard(CorpusChristi, TypeOfficial)
	}
	if c.year <= 1932 || c.year >= 1974 {
		c.add("portugalDay", map[string]string{"pt": "Dia de Portugal"}, c.date(time.June, 10))
	}
	c.common(AssumptionOfMary)
	if (c.year >= 1910 && c.year <= 2012) || c.year >= 2016 {
		c.add("portugueseRepublic", map[string]string{"pt": "Implantação da República Portuguesa"}, c.date(time.October, 5))
	}
	if c.year <= 2012 || c.year >= 2016 {
		c.common(AllSaintsDay)
	}
	if (c.year >= 1850 && c.year <= 2012) || c.year >= 2016 {
		c.add("restorationOfIndependence", map[string]string{"pt": "Restauração da Independência"}, c.date(time.December, 1))
	}
	c.common(ImmaculateConception, ChristmasDay)
	return c.err
}
