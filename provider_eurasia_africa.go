// Provenance: ported from azuyalabs/yasumi 2.13.0 (commit d2fa2136388e068b9501fb0a55ffcb11293af468), MIT License.

package holidays

import (
	"strconv"
	"time"
)

func init() {
	registerBuiltin(&ProviderDefinition{
		ID: "GE", Name: "Georgia", Timezone: "Asia/Tbilisi",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Georgia_(country)",
			"https://ka.wikipedia.org/wiki/%E1%83%A3%E1%83%A5%E1%83%9B%E1%83%94_%E1%83%93%E1%83%A6%E1%83%94%E1%83%94%E1%83%91%E1%83%98_%E1%83%A1%E1%83%90%E1%83%A5%E1%83%90%E1%83%A0%E1%83%97%E1%83%95%E1%83%94%E1%83%9A%E1%83%9D%E1%83%A8%E1%83%98",
			"https://xmf.wikipedia.org/wiki/%E1%83%9D%E1%83%A4%E1%83%98%E1%83%AA%E1%83%98%E1%83%90%E1%83%9A%E1%83%A3%E1%83%A0%E1%83%98_%E1%83%A3%E1%83%A5%E1%83%95%E1%83%98_%E1%83%93%E1%83%A6%E1%83%90%E1%83%9A%E1%83%94%E1%83%A4%E1%83%98_%E1%83%A1%E1%83%90%E1%83%A5%E1%83%9D%E1%83%A0%E1%83%97%E1%83%A3%E1%83%9D%E1%83%A1",
		},
		Init: initGeorgia,
	})
	registerBuiltin(&ProviderDefinition{
		ID: "RU", Name: "Russia", Timezone: "Europe/Moscow",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Russia",
			"https://ru.wikipedia.org/wiki/%D0%9F%D1%80%D0%B0%D0%B7%D0%B4%D0%BD%D0%B8%D0%BA%D0%B8_%D0%A0%D0%BE%D1%81%D1%81%D0%B8%D0%B8",
		},
		Init: initRussia,
	})
	registerBuiltin(&ProviderDefinition{
		ID: "UA", Name: "Ukraine", Timezone: "Europe/Kyiv",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Ukraine",
			"https://uk.wikipedia.org/wiki/%D0%9D%D0%B5%D1%80%D0%BE%D0%B1%D0%BE%D1%87%D1%96_%D0%B4%D0%BD%D1%96_%D0%B2_%D0%A3%D0%BA%D1%80%D0%B0%D1%97%D0%BD%D1%96",
			"https://zakon.rada.gov.ua/laws/show/322-08",
		},
		Init: initUkraine, AddHook: addUkraineHoliday,
	})
	registerBuiltin(&ProviderDefinition{
		ID: "TR", Name: "Turkey", Timezone: "Europe/Istanbul",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Turkey",
			"https://tr.wikipedia.org/wiki/T%C3%BCrkiye%27deki_resm%C3%AE_tatiller",
		},
		Init: initTurkey,
	})
	registerBuiltin(&ProviderDefinition{
		ID: "IR", Name: "Iran", Timezone: "Asia/Tehran",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Iran",
			"https://fa.wikipedia.org/wiki/%D8%AA%D8%B9%D8%B7%DB%8C%D9%84%D8%A7%D8%AA_%D8%B1%D8%B3%D9%85%DB%8C_%D8%AF%D8%B1_%D8%A7%DB%8C%D8%B1%D8%A7%D9%86",
		},
		Init: initIran,
	})
	registerBuiltin(&ProviderDefinition{
		ID: "UZ", Name: "Uzbekistan", Timezone: "Asia/Tashkent",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Uzbekistan",
			"https://lex.uz/docs/6257288",
			"https://lex.uz/docs/-142859",
			"https://lex.uz/docs/102240",
		},
		Init: initUzbekistan,
	})
	registerBuiltin(&ProviderDefinition{
		ID: "KE", Name: "Kenya", Timezone: "Africa/Nairobi",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_Kenya",
			"https://new.kenyalaw.org/akn/ke/act/1912/21/",
		},
		Init: initKenya,
	})
	registerBuiltin(&ProviderDefinition{
		ID: "ZA", Name: "SouthAfrica", Timezone: "Africa/Johannesburg",
		Sources: []string{
			"https://en.wikipedia.org/wiki/Public_holidays_in_South_Africa",
			"https://af.wikipedia.org/wiki/Lys_van_openbare_vakansiedae_in_Suid-Afrika",
			"https://zu.wikipedia.org/wiki/Amaholide_omphakathi_eNingizimu_Afrika",
		},
		Init: initSouthAfrica,
	})
}

