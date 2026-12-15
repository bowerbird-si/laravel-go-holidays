# Filters and working days

Filter holidays by classification or date range, understand substitute-holiday counting, and navigate working days across country-specific weekends, leap years, and year boundaries.

## Filtering holidays

Every `Provider` exposes chainable filter methods that return a `*holidays.HolidayList`:

- `p.Official()` (`TypeOfficial`)
- `p.Bank()` (`TypeBank`)
- `p.Observed()` (`TypeObservance`)
- `p.Seasonal()` (`TypeSeason`)
- `p.Other()` (`TypeOther`)
- `p.Between(start, end, equals...)` (inclusive by default; pass `false` for exclusive bounds)
- `p.On(date)`

Standalone filter functions (`OfficialHolidaysFilter`, `BankHolidaysFilter`, `ObservedHolidaysFilter`, `SeasonalHolidaysFilter`, `OtherHolidaysFilter`, `BetweenFilter`, `OnFilter`) work on any `[]*holidays.Holiday` slice.

```go
be, err := holidays.Create("Belgium", 2026)
if err != nil {
	return err
}

official := be.Official() // 10 official holidays in Belgium (Easter and Pentecost are observances)
spring, err := be.Between(
	time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC),
	time.Date(2026, time.May, 31, 0, 0, 0, 0, time.UTC),
)
if err != nil {
	return err
}
for key, h := range spring.All() {
	fmt.Println(key, h.String())
}
```

### Counting substitute holidays

In countries with substitute holidays (such as USA, United Kingdom, Japan, South Korea, Ireland, Australia, New Zealand, Kenya, South Africa, and Ukraine), `p.Count()` and `list.Count()` count a holiday and its substitute as one unique holiday, matching PHP's `AbstractProvider::count()` and `AbstractFilter::count()`.

Use `len(p.Holidays())` or `list.Len()` when you need the total number of calendar entries including separate substitute days.

## Day queries and non-standard weekends

A `Provider` answers three day-level questions:

- `p.IsHoliday(date)`: reports whether the calendar date `YYYY-MM-DD` matches any holiday in the provider (regardless of holiday type).
- `p.IsWeekendDay(date)`: checks the provider's country weekend rule from `holidays.WeekendData()`, defaulting to Saturday and Sunday. For example, Iran (`IR`) uses Friday only, India (`IN`) uses Sunday only, Afghanistan (`AF`) uses Thursday and Friday, and `AE`, `BH`, `DZ`, `EG`, `IL`, `IQ`, `JO`, `KW`, `LY`, `MA`, `OM`, `QA`, `SA`, `SD`, `SY`, `TN`, `YE` use Friday and Saturday.
- `p.IsWorkingDay(date)`: returns `true` when `date` is neither a holiday nor a weekend day.

## Working-day navigation

`NextWorkingDay` and `PrevWorkingDay` step calendar day by calendar day across weekends, holidays, leap days (`Feb 29`), and year boundaries:

```go
// Belgium: 2026-07-20 (Mon) -> skips National Day on Tue 2026-07-21 -> Wed 2026-07-22.
next, err := holidays.NextWorkingDay("Belgium", time.Date(2026, time.July, 20, 0, 0, 0, 0, time.UTC), 1)

// USA: 2026-07-06 (Mon) -> skips Sun Jul 5, Sat Jul 4, and observed Fri Jul 3 -> Thu 2026-07-02.
prev, err := holidays.PrevWorkingDay("USA", time.Date(2026, time.July, 6, 0, 0, 0, 0, time.UTC), 1)
```

- Calendar stepping advances civil dates day by day and normalizes nonexistent local wall times forward by the timezone offset delta (matching PHP's `DateInterval('P1D')`, including midnight DST gaps and skipped calendar days such as `Pacific/Apia` on `2011-12-30`).
- Passing `workingDays <= 0` returns `startDate` unchanged, matching PHP's `while ($workingDays > 0)` loop.
- Stepping past `9999-12-31` or before `1000-01-01` returns `holidays.ErrInvalidYear`.
