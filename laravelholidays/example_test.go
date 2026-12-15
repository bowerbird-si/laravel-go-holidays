package laravelholidays_test

import (
	"bytes"
	"fmt"
	"html/template"
	"time"

	"github.com/bowerbird-si/laravel-go-holidays/laravelholidays"
)

func ExampleNewService() {
	svc, err := laravelholidays.NewService(laravelholidays.Config{
		Country:           "BE",
		Locale:            "nl_BE",
		WorkingDayMessage: laravelholidays.DefaultWorkingDayMessage,
	})
	if err != nil {
		panic(err)
	}

	name, ok, err := svc.HolidayName(time.Date(2026, time.July, 21, 0, 0, 0, 0, time.UTC))
	if err != nil {
		panic(err)
	}
	next, err := svc.NextWorkingDay(time.Date(2026, time.July, 20, 0, 0, 0, 0, time.UTC), 1)
	if err != nil {
		panic(err)
	}
	fmt.Println(ok, name, next.Format("2006-01-02"))
	// Output:
	// true Nationale feestdag 2026-07-22
}

func ExampleFuncMap() {
	svc, err := laravelholidays.NewService(laravelholidays.Config{
		Country:           "BE",
		Locale:            "fr_BE",
		WorkingDayMessage: laravelholidays.DefaultWorkingDayMessage,
	})
	if err != nil {
		panic(err)
	}

	tpl := template.Must(template.New("demo").Funcs(laravelholidays.FuncMap(svc)).Parse(
		`{{holiday_name "2026-07-21"}} ({{is_working_day "2026-07-21"}})`,
	))
	var out bytes.Buffer
	if err := tpl.Execute(&out, nil); err != nil {
		panic(err)
	}
	fmt.Println(out.String())
	// Output:
	// Fête nationale (false)
}
