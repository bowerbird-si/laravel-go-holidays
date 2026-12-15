// Provenance: ported from azuyalabs/yasumi 2.13.0 (commit d2fa2136388e068b9501fb0a55ffcb11293af468), MIT License.

package holidays

import "time"

func init() {
	registerBuiltin(&ProviderDefinition{
		ID:       "US",
		Name:     "USA",
		Timezone: "America/New_York",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_the_United_States",
		},
		Init: initUSA,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "US-NYSE",
		Name:     "USA/NYSE",
		Timezone: "America/New_York",
		Sources: []string{
			"https://www.nyse.com/trader-update/history#11507",
			"https://s3.amazonaws.com/armstrongeconomics-wp/2013/07/NYSE-Closings.pdf",
			"https://ir.theice.com/press/news-details/2018/New-York-Stock-Exchange-to-Honor-President-George-H-W-Bush/default.aspx",
			"https://ir.theice.com/press/news-details/2024/The-New-York-Stock-Exchange-Will-Close-Markets-on-January-9-to-Honor-the-Passing-of-Former-President-Jimmy-Carter-on-National-Day-of-Mourning/default.aspx",
			"https://www.thecorporatecounsel.net/blog/2021/10/nyse-makes-juneteenth-a-new-market-holiday.html",
		},
		Init: initUSANYSE,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "AR",
		Name:     "Argentina",
		Timezone: "America/Argentina/Buenos_Aires",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Argentina",
			"https://www.argentina.gob.ar/interior/feriados-nacionales-2025",
			"https://www.argentina.gob.ar/normativa/nacional/ley-27399-281835/texto",
			"https://www.argentina.gob.ar/normativa/nacional/decreto-789-2021-356678/texto",
		},
		Init: initArgentina,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "BR",
		Name:     "Brazil",
		Timezone: "America/Fortaleza",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Brazil",
		},
		Init: initBrazil,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "CO",
		Name:     "Colombia",
		Timezone: "America/Bogota",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Colombia",
			"https://www.funcionpublica.gov.co/eva/gestornormativo/norma.php?i=4954",
			"https://www.secretariasenado.gov.co/senado/basedoc/ley_0051_1983.html",
			"https://www.dian.gov.co/dian/entidad/Paginas/Calendario-Tributario.aspx",
		},
		Init: initColombia,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "EC",
		Name:     "Ecuador",
		Timezone: "America/Guayaquil",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Ecuador",
			"https://www.ccq.ec/wp-content/uploads/2017/06/Consulta-Laboral-Diciembre-2016.pdf",
			"https://boletincontable.com/2016/12/21/ley-organica-reformatoria-a-la-ley-organica-del-servicio-publico-y-al-codigo-del-trabajo/",
			"https://www.turismo.gob.ec/wp-content/uploads/2025/08/Calendario-feriados-nacionales-2025-2030.pdf",
		},
		Init: initEcuador,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "MX",
		Name:     "Mexico",
		Timezone: "America/Mexico_City",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Mexico",
		},
		Init: initMexico,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "VE",
		Name:     "Venezuela",
		Timezone: "America/Caracas",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Venezuela",
			"https://www.timeanddate.com/holidays/venezuela/",
			"https://www.officeholidays.com/countries/venezuela",
		},
		Init: initVenezuela,
	})
}

func initUSA(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, ChristmasDay)
	c.usaMartinLutherKingDay()
	c.usaWashingtonsBirthday()
	c.usaMemorialDay()
	c.usaJuneteenth()
	c.usaIndependenceDay()
	c.usaLabourDay()
	if c.year >= 1937 {
		date := c.date(time.October, 12)
		if c.year >= 1970 {
			date = c.nthWeekday(time.October, time.Monday, 2)
		}
		c.add("columbusDay", map[string]string{"en": "Columbus Day"}, date)
	}
	if c.year >= 1919 {
		name := "Veterans Day"
		if c.year < 1954 {
			name = "Armistice Day"
		}
		c.add("veteransDay", map[string]string{"en": name}, c.date(time.November, 11))
	}
	c.usaThanksgivingDay()
	c.addUSAWeekendSubstitutes()
	return c.err
}

