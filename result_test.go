package ese_test

import (
	"fmt"
	"testing"

	"github.com/ipsusila/ese"
)

func TestConvert(t *testing.T) {
	r := ese.Result{
		Values: []any{
			nil,
			"",
			1,
			11.0,
			true,
			"11",
			"125.0",
			"111.11",
		},
	}

	for i, v := range r.Values {
		i64 := r.Int(i, 1000)
		fmt.Printf("R[%d](%#v) Int> %d\n", i, v, i64)
	}

	fmt.Println()
	for i, v := range r.Values {
		f64 := r.Float(i, 123.123)
		fmt.Printf("R[%d](%#v) Float> %f\n", i, v, f64)
	}
}
