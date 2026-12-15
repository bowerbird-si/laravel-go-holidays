# Migrating from PHP

Map every azuyalabs/yasumi 2.13.0 class, method, filter, and exception to its Go equivalent in laravel-go-holidays.

## Quick mapping

| PHP (`azuyalabs/yasumi` 2.13.0) | Go (`github.com/bowerbird-si/laravel-go-holidays`) |
| --- | --- |
| `Yasumi::create('Belgium', 2026, 'nl_BE')` | `holidays.Create("Belgium", 2026, holidays.WithLocale("nl_BE"))` |
| `Yasumi::create('Belgium')` | `holidays.CreateForCurrentYear("Belgium")` |
| `Yasumi::createByISO3166_2('BE', 2026, 'nl_BE')` | `holidays.CreateByISO3166_2("BE", 2026, holidays.WithLocale("nl_BE"))` |
| `Yasumi::getProviders()` | `holidays.Providers()` |
| `Yasumi::getAvailableLocales()` | `holidays.AvailableLocales()` |
| `Yasumi::nextWorkingDay('BE', $date, 3)` | `holidays.NextWorkingDay("Belgium", date, 3)` |
| `Yasumi::prevWorkingDay('BE', $date, 3)` | `holidays.PrevWorkingDay("Belgium", date, 3)` |
| `$provider->getHolidays()` | `p.Holidays()` |
| `$provider->getHoliday('nationalDay')` | `p.Holiday("nationalDay")` |
| `$provider->getHolidayNames()` | `p.HolidayNames()` |
| `$provider->getHolidayDates()` | `p.HolidayDates()` |
| `count($provider)` | `p.Count()` |
| `$provider->isHoliday($date)` | `p.IsHoliday(date)` |
| `$provider->isWeekendDay($date)` | `p.IsWeekendDay(date)` |
| `$provider->isWorkingDay($date)` | `p.IsWorkingDay(date)` |
| `$provider->whenIs('nationalDay')` | `p.WhenIs("nationalDay")` |
| `$provider->whatWeekDayIs('nationalDay')` | `p.WhatWeekDayIs("nationalDay")` |
| `$provider->next('easter')` | `p.Next("easter")` |
| `$provider->previous('easter')` | `p.Previous("easter")` |
| `$provider->addHoliday($h)` / `removeHoliday($k)` | `p.AddHoliday(h)` / `p.RemoveHoliday(k)` |
| `$provider->between($start, $end, $equals)` | `p.Between(start, end, equals)` |
| `$provider->on($date)` | `p.On(date)` |
| `new OfficialHolidaysFilter($p->getIterator())` | `p.Official()` or `holidays.OfficialHolidaysFilter(p.Holidays())` |
| `new BankHolidaysFilter($p->getIterator())` | `p.Bank()` or `holidays.BankHolidaysFilter(p.Holidays())` |
| `new ObservedHolidaysFilter($p->getIterator())` | `p.Observed()` or `holidays.ObservedHolidaysFilter(p.Holidays())` |
| `new SeasonalHolidaysFilter($p->getIterator())` | `p.Seasonal()` or `holidays.SeasonalHolidaysFilter(p.Holidays())` |
| `new OtherHolidaysFilter($p->getIterator())` | `p.Other()` or `holidays.OtherHolidaysFilter(p.Holidays())` |
| `$holiday->getKey()` / `getType()` / `(string) $h` | `h.Key()` / `h.Type()` / `h.String()` |
| `$holiday->getName()` / `getName(['fr_BE'])` | `h.DisplayName()` / `h.Name("fr_BE")` |
| `$sub instanceof SubstituteHoliday` | `h.IsSubstitute()` or `sub, ok := h.AsSubstitute()` |
| `$sub->getSubstitutedHoliday()` | `h.SubstitutedHoliday()` |

## Before and after

PHP:

```php
$holidays = Yasumi::create('Belgium', 2026, 'nl_BE');
$official = new OfficialHolidaysFilter($holidays->getIterator());
$next = Yasumi::nextWorkingDay('Belgium', new DateTimeImmutable('2026-07-20'));
```

Go:

```go
be, err := holidays.Create("Belgium", 2026, holidays.WithLocale("nl_BE"))
if err != nil {
	return err
}
official := be.Official()
next, err := holidays.NextWorkingDay("Belgium", time.Date(2026, time.July, 20, 0, 0, 0, 0, time.UTC), 1)
if err != nil {
	return err
}
```

## Exception to sentinel error mapping

| PHP exception | Go sentinel error (`errors.Is`) |
| --- | --- |
| `Yasumi\Exception\ProviderNotFoundException` | `holidays.ErrProviderNotFound` |
| `Yasumi\Exception\InvalidYearException` | `holidays.ErrInvalidYear` |
| `Yasumi\Exception\UnknownLocaleException` | `holidays.ErrUnknownLocale` |
| `Yasumi\Exception\HolidayNotFoundException` | `holidays.ErrHolidayNotFound` |
| `Yasumi\Exception\MissingTranslationException` | `holidays.ErrMissingTranslation` |
| `\InvalidArgumentException` | `holidays.ErrInvalidArgument` |

## Deliberate Go differences

All 82 upstream Yasumi abilities have `covered` parity with PHP (`0` diverged rows). The Go API differs only in idiomatic shape:

- Errors are returned as values (`error` with `errors.Is` sentinels) instead of thrown exceptions.
- `Create` requires an explicit `year` integer (`1000..9999`); use `CreateForCurrentYear` for PHP's `$year = null` default.
- `Holiday` and `SubstituteHoliday` share a uniform `*Holiday` slice representation so callers can iterate without reflection, while `SubstituteHoliday` and `AsSubstitute()` expose substitute-specific accessors.
- Bundled translations are compiled into Go tables (`translations_gen.go`) rather than loaded from disk at runtime.
- `laravelholidays` adds Go-specific Laravel for Go integration (`Config`, `Service`, `WorkingDay()` validation rule, and `html/template` helpers) that upstream Yasumi does not ship.
