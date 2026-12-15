// Provenance: ported from azuyalabs/yasumi 2.13.0
// (commit d2fa2136388e068b9501fb0a55ffcb11293af468), MIT License.
// Upstream file: src/Yasumi/Provider/Belgium.php.

package holidays

import "time"

func init() {
	registerBuiltin(&ProviderDefinition{
		ID:       "BE",
		Name:     "Belgium",
		Timezone: "Europe/Brussels",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Belgium",
		},
		Init: initBelgium,
	})
}

func initBelgium(p *Provider) error {
	if err := p.addCommonAndChristian(
		NewYearsDay,
		InternationalWorkersDay,
	); err != nil {
		return err
	}
	if err := p.add(Easter(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.addCommonAndChristian(
		EasterMonday,
		AscensionDay,
	); err != nil {
		return err
	}
	if err := p.add(Pentecost(p.year, p.timezone, p.locale, TypeObservance)); err != nil {
		return err
	}
	if err := p.addCommonAndChristian(
		PentecostMonday,
		ChristmasDay,
		AllSaintsDay,
		AssumptionOfMary,
		ArmisticeDay,
	); err != nil {
		return err
	}
	return p.addFixed("nationalDay", map[string]string{
		"de": "Nationalfeiertag",
		"en": "Belgian National Day",
		"fr": "Fête nationale",
		"nl": "Nationale feestdag",
	}, time.July, 21)
}
