// Provenance: ported from azuyalabs/yasumi 2.13.0 (commit d2fa2136388e068b9501fb0a55ffcb11293af468), MIT License.

package holidays

import "time"

const canadaTimezone = "America/Toronto"

func init() {
	registerBuiltin(&ProviderDefinition{
		ID:       "CA",
		Name:     "Canada",
		Timezone: canadaTimezone,
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Canada",
			"https://www.canada.ca/en/services/jobs/workplace/federal-labour-standards/vacations-holidays.html",
		},
		Init: initCanada,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "CA-AB",
		Name:     "Canada/Alberta",
		Timezone: "America/Edmonton",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Canada",
			"https://www.canada.ca/en/services/jobs/workplace/federal-labour-standards/vacations-holidays.html",
		},
		Init: initCanadaAlberta,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "CA-BC",
		Name:     "Canada/BritishColumbia",
		Timezone: "America/Vancouver",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Canada",
			"https://www.canada.ca/en/services/jobs/workplace/federal-labour-standards/vacations-holidays.html",
		},
		Init: initCanadaWithCivicAndFamilyDay,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "CA-MB",
		Name:     "Canada/Manitoba",
		Timezone: "America/Winnipeg",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Canada",
			"https://www.canada.ca/en/services/jobs/workplace/federal-labour-standards/vacations-holidays.html",
		},
		Init: initCanadaManitoba,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "CA-NB",
		Name:     "Canada/NewBrunswick",
		Timezone: "America/Halifax",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Canada",
			"https://www.canada.ca/en/services/jobs/workplace/federal-labour-standards/vacations-holidays.html",
		},
		Init: initCanadaWithCivicAndFamilyDay,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "CA-NL",
		Name:     "Canada/NewfoundlandAndLabrador",
		Timezone: "America/St_Johns",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Canada",
			"https://www.canada.ca/en/services/jobs/workplace/federal-labour-standards/vacations-holidays.html",
		},
		Init: initCanadaNewfoundlandAndLabrador,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "CA-NT",
		Name:     "Canada/NorthwestTerritories",
		Timezone: "America/Edmonton",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Canada",
			"https://www.canada.ca/en/services/jobs/workplace/federal-labour-standards/vacations-holidays.html",
		},
		Init: initCanadaNorthwestTerritories,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "CA-NS",
		Name:     "Canada/NovaScotia",
		Timezone: "America/Halifax",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Canada",
			"https://www.canada.ca/en/services/jobs/workplace/federal-labour-standards/vacations-holidays.html",
		},
		Init: initCanadaNovaScotia,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "CA-NU",
		Name:     "Canada/Nunavut",
		Timezone: "America/Iqaluit",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Canada",
			"https://www.canada.ca/en/services/jobs/workplace/federal-labour-standards/vacations-holidays.html",
		},
		Init: initCanadaNunavut,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "CA-ON",
		Name:     "Canada/Ontario",
		Timezone: canadaTimezone,
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Canada",
			"https://www.canada.ca/en/services/jobs/workplace/federal-labour-standards/vacations-holidays.html",
		},
		Init: initCanadaWithCivicAndFamilyDay,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "CA-PE",
		Name:     "Canada/PrinceEdwardIsland",
		Timezone: "America/Halifax",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Canada",
			"https://www.canada.ca/en/services/jobs/workplace/federal-labour-standards/vacations-holidays.html",
		},
		Init: initCanadaPrinceEdwardIsland,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "CA-QC",
		Name:     "Canada/Quebec",
		Timezone: canadaTimezone,
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Canada",
			"https://www.canada.ca/en/services/jobs/workplace/federal-labour-standards/vacations-holidays.html",
		},
		Init: initCanadaQuebec,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "CA-SK",
		Name:     "Canada/Saskatchewan",
		Timezone: "America/Regina",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Canada",
			"https://www.canada.ca/en/services/jobs/workplace/federal-labour-standards/vacations-holidays.html",
		},
		Init: initCanadaSaskatchewan,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "CA-YT",
		Name:     "Canada/Yukon",
		Timezone: "America/Whitehorse",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Canada",
			"https://www.canada.ca/en/services/jobs/workplace/federal-labour-standards/vacations-holidays.html",
		},
		Init: initCanadaYukon,
	})
}

func initCanada(p *Provider) error {
	if err := p.addCommonAndChristian(NewYearsDay, ChristmasDay, GoodFriday, EasterMonday); err != nil {
		return err
	}
	if err := addCanadaBoxingDay(p); err != nil {
		return err
	}
	if err := addCanadaDay(p); err != nil {
		return err
	}
	if err := addCanadaVictoriaDay(p); err != nil {
		return err
	}
	if err := addCanadaLabourDay(p); err != nil {
		return err
	}
	if err := addCanadaThanksgivingDay(p); err != nil {
		return err
	}
	if err := addCanadaRemembranceDay(p); err != nil {
		return err
	}
	return addCanadaNationalDayForTruthAndReconciliation(p)
}

