package ese

import "errors"

var (
	ErrEmptyScript       = errors.New("empty script")
	ErrNoScript          = errors.New("no script provided")
	ErrScriptNotExist    = errors.New("script not exist")
	ErrNotFunction       = errors.New("symbol is not a function")
	ErrNotVmFunction     = errors.New("symbol is not a VM function")
	ErrArgCountMismatch  = errors.New("argument count mismatch")
	ErrInvalidSymbolName = errors.New("invalid symbol name")
)
