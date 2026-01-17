package ank

import (
	"context"
	"fmt"
	"log/slog"
	"reflect"
	"strings"
	"sync"

	"github.com/ipsusila/ese"
	"github.com/ipsusila/pola"
	"github.com/mattn/anko/core"
	"github.com/mattn/anko/env"
	"github.com/mattn/anko/vm"
)

var _ ese.Engine = (*engine)(nil)

var (
	typContext      = reflect.TypeOf((*context.Context)(nil)).Elem()
	typReflectValue = reflect.TypeOf(reflect.Value{})
	typIfaceArray   = reflect.TypeOf([]interface{}{})
)

type engine struct {
	sync.RWMutex
	envProto *environment
	env      *environment
	opt      Option
	extLut   *extLookup
}

func makeEngine(opts ...ese.MakerOption) *engine {
	eng := engine{env: newEnvironment()}
	eng.defaultOption()
	for _, op := range opts {
		op(&eng)
	}
	eng.applyOption()

	return &eng
}

func (e *engine) defaultOption() {
	e.Lock()
	defer e.Unlock()

	// setup default options
	e.opt.Debug = slog.Default().Enabled(context.Background(), slog.LevelDebug)
	e.opt.applied = false
	e.opt.Pkg.Core = true
	e.opt.Pkg.Lookup = true
	e.opt.Pkg.Packages = make(map[string]PkgFilter)
}

func (e *engine) withoutPackagesVersion(name, version string, packages ...string) {
	pkg := PkgFilter{
		Version:  version,
		Excludes: packages,
	}
	e.Lock()
	e.opt.Pkg.Packages[name] = pkg
	e.opt.applied = false
	e.Unlock()
}

func (e *engine) withPackagesVersion(name, version string, packages ...string) {
	pkg := PkgFilter{
		Version:  version,
		Includes: packages,
	}
	e.Lock()
	e.opt.Pkg.Packages[name] = pkg
	e.opt.applied = false
	e.Unlock()
}

func (e *engine) withDebug(debug ...bool) {
	dbg := true
	if len(debug) > 0 {
		dbg = debug[0]
	}
	e.Lock()
	e.opt.Debug = dbg
	e.Unlock()
}

func (e *engine) withCorePackage(core ...bool) {
	cp := true
	if len(core) > 0 {
		cp = core[0]
	}
	e.Lock()
	e.opt.Pkg.Core = cp
	e.opt.applied = false
	e.Unlock()
}

func (e *engine) withExternalLookup(lookup ...bool) {
	elu := true
	if len(lookup) > 0 {
		elu = lookup[0]
	}
	e.Lock()
	e.opt.Pkg.Lookup = elu
	e.opt.applied = false
	e.Unlock()
}

func (e *engine) withPackageConfiguration(name string, conf pola.FormattedText) {
	pkg := PkgFilter{}
	if err := conf.Decode(&pkg); err != nil {
		panic("Anko Engine configuration error:" + err.Error())
	}
	e.Lock()
	e.opt.Pkg.Packages[name] = pkg
	e.opt.applied = false
	e.Unlock()
}
func (e *engine) withOption(op Option) {
	op.applied = false
	if op.Pkg.Packages == nil {
		op.Pkg.Packages = make(map[string]PkgFilter)
	}

	e.Lock()
	e.opt = op
	e.Unlock()

	e.applyOption()
}

func (e *engine) Configure(conf pola.FormattedText) error {
	e.Lock()
	err := conf.Decode(&e.opt)
	e.opt.applied = false
	e.Unlock()

	if err != nil {
		return err
	}
	e.applyOption()
	return nil
}
func (e *engine) applyOption() {
	e.RLock()
	defer e.RUnlock()

	// Debug mode
	slog.Debug("Applying options",
		"applied", e.opt.applied,
		"engine", ID,
		"numPkgs", len(e.opt.Pkg.Packages),
		"numEnvPkgs", len(env.Packages),
		"core", e.opt.Pkg.Core,
		"lookup", e.opt.Pkg.Lookup,
	)

	// if done, ignore it
	if e.opt.applied {
		return
	}

	// Create base prototype enviromment
	envProto := newEnvironment()
	if e.opt.Pkg.Core {
		core.Import(envProto.Env)

		// TODO: remove some method, move to ExtLookup
		envProto.Remove("load")
		envProto.Remove("defined")
	}

	if e.opt.Pkg.Lookup {
		e.extLut = newExtLookup()
		envProto.SetExternalLookup(e.extLut)
	}
	e.envProto = envProto

	// Assign packages as needed
	var pkg *Pkg
	for name, filter := range e.opt.Pkg.Packages {
		if p := GetPackage(name, filter.Version); p != nil {
			p = p.Filter(&filter)
			if pkg == nil {
				pkg = p
			} else {
				pkg.Merge(p)
			}
		}
	}
	if pkg != nil {
		// TODO: should avoid global packages modification
		env.Packages = make(map[string]map[string]reflect.Value)
		env.PackageTypes = make(map[string]map[string]reflect.Type)
		pkg.AssignTo(env.Packages, env.PackageTypes)
	}
	e.opt.applied = true

	// create fresh environment
	e.env = &environment{doneRun: false, Env: envProto.Copy()}
}