type regionalFixedHoliday struct {
	key   string
	names map[string]string
	month time.Month
	day   int
	skip  bool
}

func addRegionalFixedHolidays(p *Provider, rules ...regionalFixedHoliday) error {
	for _, rule := range rules {
		if rule.skip {
			continue
		}
		if err := p.addFixed(rule.key, rule.names, rule.month, rule.day); err != nil {
			return err
		}
	}
	return nil
}

func initGeorgia(p *Provider) error {
	if err := p.addCommonAndChristian(NewYearsDay, InternationalWomensDay); err != nil {
		return err
	}
	easter, err := CalculateOrthodoxEaster(p.year, p.timezone)
	if err != nil {
		return err
	}
	if err := p.addDate("easter", nil, easter); err != nil {
		return err
	}
	return addRegionalFixedHolidays(p,
		regionalFixedHoliday{"secondDayOfNewYear", map[string]string{"en": "Second day of the New Year", "ka": "ბედობა"}, time.January, 2, false},
		regionalFixedHoliday{"orthodoxChristmasDay", map[string]string{"en": "Orthodox Christmas Day", "ka": "ქრისტეს შობა"}, time.January, 7, false},
		regionalFixedHoliday{"independenceDay", map[string]string{"en": "Independence Day", "ka": "საქართველოს დამოუკიდებლობის დღე"}, time.May, 26, p.year < 1918},
		regionalFixedHoliday{"mothersDay", nil, time.March, 3, false},
		regionalFixedHoliday{"unityDay", map[string]string{"en": "National Unity Day", "ka": "ეროვნული ერთიანობის დღე"}, time.April, 9, p.year < 1989},
		regionalFixedHoliday{"victoryDay", map[string]string{"en": "Day of Victory over Fascism", "ka": "ფაშიზმზე გამარჯვების დღე"}, time.May, 9, false},
		regionalFixedHoliday{"stAndrewsDay", map[string]string{"en": "Saint Andrew the First-Called Day", "ka": "წმინდა ანდრია პირველწოდებულის ხსენების დღე"}, time.May, 12, false},
		regionalFixedHoliday{"orthodoxEpiphanyDay", map[string]string{"en": "Orthodox Epiphany Day", "ka": "ნათლისღება"}, time.January, 19, false},
		regionalFixedHoliday{"mtskhetobaDay", map[string]string{"en": "Day of Svetitskhoveli Cathedral", "ka": "მცხეთობა"}, time.October, 14, false},
		regionalFixedHoliday{"stMarysDay", map[string]string{"en": "Saint Marys Day", "ka": "მარიამობა"}, time.August, 28, false},
		regionalFixedHoliday{"stGeorgesDay", map[string]string{"en": "Saint Georges Day", "ka": "გიორგობა"}, time.November, 23, false},
	)
}

func initRussia(p *Provider) error {
	if err := p.addCommonAndChristian(NewYearsDay); err != nil {
		return err
	}
	for _, day := range []int{2, 3, 4, 5, 6, 8} {
		names := map[string]string{"en": "New Year’s holidays", "ru": "Новогодние каникулы"}
		if err := p.addFixed("newYearHolidaysDay"+strconv.Itoa(day), names, time.January, day); err != nil {
			return err
		}
	}
	if err := addRegionalFixedHolidays(p,
		regionalFixedHoliday{"orthodoxChristmasDay", map[string]string{"en": "Orthodox Christmas Day", "ru": "Рождество"}, time.January, 7, false},
		regionalFixedHoliday{"defenceOfTheFatherlandDay", map[string]string{"en": "Defence of the Fatherland Day", "ru": "День защитника Отечества"}, time.February, 23, p.year < 1919},
	); err != nil {
		return err
	}
	if err := p.addCommonAndChristian(InternationalWomensDay); err != nil {
		return err
	}
	return addRegionalFixedHolidays(p,
		regionalFixedHoliday{"springAndLabourDay", map[string]string{"en": "Spring and Labour Day", "ru": "Праздник Весны и Труда"}, time.May, 1, false},
		regionalFixedHoliday{"victoryDay", map[string]string{"en": "Victory Day", "ru": "День Победы"}, time.May, 9, false},
		regionalFixedHoliday{"russiaDay", map[string]string{"en": "Russia Day", "ru": "День России"}, time.June, 12, p.year < 1990},
		regionalFixedHoliday{"unityDay", map[string]string{"en": "Unity Day", "ru": "День народного единства"}, time.November, 4, p.year < 2005},
	)
}