func addCanadaBoxingDay(p *Provider) error {
	if p.year < 1879 {
		return nil
	}
	return p.addFixed("boxingDay", map[string]string{"en": "Boxing Day", "fr": "Lendemain de Noël"}, time.December, 26)
}

func addCanadaFamilyDay(p *Provider) error {
	if p.year < 2009 {
		return nil
	}
	return addRegionalWeekday(p, "familyDay", nil, time.February, time.Monday, 3, 0)
}

func addCanadaVictoriaDay(p *Provider) error {
	if p.year < 1845 {
		return nil
	}
	date, err := dateIn(p.year, time.May, 25, p.timezone)
	if err != nil {
		return err
	}
	return p.addDate("victoriaDay", nil, previousWeekday(date, time.Monday))
}

func addCanadaNationalIndigenousPeoplesDay(p *Provider) error {
	if p.year < 1996 {
		return nil
	}
	return p.addFixed("nationalIndigenousPeoplesDay", nil, time.June, 21)
}

func addCanadaCivicHoliday(p *Provider) error {
	if p.year < 1879 {
		return nil
	}
	return addRegionalWeekday(p, "civicHoliday", nil, time.August, time.Monday, 1, 0)
}

func addCanadaThanksgivingDay(p *Provider) error {
	if p.year < 1957 {
		return nil
	}
	return addRegionalWeekday(p, "thanksgivingDay", nil, time.October, time.Monday, 2, 0)
}

func addCanadaRemembranceDay(p *Provider) error {
	if p.year < 1919 {
		return nil
	}
	return p.addFixed("remembranceDay", nil, time.November, 11)
}

func addCanadaLabourDay(p *Provider) error {
	if p.year < 1894 {
		return nil
	}
	return addRegionalWeekday(p, "labourDay", nil, time.September, time.Monday, 1, 0)
}

func addCanadaNationalDayForTruthAndReconciliation(p *Provider) error {
	if p.year < 2021 {
		return nil
	}
	return p.addFixed("truthAndReconciliationDay", nil, time.September, 30)
}

func initCanadaAlberta(p *Provider) error {
	if err := addCanadaNationalHolidays(p); err != nil {
		return err
	}
	if err := addCanadaAlbertaHeritageDay(p); err != nil {
		return err
	}
	if err := addCanadaFamilyDay(p); err != nil {
		return err
	}
	return addCanadaVictoriaDay(p)
}

func addCanadaAlbertaHeritageDay(p *Provider) error {
	if p.year < 1879 {
		return nil
	}
	return addRegionalWeekday(p, "heritageDay", nil, time.August, time.Monday, 1, 0)
}

func initCanadaWithCivicAndFamilyDay(p *Provider) error {
	if err := addCanadaNationalHolidays(p); err != nil {
		return err
	}
	if err := addCanadaCivicHoliday(p); err != nil {
		return err
	}
	if err := addCanadaFamilyDay(p); err != nil {
		return err
	}
	return addCanadaVictoriaDay(p)
}

func initCanadaManitoba(p *Provider) error {
	if err := addCanadaNationalHolidays(p); err != nil {
		return err
	}
	if err := addCanadaManitobaCivicHoliday(p); err != nil {
		return err
	}
	if err := addCanadaManitobaLouisRielDay(p); err != nil {
		return err
	}
	return addCanadaVictoriaDay(p)
}

func addCanadaManitobaCivicHoliday(p *Provider) error {
	if p.year < 1879 {
		return nil
	}
	return addRegionalWeekday(p, "terryFoxDay", nil, time.August, time.Monday, 1, 0)
}

func addCanadaManitobaLouisRielDay(p *Provider) error {
	if p.year < 2008 {
		return nil
	}
	return addRegionalWeekday(p, "louisRielDay", nil, time.February, time.Monday, 3, 0)
}

func initCanadaNewfoundlandAndLabrador(p *Provider) error {
	if err := addCanadaNationalHolidays(p); err != nil {
		return err
	}
	if err := addNorthernIrishStPatricksDay(p); err != nil {
		return err
	}
	if err := addCanadaNewfoundlandAndLabradorOrangemensDay(p); err != nil {
		return err
	}
	return p.add(StGeorgesDay(p.year, p.timezone, p.locale))
}

func addCanadaNewfoundlandAndLabradorOrangemensDay(p *Provider) error {
	if p.year < 1926 {
		return nil
	}
	return addRegionalFixedWithSubstitute(p, "orangemensDay", nil, time.July, 12, time.Monday, TypeBank)
}

func initCanadaNorthwestTerritories(p *Provider) error {
	if err := addCanadaNationalHolidays(p); err != nil {
		return err
	}
	if err := addCanadaCivicHoliday(p); err != nil {
		return err
	}
	if err := addCanadaNationalIndigenousPeoplesDay(p); err != nil {
		return err
	}
	return addCanadaVictoriaDay(p)
}