func (e *engine) envForExtLookup(env *environment) {
	e.RLock()
	defer e.RUnlock()

	if elu := e.extLut; elu != nil {
		elu.withEnvironment(env)
	}
}

func (e *engine) runScript(ctx context.Context, envi *environment, op *vm.Options, script ese.Script) (any, error) {
	src, err := script.Source()
	if err != nil {
		return nil, err
	}
	res, err := vm.ExecuteContext(ctx, envi.Env, op, src)
	if err != nil {
		return nil, err
	}
	return res, nil
}
func (e *engine) prepareEnvironment(parent *environment) (*environment, *vm.Options) {
	e.RLock()
	debug := e.opt.Debug
	selfEnv := e.env
	e.RUnlock()

	// FIXME:
	// "load" and "defined" depend on "prototype environment"

	var envi *environment
	if parent != nil {
		envi = &environment{Env: parent.NewEnv()}
	} else {
		if selfEnv == nil || selfEnv.doneRun {
			e.RLock()
			envi = &environment{doneRun: false, Env: e.envProto.Copy()}
			e.RUnlock()
		} else {
			// use existing environment
			envi = selfEnv
		}
	}
	return envi, &vm.Options{Debug: debug}
}
func (e *engine) isVmFunction(ft reflect.Type) bool {
	// VM function signature is
	// func(Context, [ReflectValue, ReflectValue, ...]) (ReflectValue, ReflectValue)
	if ft.NumOut() != 2 || ft.NumIn() < 1 || ft.In(0) != typContext ||
		ft.Out(0) != typReflectValue || ft.Out(1) != typReflectValue {
		return false
	}

	if ft.NumIn() > 1 {
		if ft.IsVariadic() {
			if ft.In(ft.NumIn()-1) != typIfaceArray {
				return false
			}
		} else {
			if ft.In(ft.NumIn()-1) != typReflectValue {
				return false
			}
		}
		for i := 1; i < ft.NumIn()-1; i++ {
			if ft.In(i) != typReflectValue {
				return false
			}
		}
	}
	return true
}
func (e *engine) argBaseName(name string) string {
	// len(name) must be > 0 or panic
	base := byte('a')
	if base != name[0] {
		return string(base)
	}

	// check through a-z
	for base == name[0] {
		base++
	}
	if base > 'z' {
		return "_a"
	}
	return string(base)
}

func (e *engine) makeCallScript(funcName string, args ...any) (string, map[string]any, error) {
	e.RLock()
	fv, err := e.env.GetValue(funcName)
	e.RUnlock()

	if err != nil {
		return "", nil, err
	}

	// ensure function type
	if fv.Kind() != reflect.Func {
		return "", nil, ese.ErrNotFunction
	}

	// is vm function (?)
	ft := fv.Type()
	nIgnoreIn := 0
	if e.isVmFunction(fv.Type()) {
		// vm function has signature of (context, [arg1, arg2, ...]) (ret1, ret2)
		// ignore context arg when calculating the real number of input arg
		nIgnoreIn = 1
	}

	// Function pattern
	// func()		 - farg: 0, call-arg: 0
	// func(a)		 - farg: 1, call-arg: 1
	// func(a,b)	 - farg: 2, call-arg: 2
	// ---
	// func(a...)	 - farg: 1, call-arg: 0+
	// func(a, b...) - farg: 2, call-arg: 1+

	numArg := len(args)
	numCallIn := ft.NumIn() - nIgnoreIn
	numCallMin := numCallIn - 1
	if numCallIn <= 0 || (numCallIn == 1 && numArg == 0 && ft.IsVariadic()) {
		// call "myFunc()" when:
		// - no-func arg OR
		// - one-variadic-arg but NO call ARGS is given
		return funcName + "()", nil, nil
	}

	// Invalid if:
	// - num call ARGS is less than minimum, i.e. numIn-1 OR
	// - not variadic but
	if numArg < numCallMin || (!ft.IsVariadic() && numArg < numCallIn) {
		return "", nil, ese.ErrArgCountMismatch
	}

	// num call args
	numCallArgs := 0
	if ft.IsVariadic() {
		numCallArgs = numArg
	} else {
		// Non-variadic, must be equal to param count
		numCallArgs = numCallIn
	}

	// Create call script with pattern
	// myFunc(a1,a2) OR myFunc(a1,a2...)
	callArg := []string{}
	params := make(map[string]any)
	argBase := "__" + e.argBaseName(funcName)
	for i := range numCallArgs {
		argName := fmt.Sprint(argBase, i+1)
		callArg = append(callArg, argName)
		params[argName] = args[i]
	}

	// make functin call in the pattern
	// MyFunc(a1,a2) OR MyFunc(a1,a2...)
	fc := funcName + "(" + strings.Join(callArg, ",") + ")"
	return fc, params, nil
}