func (c *regionalHolidayCalendar) usaMartinLutherKingDay() {
	if c.year >= 1986 {
		c.add("martinLutherKingDay", map[string]string{"en": "Dr. Martin Luther King Jr’s Birthday"}, c.nthWeekday(time.January, time.Monday, 3))
	}
}

func (c *regionalHolidayCalendar) usaWashingtonsBirthday() {
	if c.year >= 1879 {
		date := c.date(time.February, 22)
		if c.year >= 1968 {
			date = c.nthWeekday(time.February, time.Monday, 3)
		}
		c.add("washingtonsBirthday", map[string]string{"en": "Washington’s Birthday"}, date)
	}
}

func (c *regionalHolidayCalendar) usaMemorialDay() {
	if c.year >= 1865 {
		date := c.date(time.May, 30)
		if c.year >= 1968 {
			date = c.lastWeekday(time.May, time.Monday)
		}
		c.add("memorialDay", map[string]string{"en": "Memorial Day"}, date)
	}
}

func (c *regionalHolidayCalendar) usaJuneteenth() {
	if c.year >= 2021 {
		c.add("juneteenth", map[string]string{"en": "Juneteenth"}, c.date(time.June, 19))
	}
}

func (c *regionalHolidayCalendar) usaIndependenceDay() {
	if c.year >= 1776 {
		c.add("independenceDay", map[string]string{"en": "Independence Day"}, c.date(time.July, 4))
	}
}

func (c *regionalHolidayCalendar) usaLabourDay() {
	if c.year >= 1887 {
		c.add("labourDay", map[string]string{"en": "Labour Day"}, c.nthWeekday(time.September, time.Monday, 1))
	}
}

func (c *regionalHolidayCalendar) usaThanksgivingDay() {
	if c.year >= 1863 {
		c.add("thanksgivingDay", map[string]string{"en": "Thanksgiving Day"}, c.nthWeekday(time.November, time.Thursday, 4))
	}
}

func initUSANYSE(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay)
	c.usaMartinLutherKingDay()
	c.usaWashingtonsBirthday()
	c.common(GoodFriday)
	c.usaMemorialDay()
	if c.year > 2021 {
		c.usaJuneteenth()
	}
	c.usaIndependenceDay()
	c.usaLabourDay()
	c.usaThanksgivingDay()
	c.common(ChristmasDay)
	c.addUSAWeekendSubstitutes()
	switch c.year {
	case 2012:
		c.addDefaultLocale("hurricaneSandy1", nil, c.date(time.October, 29))
		c.addDefaultLocale("hurricaneSandy2", nil, c.date(time.October, 30))
	case 2001:
		c.addDefaultLocale("groundZero1", nil, c.date(time.September, 11))
		c.addDefaultLocale("groundZero2", nil, c.date(time.September, 12))
		c.addDefaultLocale("groundZero3", nil, c.date(time.September, 13))
		c.addDefaultLocale("groundZero4", nil, c.date(time.September, 14))
	case 2004:
		c.addDefaultLocale("ReaganMourning", nil, c.date(time.June, 11))
	case 2007:
		c.addDefaultLocale("GRFordMourning", nil, c.date(time.January, 2))
	case 2018:
		c.addDefaultLocale("HWBushMourning", nil, c.date(time.December, 5))
	case 2025:
		c.addDefaultLocale("CarterMourning", nil, c.date(time.January, 9))
	}
	return c.err
}

