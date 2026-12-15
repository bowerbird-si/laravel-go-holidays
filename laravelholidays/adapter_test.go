package laravelholidays_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	holidays "github.com/bowerbird-si/laravel-go-holidays"
	"github.com/bowerbird-si/laravel-go-holidays/laravelholidays"
)

func TestConfigValidationAndDefaults(t *testing.T) {
	cfg := laravelholidays.DefaultConfig()
	if cfg.Country != "US" || cfg.Locale != "en_US" || cfg.WorkingDayMessage == "" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("DefaultConfig().Validate(): %v", err)
	}

	badCountry := cfg
	badCountry.Country = "Atlantis"
	if err := badCountry.Validate(); !errors.Is(err, holidays.ErrProviderNotFound) {
		t.Errorf("bad country: got %v, want ErrProviderNotFound", err)
	}

	badLocale := cfg
	badLocale.Locale = "xx_YY"
	if err := badLocale.Validate(); !errors.Is(err, holidays.ErrUnknownLocale) {
		t.Errorf("bad locale: got %v, want ErrUnknownLocale", err)
	}

	badMsg := cfg
	badMsg.WorkingDayMessage = "   "
	if err := badMsg.Validate(); !errors.Is(err, holidays.ErrInvalidArgument) {
		t.Errorf("blank message: got %v, want ErrInvalidArgument", err)
	}

	// Nil package must fail registration cleanly
	var nilPkg *laravelholidays.Package
	if _, err := laravel.New(laravel.Options{
		Config:   laraveltest.Config(),
		Packages: []laravel.Package{nilPkg},
	}); err == nil {
		t.Error("expected error for nil *Package")
	}
}

func TestEnvConfiguration(t *testing.T) {
	t.Setenv("HOLIDAYS_COUNTRY", "BE")
	t.Setenv("HOLIDAYS_LOCALE", "nl_BE")
	t.Setenv("HOLIDAYS_WORKING_DAY_MESSAGE", ":attribute is geen werkdag.")

	var gotCfg laravelholidays.Config
	var gotName string
	app, err := laravel.New(laravel.Options{
		Config:   laraveltest.Config(),
		Packages: []laravel.Package{laravelholidays.New()},
		Routes: laravel.Routes{Bare: func(router *routing.Router, _ *config.Config) {
			router.Get("/check", func(r *web.Request) *web.Response {
				gotCfg = laravelholidays.ConfigFrom(r.Context())
				p, err := laravelholidays.ForYear(r.Context(), 2026)
				if err != nil {
					return web.Fail(err)
				}
				gotName = p.Holiday("nationalDay").DisplayName()
				return web.JSON(map[string]string{"name": gotName})
			})
		}},
	})
	if err != nil {
		t.Fatalf("laravel.New: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/check", nil)
	app.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /check: status %d, body %s", rec.Code, rec.Body.String())
	}
	if gotCfg.Country != "BE" || gotCfg.Locale != "nl_BE" || gotName != "Nationale feestdag" {
		t.Errorf("unexpected env config result: cfg=%+v name=%q", gotCfg, gotName)
	}
}

type deliveryForm struct {
	ShipDate string `json:"ship_date"`
}

func (f *deliveryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ShipDate, rule.Required, laravelholidays.WorkingDay()),
	)
}