func initUkraine(p *Provider) error {
	newYear, err := NewYearsDay(p.year, p.timezone, p.locale)
	if err != nil {
		return err
	}
	// The initializer adds New Year's Day and Catholic Christmas without substitution.
	p.addHolidayRaw(newYear)
	if err := p.addCommonAndChristian(InternationalWorkersDay, InternationalWomensDay); err != nil {
		return err
	}
	easter, err := CalculateOrthodoxEaster(p.year, p.timezone)
	if err != nil {
		return err
	}
	if err := p.addDate("easter", nil, easter); err != nil {
		return err
	}
	if err := p.addDate("pentecost", nil, addDays(easter, 49)); err != nil {
		return err
	}

	victory, constitution, defender := 9, 28, 14
	if p.year >= 2024 {
		victory, constitution = 8, 15
	}
	if p.year >= 2023 {
		defender = 1
	}
	if err := addRegionalFixedHolidays(p,
		regionalFixedHoliday{"christmasDay", nil, time.January, 7, p.year >= 2024},
		regionalFixedHoliday{"secondInternationalWorkersDay", map[string]string{"uk": "День міжнародної солідарності трудящих", "ru": "День международной солидарности трудящихся"}, time.May, 2, p.year >= 2018},
		regionalFixedHoliday{"victoryDay", map[string]string{"uk": "День перемоги", "ru": "День победы"}, time.May, victory, p.year < 2015},
		regionalFixedHoliday{"constitutionDay", map[string]string{"uk": "День Конституції", "ru": "День Конституции"}, time.June, constitution, p.year < 1996},
		regionalFixedHoliday{"independenceDay", map[string]string{"uk": "День Незалежності", "ru": "День Независимости"}, time.August, 24, p.year < 1991},
		regionalFixedHoliday{"defenderOfUkraineDay", map[string]string{"uk": "День захисника України", "ru": "День Защитника Украины"}, time.October, defender, p.year < 2015},
	); err != nil {
		return err
	}
	if p.year >= 2017 {
		date, err := dateIn(p.year, time.December, 25, p.timezone)
		if err != nil {
			return err
		}
		holiday, err := NewHoliday("catholicChristmasDay", map[string]string{
			"uk": "Католицький день Різдва",
			"ru": "Католическое рождество",
		}, date, WithDisplayLocale(p.locale))
		if err != nil {
			return err
		}
		p.addHolidayRaw(holiday)
	}
	return nil
}

func addUkraineHoliday(p *Provider, h *Holiday) error {
	p.addHolidayRaw(h)
	if !p.IsWeekendDay(h.Date()) {
		return nil
	}
	sub, err := NewSubstituteHoliday(h, nil, nextWeekday(h.Date(), time.Monday), WithDisplayLocale(p.locale))
	if err != nil {
		return err
	}
	p.addHolidayRaw(sub.AsHoliday())
	return nil
}

