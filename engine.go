package ese

import (
	"context"

	"github.com/ipsusila/pola"
)

var (
	makers = pola.NewSyncRegistry[string, Maker]()
)

// RoEnvironment for read-only access predefiend symbols/values
type RoEnvironment interface {
	Get(name string) (any, error)
	IsDefined(name string) bool
}

// Environment stores information needed for executing script
type Environment interface {
	RoEnvironment
	Define(name string, value any) error
	DefineType(name string, aType any) error
	Set(name string, value any) error
	Remove(name string) (any, error)
	Native() any
}

// Engine will executes given script
type Engine interface {
	Run(ctx context.Context, script Script) (*Result, error)
	Execute(ctx context.Context, script Script, params map[string]any) (*Result, error)
	Call(ctx context.Context, fn string, args ...any) (*Result, error)
	Configure(conf pola.FormattedText) error
	Environment() Environment
	Reset() Environment
}

// MakerOption specify option when building the scripting engine
type MakerOption func(e Engine)

// Maker is constructor for Environment and Engine
type Maker interface {
	Make(opts ...MakerOption) (Engine, error)
}

// Register maker with given name, or panic
func Register(id string, maker Maker) {
	makers.MustRegister(id, maker)
}

// NewEngine create script engine with given options
func NewEngine(id string, opts ...MakerOption) (Engine, error) {
	maker := makers.MustGet(id)
	return maker.Make(opts...)
}

// WithConfiguration specify configuration string/or file as MakerOption
func WithConfiguration(conf pola.FormattedText) MakerOption {
	return func(e Engine) {
		if err := e.Configure(conf); err != nil {
			panic("Engine configuration error:" + err.Error())
		}
	}
}
