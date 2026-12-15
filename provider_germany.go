// Provenance: ported from azuyalabs/yasumi 2.13.0 (commit d2fa2136388e068b9501fb0a55ffcb11293af468), MIT License.

package holidays

import "time"

func init() {
	sources := []string{
		"https://en.wikipedia.org/wiki/Public_holidays_in_Germany",
		"https://de.wikipedia.org/wiki/Gesetzliche_Feiertage_in_Deutschland",
	}
	for _, region := range []struct {
		id   string
		name string
	}{
		{"DE", "Germany"},
		{"DE-BW", "Germany/BadenWurttemberg"},
		{"DE-BY", "Germany/Bavaria"},
		{"DE-BE", "Germany/Berlin"},
		{"DE-BB", "Germany/Brandenburg"},
		{"DE-HB", "Germany/Bremen"},
		{"DE-HH", "Germany/Hamburg"},
		{"DE-HE", "Germany/Hesse"},
		{"DE-NI", "Germany/LowerSaxony"},
		{"DE-MV", "Germany/MecklenburgWesternPomerania"},
		{"DE-NW", "Germany/NorthRhineWestphalia"},
		{"DE-RP", "Germany/RhinelandPalatinate"},
		{"DE-SL", "Germany/Saarland"},
		{"DE-SN", "Germany/Saxony"},
		{"DE-ST", "Germany/SaxonyAnhalt"},
		{"DE-SH", "Germany/SchleswigHolstein"},
		{"DE-TH", "Germany/Thuringia"},
	} {
		regionSources := sources
		if region.id == "DE-MV" {
			regionSources = append([]string{
				"https://www.ndr.de/nachrichten/mecklenburg-vorpommern/Frauentag-in-MV-Landtag-beschliesst-neuen-Feiertag,frauentag370.html",
			}, sources...)
		}
		registerBuiltin(&ProviderDefinition{
			ID:       region.id,
			Name:     region.name,
			Timezone: "Europe/Berlin",
			Sources:  regionSources,
			Init:     initGermany,
		})
	}
}

func initGermany(p *Provider) error {
	if err := p.addCommonAndChristian(
		NewYearsDay,
		feastWithType(NewYearsEve, TypeOther),
		AscensionDay,
		ChristmasDay,
		EasterMonday,
		GoodFriday,
		InternationalWorkersDay,
		feastWithType(Pentecost, TypeOther),
		PentecostMonday,
		SecondChristmasDay,
	); err != nil {
		return err
	}
	if p.year >= 1990 {
		if err := p.addFixed("germanUnityDay", map[string]string{
			"de": "Tag der Deutschen Einheit",
		}, time.October, 3); err != nil {
			return err
		}
	}
	// The 500th anniversary of the Reformation was a nationwide holiday.
	if p.year == 2017 {
		if err := p.addCommonAndChristian(ReformationDay); err != nil {
			return err
		}
	}

	corpusChristi := feastWithType(CorpusChristi, TypeOfficial)
	switch p.id {
	case "DE-BW": // Baden-Württemberg
		return p.addCommonAndChristian(Epiphany, corpusChristi, AllSaintsDay)
	case "DE-BY": // Bavaria
		return p.addCommonAndChristian(Epiphany, corpusChristi, AllSaintsDay, feastWithType(AssumptionOfMary, TypeOther))
	case "DE-BE": // Berlin
		if p.year >= 2019 {
			if err := p.addCommonAndChristian(InternationalWomensDay); err != nil {
				return err
			}
		}
		if p.year == 2020 || p.year == 2025 {
			return p.addFixed("dayOfLiberation", nil, time.May, 8)
		}
	case "DE-BB": // Brandenburg
		if err := p.addCommonAndChristian(Easter, Pentecost); err != nil {
			return err
		}
		return addGermanReformationDay(p, 1517)
	case "DE-HB", "DE-NI", "DE-SH": // Bremen, Lower Saxony and Schleswig-Holstein
		return addGermanReformationDay(p, 2018)
	case "DE-HH": // Hamburg
		if p.year >= 2018 {
			return p.addFixed("dayOfReformation", nil, time.October, 31)
		}
	case "DE-HE": // Hesse
		return p.addCommonAndChristian(corpusChristi)
	case "DE-MV": // Mecklenburg-Western Pomerania
		if p.year >= 2023 {
			if err := p.addCommonAndChristian(InternationalWomensDay); err != nil {
				return err
			}
		}
		return addGermanReformationDay(p, 1517)
	case "DE-NW", "DE-RP": // North Rhine-Westphalia and Rhineland-Palatinate
		return p.addCommonAndChristian(corpusChristi, AllSaintsDay)
	case "DE-SL": // Saarland
		return p.addCommonAndChristian(corpusChristi, AllSaintsDay, AssumptionOfMary)
	case "DE-SN": // Saxony
		if err := addGermanReformationDay(p, 1517); err != nil {
			return err
		}
		if p.year >= 1995 {
			date, err := dateIn(p.year, time.November, 15, p.timezone)
			if err != nil {
				return err
			}
			return p.addDate("repentanceAndPrayerDay", map[string]string{
				"de": "Buß- und Bettag",
			}, nextWeekday(date, time.Wednesday))
		}
	case "DE-ST": // Saxony-Anhalt
		if err := p.addCommonAndChristian(Epiphany); err != nil {
			return err
		}
		return addGermanReformationDay(p, 1517)
	case "DE-TH": // Thuringia
		if err := addGermanReformationDay(p, 1517); err != nil {
			return err
		}
		if p.year >= 2019 {
			return p.addFixed("worldChildrensDay", map[string]string{"de": "Weltkindertag"}, time.September, 20)
		}
	}
	return nil
}

func addGermanReformationDay(p *Provider, firstYear int) error {
	if p.year < firstYear {
		return nil
	}
	return p.addCommonAndChristian(ReformationDay)
}
