// File: "example_test.go"

package duration_test

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/azorg/cterm/pkg/duration"
)

func ExampleDuration_MarshalJSON() {
	type Config struct {
		Timeout duration.Duration `json:"timeout"`
	}

	cfg := Config{
		Timeout: duration.TD(1500 * time.Millisecond),
	}

	data, _ := json.MarshalIndent(cfg, "", "  ")
	fmt.Println(string(data))
	// Output:
	// {
	//   "timeout": "1.5s"
	// }
}

// EOF: "example_test.go"
