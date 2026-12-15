# Troubleshooting

Symptom, cause, and fix reference for year bounds, locale lookups, substitute holiday counts, DST transition dates, and 32-bit builds.

## `holidays.ErrInvalidYear` on `Create`, `Next`, `Previous`, or working-day navigation

- **Symptom:** `Create("Belgium", 0)` or `NextWorkingDay` near year 9999 returns `ErrInvalidYear`.
- **Cause:** Yasumi enforces `YearLowerBound = 1000` and `YearUpperBound = 9999`. Passing `0` to `Create` does not default to the current year.
- **Fix:** Use `CreateForCurrentYear` (or pass `time.Now().Year()`), and keep working-day queries within `1000-01-01` through `9999-12-31`.

## `holidays.ErrUnknownLocale` on valid-looking BCP-47 tag

- **Symptom:** Passing `"nl-BE"` (with a hyphen) returns `ErrUnknownLocale`.
- **Cause:** Yasumi validates locales against its 745 underscore-separated ICU locale identifiers (`"nl_BE"`, `"fr_BE"`, `"en_US"`, `"uz_Latn"`).
- **Fix:** Replace hyphens with underscores (`"nl_BE"`), or check `holidays.IsValidLocale(loc)` first.

## `SubstituteHoliday.Name("fr_FR")` returns `"substituteHoliday:<key>"`

- **Symptom:** Calling `sub.Name("fr_FR")` on a US substitute holiday returns `"substituteHoliday:independenceDay"` instead of `"Independence Day observed"`.
- **Cause:** This matches PHP's `SubstituteHoliday::getName(['fr_FR'])`, which checks only the explicit locales (not `en_US`) against the `substituteHoliday` pattern table; French has no entry in `substituteHoliday.php`.
- **Fix:** Call `sub.DisplayName()` (or `sub.Name()` with no arguments) to include the `en_US` fallback chain, or pass `"en_US"` as a fallback locale.

## `p.Count()` is smaller than `len(p.Holidays())`

- **Symptom:** For USA 2026 or Japan 2015, `p.Count()` is smaller than `len(p.Holidays())`.
- **Cause:** Matching PHP's `AbstractProvider::count()`, a holiday and its `SubstituteHoliday` are counted as one unique holiday.
- **Fix:** Use `p.Count()` for unique holidays and `len(p.Holidays())` for total calendar dates.

## `SummerTime` / `WinterTime` returns Saturday for `Australia/Sydney`

- **Symptom:** `SummerTime(2026, "Australia/Sydney", "en_US")` returns `2026-10-03` instead of local Sunday `2026-10-04`.
- **Cause:** Upstream Yasumi's `CommonHolidays::calculateSummerWinterTime` extracts the UTC calendar date of the timezone transition (`substr($transition['time'], 0, 10)`). For UTC+10, `02:00` Sunday local time is `16:00` Saturday UTC.
- **Fix:** This is intentional PHP parity. If you need local wall-clock DST dates, query `time.Location` transitions in local time directly.

## Nonexistent midnight DST dates (for example Brazil 1985-11-02)

- **Symptom:** Why does `Brazil` 1985 `allSoulsDay` have `Date().Hour() == 1` in `America/Fortaleza`?
- **Cause:** On `1985-11-02`, clocks in `America/Fortaleza` sprang forward from `00:00` to `01:00`. Go's raw `time.Date(..., 0, 0, 0, 0, loc)` resolves nonexistent midnight backward to `1985-11-01 23:00`, whereas PHP normalizes forward to `1985-11-02 01:00`.
- **Fix:** `NewHoliday` and all built-in providers step forward across midnight DST gaps so `String()` always returns `"1985-11-02"`.

## 32-bit (`GOARCH=386`) build with the Laravel adapter

- **Symptom:** Building `./laravelholidays/...` on 32-bit `GOARCH=386` fails inside `go.laravel.com/pagination`.
- **Cause:** `go.laravel.com v0.3.0`'s pagination package uses constants that overflow 32-bit `int`.
- **Fix:** The framework-free root package `github.com/bowerbird-si/laravel-go-holidays` builds and passes tests on 32-bit architectures; `kit.toml` excludes `./laravelholidays/...` from `test-386`.
