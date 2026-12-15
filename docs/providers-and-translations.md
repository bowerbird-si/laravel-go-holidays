# Providers and translations

Create any of the 159 built-in country and sub-region providers (plus the Czechia alias), resolve localized holiday names across 745 locales, and call movable-feast helpers directly.

## Creating a provider

Look up a provider by canonical name or ISO 3166-2 code:

```go
be, err := holidays.Create("Belgium", 2026, holidays.WithLocale("fr_BE"))
bavaria, err := holidays.Create("Germany/Bavaria", 2026, holidays.WithLocale("de_DE"))
bavariaByISO, err := holidays.CreateByISO3166_2("DE-BY", 2026, holidays.WithLocale("de_DE"))
czechia, err := holidays.Create("Czechia", 2026, holidays.WithLocale("cs_CZ"))
```

Both forward slashes (`"Germany/Bavaria"`) and PHP-style backslashes (`"Germany\\Bavaria"`) are accepted. Use `CreateForCurrentYear` or `CreateByISO3166_2ForCurrentYear` when you want the current calendar year.

Call `holidays.Providers()` for the full map of 159 ISO 3166-2 codes to provider names across 51 countries, and `holidays.AvailableLocales()` for all 745 supported locale identifiers.

### Year bounds and error handling

Every provider accepts years from `holidays.YearLowerBound` (`1000`) through `holidays.YearUpperBound` (`9999`). Check returned errors with `errors.Is`:

| Sentinel error | Trigger |
| --- | --- |
| `holidays.ErrProviderNotFound` | Unknown provider name, unknown ISO 3166-2 code, or non-provider names like `"AbstractProvider"` |
| `holidays.ErrInvalidYear` | Year `< 1000` or `> 9999` |
| `holidays.ErrUnknownLocale` | Locale not in `holidays.AvailableLocales()` |
| `holidays.ErrHolidayNotFound` | `WhenIs` or `WhatWeekDayIs` called with a key absent in that year |
| `holidays.ErrMissingTranslation` | `Holiday.Name(locales...)` found no match in the requested locales |
| `holidays.ErrInvalidArgument` | Blank holiday key, inverted `Between` date range, or substitute holiday on the same date as its original |

## Translations and fallback order

All 97 global translation files from `azuyalabs/yasumi` 2.13.0 are embedded in the binary with no runtime file I/O. Provider-specific translations (such as Belgium's `nationalDay` in `nl`, `fr`, `de`, and `en`, or South Korea's era-specific Korean names) override global entries.

- `h.DisplayName()` (or `h.Name()` with no arguments) expands the display locale to its parent locales, then checks `en_US`, `en`, and finally `_key` (returning the holiday key). For example, `nl_BE` checks `nl_BE` -> `nl` -> `en_US` -> `en` -> `_key`.
- `h.Name("fr_BE", "de_CH")` checks only the requested locales and their parents (`fr_BE`, `fr`, `de_CH`, `de`) and returns `holidays.ErrMissingTranslation` if none match. Pass `holidays.LocaleKey` (`"_key"`) as the last locale to fall back to the key instead.
- For a `SubstituteHoliday`, calling `h.Name()` with no arguments applies the localized pattern from `substituteHoliday` (such as `"{0} observed"` in `en_US`, `"{0} (substitute day)"` in `en`, or `"振替休日 ({0})"` in `ja`). Calling `h.Name(explicitLocales...)` matches PHP's `SubstituteHoliday::getName` behaviour: if no custom substitute name exists and none of the explicit locales define a substitute pattern, the holiday key (`"substituteHoliday:<key>"`) is returned.

## Movable-feast and common helpers

You can call Yasumi's Western Christian, Orthodox Christian, common, and DST helpers directly without instantiating a country provider:

- `CalculateEaster(year, tz)` (Julian `<= 1752`, Gregorian `> 1752`) and `CalculateOrthodoxEaster(year, tz)`
- `Easter`, `EasterMonday`, `GoodFriday`, `MaundyThursday`, `AscensionDay`, `Pentecost`, `PentecostMonday`, `CorpusChristi`, `AshWednesday`, `AllSaintsDay`, `AssumptionOfMary`, `Epiphany`, `StJosephsDay`, `StGeorgesDay`, `ReformationDay`, `ChristmasEve`, `ChristmasDay`, `SecondChristmasDay`, `ImmaculateConception`, `StStephensDay`, `StJohnsDay`, `Annunciation`
- `NewYearsDay`, `InternationalWorkersDay`, `StMartinsDay`, `InternationalWomensDay`, `NewYearsEve`, `ValentinesDay`, `WorldAnimalDay`, `FathersDay`, `MothersDay`, `VictoryInEuropeDay`, `ArmisticeDay`
- `SummerTime(year, tz, locale)` and `WinterTime(year, tz, locale)` (returns `nil` when a timezone has no DST transition in that year)

## Custom providers

Register custom country or company holiday calendars with `holidays.RegisterProvider`:

```go
err := holidays.RegisterProvider(holidays.ProviderDefinition{
	ID:       "ZZ-ACME",
	Name:     "AcmeCorp",
	Timezone: "Europe/Brussels",
	Sources:  []string{"https://example.test/holidays"},
	Init: func(p *holidays.Provider) error {
		h, err := holidays.NewYearsDay(p.Year(), p.Timezone(), p.Locale())
		if err != nil {
			return err
		}
		p.AddHoliday(h)
		return nil
	},
})
```
