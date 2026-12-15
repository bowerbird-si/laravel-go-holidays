# Cookbook

End-to-end recipes for common holiday and working-day tasks in Go services and Laravel for Go applications.

## 1. Belgian multilingual holiday list

**Goal:** Render Belgium's 10 official holidays in Dutch, French, and German (filtering out the 2 observance holidays).

```go
be, err := holidays.CreateByISO3166_2("BE", 2026, holidays.WithLocale("nl_BE"))
if err != nil {
	return err
}

for _, h := range be.Official().Holidays() {
	nl := h.DisplayName()
	fr, _ := h.Name("fr_BE")
	de, err := h.Name("de_BE")
	if errors.Is(err, holidays.ErrMissingTranslation) {
		de = h.Key()
	}
	fmt.Printf("%s  nl=%s | fr=%s | de=%s\n", h.String(), nl, fr, de)
}
```

**How it works and pitfalls:** Belgium marks Easter Sunday and Pentecost as `TypeObservance`, so `be.Official().Count()` is `10` while `be.Count()` is `12`. Calling `h.Name("de_BE")` explicitly returns `ErrMissingTranslation` for `armisticeDay` because Yasumi has no German translation for it; `h.DisplayName()` with `WithLocale("de_BE")` falls back to `"Armistice Day"` via `en_US`.

## 2. Calculate an SLA deadline across year boundaries

**Goal:** Compute a 10-working-day SLA due date starting in late December across New Year's Day and weekends.

```go
start := time.Date(2025, time.December, 22, 0, 0, 0, 0, time.UTC)
due, err := holidays.NextWorkingDay("USA", start, 10)
if err != nil {
	return err
}
fmt.Println(due.Format("2006-01-02"))
```

**How it works and pitfalls:** `NextWorkingDay` automatically creates the next year's provider when stepping from December 31 to January 1. If the calculation crosses past `9999-12-31`, it returns `holidays.ErrInvalidYear`.

## 3. Validate a shipment date in a Laravel for Go route

**Goal:** Reject weekends and Belgian public holidays with HTTP 422 on a JSON endpoint.

```go
type deliveryForm struct {
	ShipDate string `json:"ship_date"`
}

func (f *deliveryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ShipDate, rule.Required, laravelholidays.WorkingDay()),
	)
}

app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{
		laravelholidays.New(func(cfg *laravelholidays.Config) {
			cfg.Country = "Belgium"
			cfg.Locale = "nl_BE"
		}),
	},
	Routes: laravel.Routes{Bare: func(router *routing.Router, _ *config.Config) {
		router.Post("/shipments", func(r *web.Request) *web.Response {
			form, err := r.Validate[deliveryForm]()
			if err != nil {
				return web.Fail(err)
			}
			return web.JSON(map[string]string{"ship_date": form.ShipDate})
		})
	}},
})
```

**How it works and pitfalls:** `WorkingDay()` rejects malformed strings and years outside `1000..9999` as validation failures rather than server errors.

## 4. Render a holiday banner with html/template

**Goal:** Display a localized notice and next open day in a Go `html/template` view.

```go
svc, err := laravelholidays.NewService(laravelholidays.Config{
	Country:           "BE",
	Locale:            "fr_BE",
	WorkingDayMessage: laravelholidays.DefaultWorkingDayMessage,
})
if err != nil {
	return err
}

tpl := template.Must(template.New("banner").Funcs(laravelholidays.FuncMap(svc)).Parse(
	`{{holiday_name "2026-07-21"}} ({{is_working_day "2026-07-21"}})`,
))
var out bytes.Buffer
if err := tpl.Execute(&out, nil); err != nil {
	return err
}
// Output: Fête nationale (false)
```

**How it works and pitfalls:** When `laravelholidays.New(...)` is registered on a Laravel for Go application, all seven helpers are installed automatically via `app.ViewFuncs` without calling `FuncMap` by hand.

## 5. Inspect substitute holidays in USA or UK

**Goal:** Distinguish observed substitute days from the original holiday date.

```go
us, err := holidays.Create("USA", 2026)
if err != nil {
	return err
}
for _, h := range us.Holidays() {
	if sub, ok := h.AsSubstitute(); ok {
		fmt.Printf("%s substitutes %s (%s) -> %s\n",
			sub.String(),
			sub.SubstitutedHoliday().Key(),
			sub.SubstitutedHoliday().String(),
			sub.DisplayName(),
		)
	}
}
```

**How it works and pitfalls:** In 2026, July 4 falls on Saturday, so `substituteHoliday:independenceDay` falls on Friday `2026-07-03` with `DisplayName()` `"Independence Day observed"`. `us.Count()` counts the pair once.