func TestWorkingDayRuleInLaravelRoute(t *testing.T) {
	app, err := laravel.New(laravel.Options{
		Config: laraveltest.Config(),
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
				next, err := laravelholidays.NextWorkingDay(r.Context(), time.Date(2026, 7, 20, 0, 0, 0, 0, time.UTC), 1)
				if err != nil {
					return web.Fail(err)
				}
				return web.JSON(map[string]string{
					"ship_date": form.ShipDate,
					"next":      next.Format("2006-01-02"),
				})
			})
		}},
	})
	if err != nil {
		t.Fatalf("laravel.New: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	post := func(body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/shipments", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		app.ServeHTTP(rec, req)
		return rec
	}

	// Valid working day in Belgium (Wed 2026-07-22)
	okResp := post(`{"ship_date":"2026-07-22"}`)
	if okResp.Code != http.StatusOK {
		t.Fatalf("valid working day: status %d, body %s", okResp.Code, okResp.Body.String())
	}
	var payload map[string]string
	if err := json.Unmarshal(okResp.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["ship_date"] != "2026-07-22" || payload["next"] != "2026-07-22" {
		t.Errorf("unexpected response: %v", payload)
	}

	// Belgian National Day (Tue 2026-07-21) must fail with 422
	for _, badBody := range []string{
		`{"ship_date":"2026-07-21"}`, // public holiday
		`{"ship_date":"2026-07-18"}`, // Saturday
		`{"ship_date":"2026-07-19"}`, // Sunday
		`{"ship_date":"not-a-date"}`, // invalid date
		`{"ship_date":"0999-05-01"}`, // year out of bounds
	} {
		resp := post(badBody)
		if resp.Code != http.StatusUnprocessableEntity {
			t.Errorf("POST %s: status %d, want 422 (body %s)", badBody, resp.Code, resp.Body.String())
		}
	}
}

func TestWorkingDayRuleStandaloneCountryOverride(t *testing.T) {
	// Iran's weekend is Friday only: Saturday 2026-07-18 is a working day in Iran, Friday 2026-07-17 is not.
	r := laravelholidays.WorkingDay().Country("IR").Message("Choose a working day in Iran.")

	if err := r.Validate(t.Context(), validation.Field{Path: "date", Value: "2026-07-18", Present: true}); err != nil {
		t.Errorf("Iran Saturday should be a working day: %v", err)
	}
	err := r.Validate(t.Context(), validation.Field{Path: "date", Value: "2026-07-17", Present: true})
	var failure *validation.Failure
	if !errors.As(err, &failure) {
		t.Fatalf("Iran Friday should fail validation, got %v", err)
	}
	// Empty value passes (non-presence rule)
	if err := r.Validate(t.Context(), validation.Field{Path: "date", Value: "", Present: true}); err != nil {
		t.Errorf("empty string should pass non-presence rule: %v", err)
	}
}

func TestTemplateHelpers(t *testing.T) {
	svc, err := laravelholidays.NewService(laravelholidays.Config{
		Country:           "BE",
		Locale:            "nl_BE",
		WorkingDayMessage: laravelholidays.DefaultWorkingDayMessage,
	})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	const tplSrc = `holiday={{is_holiday "2026-07-21"}}|` +
		`working={{is_working_day "2026-07-21"}}|` +
		`weekend={{is_weekend_day "2026-07-18"}}|` +
		`name={{holiday_name "2026-07-21"}}|` +
		`us={{holiday_name "2026-07-04" "US"}}|` +
		`count={{len (holidays_in_year 2026)}}|` +
		`next={{(next_working_day "2026-07-20").Format "2006-01-02"}}|` +
		`prev={{(prev_working_day "2026-07-22").Format "2006-01-02"}}`

	tpl, err := template.New("holidays").Funcs(laravelholidays.FuncMap(svc)).Parse(tplSrc)
	if err != nil {
		t.Fatalf("Parse template: %v", err)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, nil); err != nil {
		t.Fatalf("Execute template: %v", err)
	}

	want := "holiday=true|working=false|weekend=true|name=Nationale feestdag|us=Independence Day|count=12|next=2026-07-22|prev=2026-07-20"
	if buf.String() != want {
		t.Errorf("template output:\n got: %s\nwant: %s", buf.String(), want)
	}
}

func TestServiceMethods(t *testing.T) {
	svc, err := laravelholidays.NewService(laravelholidays.Config{
		Country:           "BE",
		Locale:            "fr_BE",
		WorkingDayMessage: laravelholidays.DefaultWorkingDayMessage,
	})
	if err != nil {
		t.Fatal(err)
	}
	d := time.Date(2026, time.July, 21, 0, 0, 0, 0, time.UTC)
	if ok, err := svc.IsHoliday(d); err != nil || !ok {
		t.Errorf("IsHoliday = (%v, %v), want (true, nil)", ok, err)
	}
	if ok, err := svc.IsWorkingDay(d); err != nil || ok {
		t.Errorf("IsWorkingDay = (%v, %v), want (false, nil)", ok, err)
	}
	if name, ok, err := svc.HolidayName(d); err != nil || !ok || name != "Fête nationale" {
		t.Errorf("HolidayName = (%q, %v, %v), want (Fête nationale, true, nil)", name, ok, err)
	}
	if name, ok, err := svc.HolidayName(time.Date(2026, time.July, 22, 0, 0, 0, 0, time.UTC)); err != nil || ok || name != "" {
		t.Errorf("non-holiday HolidayName = (%q, %v, %v), want ('', false, nil)", name, ok, err)
	}
	if prev, err := svc.PrevWorkingDay(time.Date(2026, time.July, 22, 0, 0, 0, 0, time.UTC), 1); err != nil || prev.Format("2006-01-02") != "2026-07-20" {
		t.Errorf("PrevWorkingDay = (%v, %v), want 2026-07-20", prev, err)
	}

	// Custom provider that fails in 2026 but succeeds in 2027 must resolve cleanly via ForCountry.
	if err := holidays.RegisterProvider(holidays.ProviderDefinition{
		ID:       "ZZ-2027",
		Name:     "Year2027Only",
		Timezone: "UTC",
		Init: func(p *holidays.Provider) error {
			if p.Year() != 2027 {
				return errors.New("only supported in 2027")
			}
			h, err := holidays.NewYearsDay(p.Year(), p.Timezone(), p.Locale())
			if err != nil {
				return err
			}
			p.AddHoliday(h)
			return nil
		},
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { holidays.UnregisterProvider("Year2027Only") })

	p2027, err := svc.ForCountry("ZZ-2027", 2027)
	if err != nil || p2027.Count() != 1 {
		t.Errorf("ForCountry(ZZ-2027, 2027) = (%v, %v), want 1 holiday", p2027, err)
	}

	// FuncMap(nil) must return descriptive errors rather than panicking.
	nilTpl := template.Must(template.New("nil").Funcs(laravelholidays.FuncMap(nil)).Parse(`{{is_holiday "2026-07-21"}}`))
	var buf bytes.Buffer
	if err := nilTpl.Execute(&buf, nil); err == nil || !strings.Contains(err.Error(), "service is nil") {
		t.Errorf("FuncMap(nil) template execute = %v, want service is nil error", err)
	}
}
