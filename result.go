package ese

import (
	"fmt"
	"strings"

	"github.com/ipsusila/pola"
)

// Result holds run/execution/call result
type Result struct {
	Values []any
	Err    error
	Env    RoEnvironment
}

type ResWithErr struct {
	Res *Result
	Err error
}

// NewResult create Result with given values
func NewResult(env RoEnvironment, vals ...any) *Result {
	return &Result{
		Values: vals,
		Env:    env,
	}
}

// NewErrorResult create Result with error and given values
func NewErrorResult(env RoEnvironment, err error, vals ...any) *Result {
	return &Result{
		Values: vals,
		Err:    err,
		Env:    env,
	}
}

func (r *Result) IsNil() bool {
	return len(r.Values) == 0 && r.Err == nil
}

func (r *Result) IsSuccess() bool {
	return r.Err == nil
}
func (r *Result) IsError() bool {
	return r.Err != nil
}

// Get retrieve value at given index
func (r *Result) Get(i int) (any, bool) {
	if n := len(r.Values); n > 0 {
		if i < 0 {
			// negative index
			i += n
		}
		if i >= 0 && i < n {
			return r.Values[i], true
		}
	}
	return nil, false
}
func (r *Result) String() string {
	if r.IsNil() {
		return "<nil>"
	}

	sb := strings.Builder{}
	fmt.Fprint(&sb, "[res] {")
	for i, rv := range r.Values {
		if i == 0 {
			fmt.Fprintf(&sb, "`%#v`", rv)
		} else {
			fmt.Fprintf(&sb, ", `%#v`", rv)
		}
	}
	fmt.Fprintln(&sb, "}")

	// Has error?
	if err := r.Err; err != nil {
		fmt.Fprintf(&sb, "[err] `%v`\n", r.Err)
	}

	return sb.String()
}

// Int convert value at given index to int64,
// or return default `def` if is not convertible
// or value at index i is not exist.
// If i < 0, than the index is relative to len.
func (r *Result) Int(i int, def ...int64) int64 {
	dv := int64(0)
	if len(def) > 0 {
		dv = def[0]
	}
	if rv, ok := r.Get(i); ok {
		if v, ok := pola.ToInt(rv); ok {
			return v
		}
	}
	return dv
}

// Float convert value at given index to float64,
// or return default `def` if is not convertible
// or value at index i is not exist.
// If i < 0, than the index is relative to len.
func (r *Result) Float(i int, def ...float64) float64 {
	dv := 0.0
	if len(def) > 0 {
		dv = def[0]
	}
	if rv, ok := r.Get(i); ok {
		if v, ok := pola.ToFloat(rv); ok {
			return v
		}
	}
	return dv
}

// Map return result at given position as map.
// If index `i` is not given, first result will be used, i.e. i=0
func (r *Result) Map(i ...int) map[string]any {
	idx := 0
	if len(i) > 0 {
		idx = i[0]
	}
	if rv, ok := r.Get(idx); ok {
		if m, ok := rv.(map[string]any); ok {
			return m
		}
	}
	return nil
}
