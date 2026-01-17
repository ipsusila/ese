package ext

import (
	"reflect"

	"github.com/mattn/go-isatty"
)

var valIsAtty = map[string]reflect.Value{
	"IsTerminal":       reflect.ValueOf(isatty.IsTerminal),
	"IsCygwinTerminal": reflect.ValueOf(isatty.IsCygwinTerminal),
}
