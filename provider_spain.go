// Provenance: ported from azuyalabs/yasumi 2.13.0 (commit d2fa2136388e068b9501fb0a55ffcb11293af468), MIT License.

package holidays

import "time"

const spainTimezone = "Europe/Madrid"

func init() {
	registerBuiltin(&ProviderDefinition{
		ID:       "AD",
		Name:     "Andorra",
		Timezone: "Europe/Andorra",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Andorra",
			"https://wit.ad/en/calendar-public-holidays-in-andorra/",
		},
		Init: initAndorra,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES",
		Name:     "Spain",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpain,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-AN",
		Name:     "Spain/Andalusia",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainAndalusia,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-AR",
		Name:     "Spain/Aragon",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainAragon,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-AS",
		Name:     "Spain/Asturias",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainAsturias,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-IB",
		Name:     "Spain/BalearicIslands",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainBalearicIslands,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-PV",
		Name:     "Spain/BasqueCountry",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainBasqueCountry,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-CN",
		Name:     "Spain/CanaryIslands",
		Timezone: "Atlantic/Canary",
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainCanaryIslands,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-CB",
		Name:     "Spain/Cantabria",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainCantabria,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-CL",
		Name:     "Spain/CastileAndLeon",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainCastileAndLeon,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-CM",
		Name:     "Spain/CastillaLaMancha",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainCastillaLaMancha,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-CT",
		Name:     "Spain/Catalonia",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainCatalonia,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-CE",
		Name:     "Spain/Ceuta",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainCeuta,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-MD",
		Name:     "Spain/CommunityOfMadrid",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainCommunityOfMadrid,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-EX",
		Name:     "Spain/Extremadura",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainExtremadura,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-GA",
		Name:     "Spain/Galicia",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainGalicia,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-RI",
		Name:     "Spain/LaRioja",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainLaRioja,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-ML",
		Name:     "Spain/Melilla",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainMelilla,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-NC",
		Name:     "Spain/Navarre",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainNavarre,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-MC",
		Name:     "Spain/RegionOfMurcia",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainRegionOfMurcia,
	})
	registerBuiltin(&ProviderDefinition{
		ID:       "ES-VC",
		Name:     "Spain/ValencianCommunity",
		Timezone: spainTimezone,
		Sources:  []string{"https://en.wikipedia.org/wiki/Public_holidays_in_Spain"},
		Init:     initSpainValencianCommunity,
	})
}

func initAndorra(p *Provider) error {
	if err := p.addCommonAndChristian(
		NewYearsDay,
		InternationalWorkersDay,
		Epiphany,
		GoodFriday,
		EasterMonday,
		PentecostMonday,
		AssumptionOfMary,
		AllSaintsDay,
		ImmaculateConception,
		ChristmasDay,
		StStephensDay,
	); err != nil {
		return err
	}
	if err := addRegionalEasterOffset(p, "carnival", map[string]string{"ca": "Dimarts Gras", "en": "Carnival", "es": "Martes de Carnaval"}, -47); err != nil {
		return err
	}
	if p.year >= 1993 {
		if err := p.addFixed("constitutionDay", map[string]string{"ca": "Dia de la Constitució", "en": "Constitution Day", "es": "Día de la Constitución"}, time.March, 14); err != nil {
			return err
		}
	}
	return p.addFixed("meritxellDay", map[string]string{"ca": "Dia de la Mare de Déu de Meritxell", "en": "Our Lady of Meritxell Day", "es": "Día de Nuestra Señora de Meritxell"}, time.September, 8)
}