func initTurkey(p *Provider) error {
	if err := p.addCommonAndChristian(NewYearsDay); err != nil {
		return err
	}
	sovereigntyName := "Ulusal Egemenlik Bayramı"
	if p.year >= 1981 {
		sovereigntyName = "Ulusal Egemenlik ve Çocuk Bayramı"
	}
	if err := addRegionalFixedHolidays(p,
		regionalFixedHoliday{"nationalSovereigntyDay", map[string]string{"tr": sovereigntyName}, time.April, 23, p.year < 1922},
		regionalFixedHoliday{"labourDay", map[string]string{"tr": "Emek ve Dayanışma Günü"}, time.May, 1, false},
		regionalFixedHoliday{"commemorationAtaturk", map[string]string{"tr": "Atatürk’ü Anma, Gençlik ve Spor Bayramı"}, time.May, 19, p.year < 1920},
		regionalFixedHoliday{"democracyDay", map[string]string{"tr": "Demokrasi ve Millî Birlik Günü"}, time.July, 15, p.year < 2017},
	); err != nil {
		return err
	}
	if p.year >= 1923 {
		holidayType := TypeOfficial
		if p.year < 1926 {
			holidayType = TypeObservance
		}
		if err := p.addFixed("victoryDay", map[string]string{"tr": "Zafer Bayramı"}, time.August, 30, holidayType); err != nil {
			return err
		}
	}
	if p.year >= 1924 {
		return p.addFixed("republicDay", map[string]string{"tr": "Cumhuriyet Bayramı"}, time.October, 29)
	}
	return nil
}

func initIran(p *Provider) error {
	for i := range 4 {
		if err := p.addFixed("nowruz"+strconv.Itoa(i+1), map[string]string{"en": "Nowruz", "fa": "نوروز"}, time.March, 21+i); err != nil {
			return err
		}
	}
	republicMonth, republicDay := time.April, 1
	if p.year == 2016 {
		republicMonth, republicDay = time.March, 31
	}
	return addRegionalFixedHolidays(p,
		regionalFixedHoliday{"islamicRepublicDay", map[string]string{"en": "Ruz e Jomhuri ye Eslami", "fa": "روز جمهوری اسلامی"}, republicMonth, republicDay, p.year < 1979},
		regionalFixedHoliday{"sizdahBedar", map[string]string{"en": "Sizdah be dar", "fa": "سیزده بدر"}, time.April, 2, false},
		regionalFixedHoliday{"deathOfKhomeini", map[string]string{"en": "Marg e Khomeini", "fa": "مرگ خمینی"}, time.June, 4, p.year < 1989},
		regionalFixedHoliday{"revoltOfKhordad15", map[string]string{"en": "Qiam e Panzdah e Khordad", "fa": "قیام ۱۵ خرداد"}, time.June, 5, p.year < 1979},
		regionalFixedHoliday{"anniversaryOfIslamicRevolution", map[string]string{"en": "Enqelab e Eslami", "fa": "انقلاب اسلامی پنجاه و هفت"}, time.February, 11, p.year < 1979},
		regionalFixedHoliday{"nationalizationOfTheIranianOilIndustry", map[string]string{"en": "Melli Shodan e Saneat e Naft", "fa": "ملی شدن صنعت نفت"}, time.March, 20, p.year < 1951},
	)
}

func initUzbekistan(p *Provider) error {
	if p.year < 1992 {
		return nil
	}
	if err := p.addCommonAndChristian(NewYearsDay, InternationalWomensDay); err != nil {
		return err
	}
	if err := addRegionalFixedHolidays(p,
		regionalFixedHoliday{"nowruz", map[string]string{"en": "Nowruz", "uz_Latn": "Navroʻz bayrami"}, time.March, 21, false},
		regionalFixedHoliday{"victoryDay", map[string]string{"en": "Victory Day", "uz_Latn": "Gʻalaba kuni"}, time.May, 9, p.year > 1998},
		regionalFixedHoliday{"dayOfRemembranceAndHonour", map[string]string{"en": "Day of Remembrance and Honour", "uz_Latn": "Xotira va qadrlash kuni"}, time.May, 9, p.year < 1999},
		regionalFixedHoliday{"independenceDay", map[string]string{"uz_Latn": "Mustaqillik kuni"}, time.September, 1, false},
		regionalFixedHoliday{"teachersDay", map[string]string{"en": "Teachers’ and Mentors’ Day", "uz_Latn": "Oʻqituvchi va murabbiylar kuni"}, time.October, 1, p.year < 1997},
		regionalFixedHoliday{"constitutionDay", map[string]string{"en": "Constitution Day", "uz_Latn": "Oʻzbekiston Respublikasi Konstitutsiyasi kuni"}, time.December, 8, p.year < 1993},
	); err != nil {
		return err
	}
	for _, holiday := range p.Holidays() {
		if holiday.String() < "2023-04-30" || !p.IsWeekendDay(holiday.Date()) {
			continue
		}
		date := addDays(holiday.Date(), 1)
		for !p.IsWorkingDay(date) {
			date = addDays(date, 1)
		}
		if err := p.addSub(holiday, nil, date); err != nil {
			return err
		}
	}
	return nil
}

