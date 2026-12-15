// Provenance: ported from azuyalabs/yasumi 2.13.0 (commit d2fa2136388e068b9501fb0a55ffcb11293af468), MIT License.

package holidays

import "time"

func init() {
	for _, region := range []struct {
		id   string
		name string
	}{
		{"AT", "Austria"},
		{"AT-1", "Austria/Burgenland"},
		{"AT-2", "Austria/Carinthia"},
		{"AT-3", "Austria/LowerAustria"},
		{"AT-5", "Austria/Salzburg"},
		{"AT-6", "Austria/Styria"},
		{"AT-7", "Austria/Tyrol"},
		{"AT-4", "Austria/UpperAustria"},
		{"AT-9", "Austria/Vienna"},
		{"AT-8", "Austria/Vorarlberg"},
	} {
		registerBuiltin(&ProviderDefinition{
			ID:       region.id,
			Name:     region.name,
			Timezone: "Europe/Vienna",
			Sources: []string{
				"https://en.wikipedia.org/wiki/Public_holidays_in_Austria",
				"https://de.wikipedia.org/wiki/Feiertage_in_%C3%96sterreich",
			},
			Init: initAustria,
		})
	}
}

func initAustria(p *Provider) error {
	if err := p.addCommonAndChristian(
		NewYearsDay,
		Epiphany,
		AssumptionOfMary,
		Easter,
		EasterMonday,
		InternationalWorkersDay,
		AscensionDay,
		feastWithType(Pentecost, TypeObservance),
		PentecostMonday,
		feastWithType(CorpusChristi, TypeOfficial),
		AllSaintsDay,
		ImmaculateConception,
		ChristmasDay,
		SecondChristmasDay,
	); err != nil {
		return err
	}
	if p.year >= 1955 {
		if err := p.addFixed("nationalDay", map[string]string{"de": "Nationalfeiertag"}, time.October, 26); err != nil {
			return err
		}
	}

	switch p.id {
	case "AT-1": // Burgenland
		return p.addCommonAndChristian(StMartinsDay)
	case "AT-2": // Carinthia
		if err := p.addCommonAndChristian(StJosephsDay); err != nil {
			return err
		}
		if p.year >= 1920 {
			return p.addFixed("plebisciteDay", nil, time.October, 10)
		}
	case "AT-3", "AT-9": // Lower Austria and Vienna
		if p.year >= 1136 {
			return p.addFixed("stLeopoldsDay", nil, time.November, 15)
		}
	case "AT-5": // Salzburg
		if p.year >= 710 {
			return p.addFixed("stRupertsDay", nil, time.September, 24)
		}
	case "AT-6", "AT-7", "AT-8": // Styria, Tyrol and Vorarlberg
		return p.addCommonAndChristian(StJosephsDay)
	case "AT-4": // Upper Austria
		if p.year >= 304 {
			return p.addFixed("stFloriansDay", nil, time.May, 4)
		}
	}
	return nil
}