func initSpain(p *Provider) error {
	p.timezone = spainTimezone
	if err := p.add(NewYearsDay(p.year, p.timezone, p.locale)); err != nil {
		return err
	}
	if err := p.add(ValentinesDay(p.year, p.timezone, p.locale, TypeOther)); err != nil {
		return err
	}
	if err := p.addCommonAndChristian(InternationalWorkersDay, Epiphany, GoodFriday); err != nil {
		return err
	}
	if err := p.add(Easter(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.addCommonAndChristian(AssumptionOfMary, AllSaintsDay, ImmaculateConception, ChristmasDay); err != nil {
		return err
	}
	if p.year >= 1981 {
		if err := p.addFixed("nationalDay", map[string]string{"ca": "Festa Nacional d’Espanya", "es": "Fiesta Nacional de España"}, time.October, 12); err != nil {
			return err
		}
	}
	if p.year >= 1978 {
		return p.addFixed("constitutionDay", map[string]string{"ca": "Dia de la Constitució", "es": "Día de la Constitución"}, time.December, 6)
	}
	return nil
}

func initSpainAndalusia(p *Provider) error {
	if err := initSpain(p); err != nil {
		return err
	}
	if err := p.add(MaundyThursday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if p.year >= 1980 {
		return p.addFixed("andalusiaDay", map[string]string{"es": "Día de Andalucía"}, time.February, 28)
	}
	return nil
}

func initSpainAragon(p *Provider) error {
	if err := initSpain(p); err != nil {
		return err
	}
	if err := p.add(MaundyThursday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	return p.add(StGeorgesDay(p.year, p.timezone, p.locale, TypeObservance))
}

func initSpainAsturias(p *Provider) error {
	if err := initSpain(p); err != nil {
		return err
	}
	if err := p.add(StJosephsDay(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.add(MaundyThursday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if p.year >= 1984 {
		return p.addFixed("asturiasDay", map[string]string{"es": "Día de Asturias"}, time.September, 8)
	}
	return nil
}

func initSpainBalearicIslands(p *Provider) error {
	if err := initSpain(p); err != nil {
		return err
	}
	if err := p.add(StJosephsDay(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.add(MaundyThursday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.add(EasterMonday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.add(StStephensDay(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if p.year >= 1983 {
		return p.addFixed("balearicIslandsDay", map[string]string{"ca": "Diada de les Illes Balears", "es": "Día de les Illes Balears"}, time.March, 1)
	}
	return nil
}

func initSpainBasqueCountry(p *Provider) error {
	if err := initSpain(p); err != nil {
		return err
	}
	if err := p.add(MaundyThursday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.add(EasterMonday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if p.year >= 2011 && p.year <= 2013 {
		return p.addFixed("basqueCountryDay", map[string]string{"es": "Euskadi Eguna"}, time.October, 25)
	}
	return nil
}

func initSpainCanaryIslands(p *Provider) error {
	// Inherited holidays retain Madrid time.
	if err := initSpain(p); err != nil {
		return err
	}
	p.timezone = "Atlantic/Canary"
	if err := p.add(MaundyThursday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if p.year >= 1984 {
		return p.addFixed("canaryIslandsDay", map[string]string{"es": "Día de las Canarias"}, time.May, 30)
	}
	return nil
}

func initSpainCantabria(p *Provider) error {
	if err := initSpain(p); err != nil {
		return err
	}
	if err := p.add(MaundyThursday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if p.year >= 1967 {
		return addRegionalWeekday(p, "cantabriaDay", map[string]string{"es": "Día de Cantabria"}, time.August, time.Sunday, 2, 0)
	}
	return nil
}

func initSpainCastileAndLeon(p *Provider) error {
	if err := initSpain(p); err != nil {
		return err
	}
	if err := p.add(MaundyThursday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if p.year >= 1976 {
		return p.addFixed("castileAndLeonDay", map[string]string{"es": "Día de Castilla y León"}, time.April, 23)
	}
	return nil
}

func initSpainCastillaLaMancha(p *Provider) error {
	if err := initSpain(p); err != nil {
		return err
	}
	if err := p.add(StJosephsDay(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.add(MaundyThursday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if p.year >= 1984 {
		return p.addFixed("castillaLaManchaDay", map[string]string{"es": "Día de la Región Castilla-La Mancha"}, time.May, 31)
	}
	return nil
}

func initSpainCatalonia(p *Provider) error {
	if err := initSpain(p); err != nil {
		return err
	}
	if err := p.add(EasterMonday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.add(StJohnsDay(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.add(StStephensDay(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if p.year >= 1886 {
		return p.addFixed("nationalCataloniaDay", map[string]string{"ca": "Diada Nacional de Catalunya", "es": "Diada Nacional de Cataluña"}, time.September, 11)
	}
	return nil
}

func initSpainCeuta(p *Provider) error {
	if err := initSpain(p); err != nil {
		return err
	}
	if err := p.add(MaundyThursday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if p.year >= 1416 {
		return p.addFixed("ceutaDay", map[string]string{"es": "Día de Ceuta"}, time.September, 2)
	}
	return nil
}

func initSpainCommunityOfMadrid(p *Provider) error {
	if err := initSpain(p); err != nil {
		return err
	}
	if err := p.add(StJosephsDay(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.add(MaundyThursday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.add(CorpusChristi(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	return p.addFixed("dosdeMayoUprisingDay", map[string]string{"es": "Fiesta de la Comunidad de Madrid"}, time.May, 2)
}

func initSpainExtremadura(p *Provider) error {
	if err := initSpain(p); err != nil {
		return err
	}
	if err := p.add(MaundyThursday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if p.year >= 1985 {
		return p.addFixed("extremaduraDay", map[string]string{"es": "Día de Extremadura"}, time.September, 8)
	}
	return nil
}

func initSpainGalicia(p *Provider) error {
	if err := initSpain(p); err != nil {
		return err
	}
	if err := p.add(StJosephsDay(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.add(MaundyThursday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if p.year >= 1991 {
		if err := p.addFixed("galicianLiteratureDay", map[string]string{"es": "Día de las Letras Gallegas", "gl": "Día das Letras Galegas"}, time.May, 17); err != nil {
			return err
		}
	}
	if p.year >= 2000 {
		return p.addFixed("stJamesDay", map[string]string{"es": "Santiago Apostol"}, time.July, 25)
	}
	return nil
}

func initSpainLaRioja(p *Provider) error {
	if err := initSpain(p); err != nil {
		return err
	}
	if err := p.add(MaundyThursday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if p.year >= 1983 {
		return p.addFixed("laRiojaDay", map[string]string{"es": "Día de La Rioja"}, time.June, 9)
	}
	return nil
}

func initSpainMelilla(p *Provider) error {
	if err := initSpain(p); err != nil {
		return err
	}
	if err := p.add(StJosephsDay(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	return p.add(MaundyThursday(p.year, p.timezone, p.locale, TypeObservance))
}

func initSpainNavarre(p *Provider) error {
	if err := initSpain(p); err != nil {
		return err
	}
	if err := p.add(StJosephsDay(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.add(MaundyThursday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	return p.add(EasterMonday(p.year, p.timezone, p.locale, TypeObservance))
}

func initSpainRegionOfMurcia(p *Provider) error {
	if err := initSpain(p); err != nil {
		return err
	}
	if err := p.add(StJosephsDay(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.add(MaundyThursday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if p.year >= 1983 {
		return p.addFixed("murciaDay", map[string]string{"es": "Día de la Región de Murcia"}, time.June, 9)
	}
	return nil
}

func initSpainValencianCommunity(p *Provider) error {
	if err := initSpain(p); err != nil {
		return err
	}
	if err := p.add(StJosephsDay(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.add(EasterMonday(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if p.year >= 1239 {
		return p.addFixed("valencianCommunityDay", map[string]string{"ca": "Diada Nacional del País Valencià", "es": "Día de la Comunidad Valenciana"}, time.October, 9)
	}
	return nil
}