func initKenya(p *Provider) error {
	y := p.year
	if y < 1964 {
		return nil
	}
	if err := p.addCommonAndChristian(NewYearsDay, InternationalWorkersDay, GoodFriday, EasterMonday, ChristmasDay, SecondChristmasDay); err != nil {
		return err
	}
	moiDay := (y >= 1989 && y <= 2009) || y == 2018 || y == 2019
	if err := addRegionalFixedHolidays(p,
		regionalFixedHoliday{"madarakaDay", map[string]string{"en": "Madaraka Day", "sw": "Siku ya Madaraka"}, time.June, 1, false},
		regionalFixedHoliday{"moiDay", map[string]string{"en": "Moi Day", "sw": "Siku ya Moi"}, time.October, 10, !moiDay},
		regionalFixedHoliday{"utamaduniDay", map[string]string{"en": "Utamaduni Day", "sw": "Siku ya Utamaduni"}, time.October, 10, y < 2020 || y > 2023},
		regionalFixedHoliday{"mazingiraDay", map[string]string{"en": "Mazingira Day", "sw": "Siku ya Mazingira"}, time.October, 10, y < 2024},
		regionalFixedHoliday{"kenyattaDay", map[string]string{"en": "Kenyatta Day", "sw": "Siku ya Kenyatta"}, time.October, 20, y > 2009},
		regionalFixedHoliday{"mashujaaDay", map[string]string{"en": "Mashujaa Day", "sw": "Siku ya Mashujaa"}, time.October, 20, y < 2010},
		regionalFixedHoliday{"jamhuriDay", map[string]string{"en": "Jamhuri Day", "sw": "Siku ya Jamhuri"}, time.December, 12, false},
	); err != nil {
		return err
	}
	for _, holiday := range p.Holidays() {
		if holiday.Date().Weekday() != time.Sunday {
			continue
		}
		date := addDays(holiday.Date(), 1)
		for p.IsHoliday(date) {
			date = addDays(date, 1)
		}
		if err := p.addSub(holiday, nil, date); err != nil {
			return err
		}
	}
	return nil
}

func initSouthAfrica(p *Provider) error {
	if p.year < 1994 {
		return nil
	}
	if err := p.addCommonAndChristian(NewYearsDay, InternationalWorkersDay, GoodFriday, ChristmasDay, SecondChristmasDay); err != nil {
		return err
	}
	if err := p.addFixed("humanRightsDay", map[string]string{"en": "Human Rights Day"}, time.March, 21); err != nil {
		return err
	}
	easter, err := CalculateEaster(p.year, p.timezone)
	if err != nil {
		return err
	}
	if err := p.addDate("familyDay", map[string]string{"en": "Family Day"}, addDays(easter, 1)); err != nil {
		return err
	}
	if err := addRegionalFixedHolidays(p,
		regionalFixedHoliday{"freedomDay", map[string]string{"en": "Freedom Day"}, time.April, 27, false},
		regionalFixedHoliday{"youthDay", map[string]string{"en": "Youth Day"}, time.June, 16, false},
		regionalFixedHoliday{"2016MunicipalElectionsDay", map[string]string{"en": "2016 Municipal Elections Day"}, time.August, 3, p.year != 2016},
		regionalFixedHoliday{"nationalWomensDay", map[string]string{"en": "National Women’s Day"}, time.August, 9, false},
		regionalFixedHoliday{"heritageDay", map[string]string{"en": "Heritage Day"}, time.September, 24, false},
		regionalFixedHoliday{"reconciliationDay", map[string]string{"en": "Day of Reconciliation"}, time.December, 16, false},
		regionalFixedHoliday{"substituteDayOfGoodwill", map[string]string{"en": "Day of Goodwill observed"}, time.December, 27, p.year != 2016},
	); err != nil {
		return err
	}
	for _, holiday := range p.Holidays() {
		if holiday.Date().Weekday() == time.Sunday {
			if err := p.addSub(holiday, nil, addDays(holiday.Date(), 1)); err != nil {
				return err
			}
		}
	}
	return nil
}
