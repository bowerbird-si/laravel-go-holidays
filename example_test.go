package holidays_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-holidays"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	fmt.Println(holidays.Version != "")
	// Output: true
}