func initArgentina(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, InternationalWorkersDay, ChristmasDay, GoodFriday)
	if c.year >= 1700 {
		easter := c.westernEaster()
		c.add("carnavalMonday", map[string]string{"es": "Lunes de Carnaval", "en": "Carnival Monday"}, addDays(easter, -48))
		c.add("carnavalTuesday", map[string]string{"es": "Martes de Carnaval", "en": "Carnival Tuesday"}, addDays(easter, -47))
	}
	if c.year >= 2006 {
		c.add("remembranceDay", map[string]string{
			"en": "Day of Remembrance for Truth and Justice",
			"es": "Día Nacional de la Memoria por la Verdad y la Justicia",
		}, c.date(time.March, 24))
	}
	if c.year >= 1982 {
		c.add("malvinasDay", map[string]string{
			"en": "Malvinas Day",
			"es": "Día del Veterano y de los Caídos en la Guerra de Malvinas",
		}, c.date(time.April, 2))
	}
	if c.year >= 1810 {
		c.add("mayRevolution", map[string]string{
			"en": "May Revolution",
			"es": "Día de la Revolución de Mayo",
		}, c.date(time.May, 25))
	}
	if c.year >= 1938 {
		c.add("flagDay", map[string]string{
			"en": "General Manuel Belgrano Memorial Day",
			"es": "Paso a la Inmortalidad del General Manuel Belgrano",
		}, c.date(time.June, 20))
	}
	if c.year >= 1816 {
		c.add("independenceDay", map[string]string{
			"en": "Independence Day",
			"es": "Día de la Independencia",
		}, c.date(time.July, 9))
	}
	if c.year >= 1900 {
		c.add("immaculateConceptionDay", map[string]string{
			"en": "Immaculate Conception Day",
			"es": "Día de la Inmaculada Concepción de María",
		}, c.date(time.December, 8))
	}
	if c.year >= 1821 {
		c.add("generalMartinMigueldeGuemesDay", map[string]string{
			"en": "Anniversary of the Passing of General Martín Miguel de Güemes",
			"es": "Paso a la Inmortalidad del General Martín Miguel de Güemes",
		}, argentinaMovableDate(c.Provider, c.date(time.June, 17)))
	}
	if c.year >= 1850 {
		c.add("generalJoseSanMartinDay", map[string]string{
			"en": "General José de San Martín Memorial Day",
			"es": "Paso a la Inmortalidad del General José de San Martín",
		}, argentinaMovableDate(c.Provider, c.date(time.August, 17)))
	}
	if c.year >= 1492 {
		c.add("raceDay", map[string]string{
			"en": "Day of Respect for Cultural Diversity",
			"es": "Día del Respeto a la Diversidad Cultural",
		}, argentinaMovableDate(c.Provider, c.date(time.October, 12)))
	}
	if c.year >= 2010 {
		c.add("nationalSovereigntyDay", map[string]string{
			"en": "National Sovereignty Day",
			"es": "Día de la Soberanía Nacional",
		}, argentinaMovableDate(c.Provider, c.date(time.November, 20)))
	}
	c.standard(Easter, TypeObservance)
	return c.err
}

func initBrazil(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(InternationalWorkersDay, NewYearsDay)
	c.standard(AshWednesday, TypeObservance)
	c.common(ChristmasDay)
	c.standard(CorpusChristi, TypeObservance)
	c.standard(Easter, TypeObservance)
	c.standard(GoodFriday, TypeObservance)
	if c.year >= 1300 {
		c.add("allSoulsDay", nil, c.date(time.November, 2))
	}
	if c.year >= 1700 {
		easter := c.westernEaster()
		c.add("carnavalMonday", map[string]string{"pt": "Segunda-feira de Carnaval"}, addDays(easter, -48), TypeObservance)
		c.add("carnavalTuesday", map[string]string{"pt": "Terça-feira de Carnaval"}, addDays(easter, -47), TypeObservance)
	}
	if c.year >= 1822 {
		c.add("independenceDay", map[string]string{"pt": "Dia da Independência do Brasil"}, c.date(time.September, 7))
	}
	if c.year >= 1980 {
		c.add("ourLadyOfAparecidaDay", map[string]string{"pt": "Dia de Nossa Senhora Aparecida"}, c.date(time.October, 12))
	}
	if c.year >= 1889 {
		c.add("proclamationOfRepublicDay", map[string]string{"pt": "Dia da Proclamação da República"}, c.date(time.November, 15))
	}
	if c.year >= 1792 {
		c.add("tiradentesDay", map[string]string{"pt": "Dia de Tiradentes"}, c.date(time.April, 21))
	}
	if c.year >= 2011 {
		holidayType := TypeOfficial
		if c.year <= 2023 {
			holidayType = TypeObservance
		}
		c.add("blackConsciousnessDay", map[string]string{"pt": "Dia Nacional de Zumbi e da Consciência Negra"}, c.date(time.November, 20), holidayType)
	}
	return c.err
}