func initCanadaNovaScotia(p *Provider) error {
	if err := addCanadaNationalHolidays(p); err != nil {
		return err
	}
	if err := addCanadaNovaScotiaCivicHoliday(p); err != nil {
		return err
	}
	if err := addCanadaNovaScotiaHeritageDay(p); err != nil {
		return err
	}
	return addCanadaVictoriaDay(p)
}

func addCanadaNovaScotiaCivicHoliday(p *Provider) error {
	if p.year < 1879 {
		return nil
	}
	return addRegionalWeekday(p, "natalHoliday", nil, time.August, time.Monday, 1, 0)
}

func addCanadaNovaScotiaHeritageDay(p *Provider) error {
	if p.year < 2015 {
		return nil
	}
	return addRegionalWeekday(p, "novaScotiaHeritageDay", nil, time.February, time.Monday, 3, 0)
}

func initCanadaNunavut(p *Provider) error {
	if err := addCanadaNationalHolidays(p); err != nil {
		return err
	}
	if err := addCanadaCivicHoliday(p); err != nil {
		return err
	}
	if err := addCanadaVictoriaDay(p); err != nil {
		return err
	}
	return addNunavutDay(p)
}

func addNunavutDay(p *Provider) error {
	if p.year < 1999 {
		return nil
	}
	return p.addFixed("nunavutDay", map[string]string{"en": "Nunavut Day"}, time.July, 9, TypeObservance)
}

func initCanadaPrinceEdwardIsland(p *Provider) error {
	if err := addCanadaNationalHolidays(p); err != nil {
		return err
	}
	if err := addCanadaPrinceEdwardIslandIslanderDay(p); err != nil {
		return err
	}
	if err := addCanadaPrinceEdwardIslandGoldCupParadeDay(p); err != nil {
		return err
	}
	return addCanadaVictoriaDay(p)
}

func addCanadaPrinceEdwardIslandIslanderDay(p *Provider) error {
	if p.year < 2009 {
		return nil
	}
	return addRegionalWeekday(p, "islanderDay", nil, time.February, time.Monday, 3, 0)
}

func addCanadaPrinceEdwardIslandGoldCupParadeDay(p *Provider) error {
	if p.year < 1962 {
		return nil
	}
	return addRegionalWeekday(p, "goldCupParadeDay", nil, time.August, time.Friday, 3, 0)
}

func initCanadaQuebec(p *Provider) error {
	if err := addCanadaNationalHolidays(p); err != nil {
		return err
	}
	if err := p.addFixed("saintJeanBaptisteDay", nil, time.June, 24); err != nil {
		return err
	}
	return addCanadaQuebecNationalPatriotsDay(p)
}

func addCanadaQuebecNationalPatriotsDay(p *Provider) error {
	if p.year < 2003 {
		return nil
	}
	date, err := dateIn(p.year, time.May, 25, p.timezone)
	if err != nil {
		return err
	}
	return p.addDate("nationalPatriotsDay", nil, previousWeekday(date, time.Monday))
}

func initCanadaSaskatchewan(p *Provider) error {
	if err := addCanadaNationalHolidays(p); err != nil {
		return err
	}
	if err := addSaskatchewanDay(p); err != nil {
		return err
	}
	if err := addCanadaFamilyDay(p); err != nil {
		return err
	}
	return addCanadaVictoriaDay(p)
}

func addSaskatchewanDay(p *Provider) error {
	if p.year < 1879 {
		return nil
	}
	return addRegionalWeekday(p, "saskatchewanDay", nil, time.August, time.Monday, 1, 0)
}

func initCanadaYukon(p *Provider) error {
	if err := addCanadaNationalHolidays(p); err != nil {
		return err
	}
	if err := addCanadaYukonDiscoveryDay(p); err != nil {
		return err
	}
	if err := addCanadaYukonHeritageDay(p); err != nil {
		return err
	}
	if err := addCanadaNationalIndigenousPeoplesDay(p); err != nil {
		return err
	}
	return addCanadaVictoriaDay(p)
}

func addCanadaYukonDiscoveryDay(p *Provider) error {
	if p.year < 1897 {
		return nil
	}
	return addRegionalWeekday(p, "discoveryDay", nil, time.August, time.Monday, 3, 0)
}

func addCanadaYukonHeritageDay(p *Provider) error {
	if p.year < 2009 {
		return nil
	}
	return addRegionalWeekday(p, "yukonHeritageDay", nil, time.August, time.Monday, 1, 0)
}

// The federal holidays use Toronto even when the province sets its own zone.
func addCanadaNationalHolidays(p *Provider) error {
	timezone := p.timezone
	p.timezone = canadaTimezone
	err := initCanada(p)
	p.timezone = timezone
	return err
}

func addCanadaDay(p *Provider) error {
	if p.year < 1879 {
		return nil
	}
	date, err := dateIn(p.year, time.July, 1, p.timezone)
	if err != nil {
		return err
	}
	if p.year >= 1983 && date.Weekday() == time.Sunday {
		date = addDays(date, 1)
	}
	return p.addDate("canadaDay", nil, date)
}
