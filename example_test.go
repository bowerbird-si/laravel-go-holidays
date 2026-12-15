package holidays_test

import (
	"fmt"
	"time"

	holidays "github.com/bowerbird-si/laravel-go-holidays"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	be, err := holidays.Create("Belgium", 2026, holidays.WithLocale("nl_BE"))
	if err != nil {
		panic(err)
	}
	fmt.Println(be.Count(), be.Holiday("nationalDay").String(), be.Holiday("nationalDay").DisplayName())

	next, err := holidays.NextWorkingDay("Belgium", time.Date(2026, time.July, 20, 0, 0, 0, 0, time.UTC), 1)
	if err != nil {
		panic(err)
	}
	fmt.Println(next.Format("2006-01-02"))
	// Output:
	// 12 2026-07-21 Nationale feestdag
	// 2026-07-22
}