func initColombia(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, MaundyThursday, GoodFriday, InternationalWorkersDay, ImmaculateConception, ChristmasDay)
	if c.year >= 1810 {
		c.add("independenceDay", map[string]string{
			"es": "Día de la Independencia",
			"en": "Independence Day",
		}, c.date(time.July, 20))
	}
	if c.year >= 1819 {
		c.add("battleOfBoyacaDay", map[string]string{
			"es": "Batalla de Boyacá",
			"en": "Battle of Boyacá Day",
		}, c.date(time.August, 7))
	}
	c.add("epiphany", map[string]string{
		"es": "Día de los Reyes Magos",
		"en": "Epiphany",
	}, nextOrSameWeekday(c.date(time.January, 6), time.Monday))
	c.add("stJosephsDay", map[string]string{"es": "Día de San José"}, nextOrSameWeekday(c.date(time.March, 19), time.Monday))
	easter := c.westernEaster()
	c.add("ascensionDay", map[string]string{
		"es": "Ascensión del Señor",
		"en": "Ascension Day",
	}, nextOrSameWeekday(addDays(easter, 39), time.Monday))
	c.add("corpusChristi", map[string]string{
		"es": "Corpus Christi",
		"en": "Corpus Christi",
	}, nextOrSameWeekday(addDays(easter, 60), time.Monday))
	c.add("sacredHeartDay", map[string]string{
		"es": "Sagrado Corazón de Jesús",
		"en": "Sacred Heart of Jesus",
	}, nextOrSameWeekday(addDays(easter, 68), time.Monday))
	c.add("saintsPeterAndPaulDay", map[string]string{
		"es": "San Pedro y San Pablo",
		"en": "Saints Peter and Paul Day",
	}, nextOrSameWeekday(c.date(time.June, 29), time.Monday))
	c.add("assumptionOfMary", map[string]string{
		"es": "Asunción de la Virgen",
		"en": "Assumption of Mary",
	}, nextOrSameWeekday(c.date(time.August, 15), time.Monday))
	c.add("columbusDay", map[string]string{
		"es": "Día de la Raza",
		"en": "Columbus Day",
	}, nextOrSameWeekday(c.date(time.October, 12), time.Monday))
	c.add("allSaintsDay", map[string]string{"es": "Día de Todos los Santos"}, nextOrSameWeekday(c.date(time.November, 1), time.Monday))
	c.add("independenceOfCartagenaDay", map[string]string{
		"es": "Independencia de Cartagena",
		"en": "Independence of Cartagena",
	}, nextOrSameWeekday(c.date(time.November, 11), time.Monday))
	if c.year >= 2026 {
		date := nextOrSameWeekday(c.date(time.July, 9), time.Monday)
		c.add("rosaryOfChiquinquiraDay", map[string]string{
			"es": "Día de la Virgen de Chiquinquirá",
			"en": "Day of Our Lady of the Rosary of Chiquinquirá",
		}, date)
	}
	return c.err
}

func initEcuador(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, ChristmasDay, GoodFriday)
	easter := c.westernEaster()
	carnivalMonday := addDays(easter, -48)
	c.add("carnavalMonday", map[string]string{
		"es": "Lunes de Carnaval",
		"en": "Carnival Monday",
	}, carnivalMonday)
	carnivalTuesday := addDays(easter, -47)
	c.add("carnavalTuesday", map[string]string{
		"es": "Martes de Carnaval",
		"en": "Carnival Tuesday",
	}, carnivalTuesday)
	c.add("internationalWorkersDay", nil, ecuadorTransferDate(c.date(time.May, 1)))
	if c.year >= 1822 {
		date := ecuadorTransferDate(c.date(time.May, 24))
		c.add("battleOfPichinchaDay", map[string]string{
			"es": "Batalla del Pichincha",
			"en": "Battle of Pichincha",
		}, date)
	}
	if c.year >= 1809 {
		date := ecuadorTransferDate(c.date(time.August, 10))
		c.add("firstCryOfIndependenceDay", map[string]string{
			"es": "Primer Grito de Independencia",
			"en": "First Cry of Independence",
		}, date)
	}
	if c.year >= 1820 {
		date := ecuadorTransferDate(c.date(time.October, 9))
		c.add("independenceOfGuayaquilDay", map[string]string{
			"es": "Independencia de Guayaquil",
			"en": "Independence of Guayaquil",
		}, date)
	}
	c.add("dayOfTheDead", map[string]string{
		"es": "Día de Difuntos",
		"en": "Day of the Dead",
	}, ecuadorTransferDate(c.date(time.November, 2)))
	if c.year >= 1820 {
		date := ecuadorTransferDate(c.date(time.November, 3))
		c.add("independenceOfCuencaDay", map[string]string{
			"es": "Independencia de Cuenca",
			"en": "Independence of Cuenca",
		}, date)
	}
	return c.err
}

