package faker_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-faker"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	fmt.Println(faker.Version != "")
	// Output: true
}