// NewUnpackResult create Result from given script return value.
// Possible values:
// 1. single instance
//   - nil
//   - error
//   - non error
//
// 2. array with no item
//   - equal to (1).nil
//
// 3. array with one item
//   - unpack then check as (1)
//
// 4. array with more than one items
//   - unpack item n-1 as (1)
//   - add the rest item to values
func (e *engine) unpackResult(envi *environment, v any) *ese.Result {
	rv := ese.Result{Env: envi}
	// 1. Arg is `nil`
	if v == nil {
		return &rv
	}

	// 2. Arg is `error`
	if err, ok := v.(error); ok {
		rv.Err = err
		return &rv
	}

	// 3. Try unpack to array
	if arr, ok := v.([]any); ok {
		n := len(arr)
		if n == 1 {
			// Has one item, [err] or [nil] or [*]
			if err, ok := arr[0].(error); ok {
				rv.Err = err
			} else if arr[0] != nil {
				rv.Values = append(rv.Values, arr[0])
			}
		} else if n > 1 {
			rest := arr[:n-1]
			last := arr[n-1]
			if err, ok := last.(error); ok {
				// assign error and the rest result
				rv.Err = err
				rv.Values = append(rv.Values, rest...)
			} else {
				rv.Values = append(rv.Values, arr...)
			}
		}
		return &rv
	}

	// 4. rv is single non nil, non-error value
	rv.Values = append(rv.Values, v)
	return &rv
}

// Run execute all the scripts with newly creted default environment
func (e *engine) Run(ctx context.Context, script ese.Script) (*ese.Result, error) {
	// Create new environment
	envi, op := e.prepareEnvironment(nil)
	e.envForExtLookup(envi)
	envi.withScript(script)

	// Redefine `load` and `defined`

	// Iterate over all the script and execute one-by-one
	// If any error, terminate the execution
	rv, err := e.runScript(ctx, envi, op, script)
	if err != nil {
		return nil, err
	}
	envi.doneRun = true

	// remember environment that holds
	// all the result of script execution
	e.Lock()
	e.env = envi
	e.Unlock()

	return e.unpackResult(envi, rv), nil
}

// Execute given script at new environment derived from default environment
func (e *engine) Execute(ctx context.Context, script ese.Script, params map[string]any) (*ese.Result, error) {
	// create environment within existing one
	e.RLock()
	parentEnv := e.env
	e.RUnlock()

	// prepare environment with
	envi, op := e.prepareEnvironment(parentEnv)

	//TODO: should execute in paralel (?)
	//e.Lock()
	//defer e.Unlock()

	for sym, val := range params {
		if err := envi.Define(sym, val); err != nil {
			return nil, err
		}
	}
	rv, err := e.runScript(ctx, envi, op, script)
	if err != nil {
		return nil, err
	}

	return e.unpackResult(envi, rv), nil
}
func (e *engine) Call(ctx context.Context, fn string, args ...any) (*ese.Result, error) {
	if fn == "" || strings.TrimSpace(fn) == "" {
		return nil, ese.ErrInvalidSymbolName
	}

	// create call script and then call execute
	script, params, err := e.makeCallScript(fn, args...)
	if err != nil {
		return nil, err
	}

	return e.Execute(ctx, ese.StringScript(script), params)
}

func (e *engine) Reset() ese.Environment {
	envi := &environment{doneRun: false, Env: e.envProto.Copy()}
	e.Lock()
	e.env = envi
	e.Unlock()

	return envi
}
func (e *engine) Environment() ese.Environment {
	e.RLock()
	defer e.RUnlock()

	return e.env
}