func initMexico(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, InternationalWorkersDay, ChristmasDay)
	c.standard(EasterMonday, TypeObservance)
	c.standard(Epiphany, TypeObservance)
	c.standard(GoodFriday, TypeObservance)
	c.standard(Easter, TypeObservance)
	c.standard(AssumptionOfMary, TypeObservance)
	c.standard(AllSaintsDay, TypeObservance)
	c.standard(ImmaculateConception, TypeObservance)
	if c.year >= 1917 {
		c.add("constitutionDay", map[string]string{
			"en": "Constitution Day",
			"es": "Día de la Constitución",
		}, c.nthWeekday(time.February, time.Monday, 1))
	}
	if c.year >= 1806 {
		birthday := c.date(time.March, 21)
		if c.year >= 2010 {
			birthday = c.nthWeekday(time.March, time.Monday, 3)
		}
		c.add("benitoJuarezBirthday", map[string]string{
			"en": "Benito Juárez’s birthday",
			"es": "Natalicio de Benito Juárez",
		}, birthday)
	}
	if c.year >= 1910 {
		c.add("revolutionDay", map[string]string{
			"en": "Revolution Day",
			"es": "Día de la Revolución",
		}, c.nthWeekday(time.November, time.Monday, 3))
	}
	if c.year >= 1492 {
		c.add("discoveryOfAmerica", map[string]string{
			"en": "Discovery of America",
			"es": "Día de la Raza",
		}, c.nthWeekday(time.October, time.Monday, 2), TypeObservance)
	}
	if c.year >= 1810 {
		c.add("independenceDay", map[string]string{
			"en": "Independence Day",
			"es": "Día de la Independencia",
		}, c.date(time.September, 16))
	}
	if c.year >= 1934 && c.year%6 == 2 {
		day := c.date(time.October, 1)
		if c.year < 2024 {
			day = c.date(time.December, 1)
		}
		c.add("transmissionOfFederalPowerDay", map[string]string{
			"en": "Transmission of Federal Executive Power",
			"es": "Transmisión de Poder Ejecutivo Federal",
		}, day)
	}
	if c.year >= 1800 {
		c.add("dayOfTheDeaths", map[string]string{
			"en": "Day of the Deaths",
			"es": "Día de los Muertos",
		}, c.date(time.November, 2), TypeObservance)
	}
	c.add("christmasEve", map[string]string{
		"en": "Christmas Eve",
		"es": "Nochebuena",
	}, c.date(time.December, 24), TypeObservance)
	c.add("newYearsEve", map[string]string{
		"en": "New Year’s Eve",
		"es": "Nochevieja",
	}, c.date(time.December, 31), TypeObservance)
	if c.year >= 1531 {
		c.add("virginOfGuadalupe", map[string]string{"es": "Día de la Virgen de Guadalupe"}, c.date(time.December, 12), TypeObservance)
	}
	return c.err
}

func initVenezuela(p *Provider) error {
	c := regionalHolidayCalendar{Provider: p}
	c.common(NewYearsDay, InternationalWorkersDay, ChristmasDay, MaundyThursday, GoodFriday)
	if c.year >= 1700 {
		easter := c.westernEaster()
		c.add("carnavalMonday", map[string]string{"es": "Lunes de Carnaval", "en": "Carnival Monday"}, addDays(easter, -48))
		c.add("carnavalTuesday", map[string]string{"es": "Martes de Carnaval", "en": "Carnival Tuesday"}, addDays(easter, -47))
	}
	if c.year >= 1810 {
		c.add("declarationOfIndependence", map[string]string{
			"es": "Declaración de la Independencia",
			"en": "Declaration of Independence",
		}, c.date(time.April, 19))
	}
	if c.year >= 1821 {
		c.add("battleOfCarabobo", map[string]string{
			"es": "Batalla de Carabobo",
			"en": "Battle of Carabobo",
		}, c.date(time.June, 24))
	}
	if c.year >= 1811 {
		c.add("independenceDay", map[string]string{
			"es": "Día de la Independencia",
			"en": "Independence Day",
		}, c.date(time.July, 5))
	}
	if c.year >= 1783 {
		c.add("simonBolivarBirthday", map[string]string{
			"es": "Natalicio del Libertador",
			"en": "Simon Bolivar’s Birthday",
		}, c.date(time.July, 24))
	}
	if c.year >= 1921 {
		c.add("dayOfIndigenousResistance", map[string]string{
			"es": "Día de la Resistencia Indígena",
			"en": "Day of Indigenous Resistance",
		}, c.date(time.October, 12))
	}
	c.add("christmasEve", map[string]string{
		"es": "Nochebuena",
		"en": "Christmas Eve",
	}, c.date(time.December, 24))
	c.add("newYearsEve", map[string]string{
		"es": "Nochevieja",
		"en": "New Year’s Eve",
	}, c.date(time.December, 31))
	return c.err
}

func (c *regionalHolidayCalendar) addUSAWeekendSubstitutes() {
	if c.err != nil {
		return
	}
	for _, holiday := range c.Holidays() {
		date := holiday.Date()
		switch date.Weekday() {
		case time.Saturday:
			date = addDays(date, -1)
		case time.Sunday:
			date = addDays(date, 1)
		default:
			continue
		}
		if err := c.addSub(holiday, nil, date); err != nil {
			c.err = err
			return
		}
	}
}

func argentinaMovableDate(p *Provider, date time.Time) time.Time {
	if p.year < 2017 {
		return date
	}
	var offset int
	switch date.Weekday() {
	case time.Tuesday:
		offset = -1
	case time.Wednesday:
		offset = -2
	case time.Thursday:
		offset = 4
	case time.Friday:
		offset = 3
	default:
		return date
	}
	adjusted := addDays(date, offset)
	if p.IsHoliday(adjusted) {
		return date
	}
	return adjusted
}

func ecuadorTransferDate(date time.Time) time.Time {
	switch date.Weekday() {
	case time.Tuesday, time.Saturday:
		return addDays(date, -1)
	case time.Wednesday:
		return addDays(date, 2)
	case time.Thursday, time.Sunday:
		return addDays(date, 1)
	default:
		return date
	}
}

// regionalHolidayCalendar delegates holiday construction to the core helpers
// and keeps the first initialization error.
type regionalHolidayCalendar struct {
	*Provider
	err error
}

func (c *regionalHolidayCalendar) date(month time.Month, day int) time.Time {
	return c.captureDate(dateIn(c.year, month, day, c.timezone))
}

func (c *regionalHolidayCalendar) nthWeekday(month time.Month, weekday time.Weekday, n int) time.Time {
	return c.captureDate(nthWeekdayOfMonth(c.year, month, weekday, n, c.timezone))
}

func (c *regionalHolidayCalendar) lastWeekday(month time.Month, weekday time.Weekday) time.Time {
	return c.captureDate(lastWeekdayOfMonth(c.year, month, weekday, c.timezone))
}

func (c *regionalHolidayCalendar) westernEaster() time.Time {
	return c.captureDate(CalculateEaster(c.year, c.timezone))
}

func (c *regionalHolidayCalendar) orthodoxEaster() time.Time {
	return c.captureDate(CalculateOrthodoxEaster(c.year, c.timezone))
}

func (c *regionalHolidayCalendar) captureDate(date time.Time, err error) time.Time {
	if c.err == nil {
		c.err = err
	}
	return date
}

func (c *regionalHolidayCalendar) common(holidays ...func(int, string, string, ...Type) (*Holiday, error)) {
	if c.err == nil {
		c.err = c.addCommonAndChristian(holidays...)
	}
}

func (c *regionalHolidayCalendar) standard(holiday func(int, string, string, ...Type) (*Holiday, error), t Type) {
	if c.err == nil {
		c.err = c.Provider.add(holiday(c.year, c.timezone, c.locale, t))
	}
}

func (c *regionalHolidayCalendar) add(key string, translations map[string]string, date time.Time, holidayType ...Type) {
	if c.err == nil {
		c.err = c.addDate(key, translations, date, holidayType...)
	}
}

func (c *regionalHolidayCalendar) addDefaultLocale(key string, translations map[string]string, date time.Time) {
	if c.err == nil {
		c.err = c.Provider.add(NewHoliday(key, translations, date))
	}
}
