package gjs

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/dop251/goja"
	"github.com/dop251/goja_nodejs/require"
	"github.com/ipsusila/ese"
	"github.com/ipsusila/pola"
)

type engine struct {
	sync.RWMutex
	env *environment
	reg *require.Registry
	opt Option
}

func makeEngine(opts ...ese.MakerOption) (ese.Engine, error) {
	// makeEngine
	eng := engine{
		env: newEnvironment(),
	}
	eng.defaultOption()
	for _, op := range opts {
		op(&eng)
	}
	eng.applyOption()

	return &eng, nil
}

func (e *engine) makeEnv() *environment {
	envi := newEnvironment()
	if e.reg != nil {
		e.reg.Enable(envi.Runtime)

		// enable core modules
		e.enableCoreModules(envi)
	}
	switch e.opt.FieldNameMapper {
	case UncapFieldNameMapper:
		envi.SetFieldNameMapper(goja.UncapFieldNameMapper())
	case TagFieldNameMapper:
		envi.SetFieldNameMapper(goja.TagFieldNameMapper(e.opt.TagMapperOption.Tag, e.opt.TagMapperOption.UncapMethod))
	}

	// TEST:
	if err := envi.Define("sleep", e.fnSleep); err != nil {
		panic("makeEnv error:" + err.Error())
	}

	return envi
}

func (e *engine) fnSleep(sec any) {
	// if string and valid duration format, use it
	if s, ok := sec.(string); ok {
		if d, err := time.ParseDuration(s); err == nil {
			time.Sleep(d)
			return
		}
	}

	// if convertible to float, use it
	if fv, ok := pola.ToFloat(sec); ok {
		ts := time.Duration(float64(time.Second) * fv)
		time.Sleep(ts)
	}
}

func (e *engine) prepareEnv() *environment {
	e.RLock()
	selfEnv := e.env
	e.RUnlock()

	var envi *environment
	if selfEnv == nil || selfEnv.doneRun {
		e.RLock()
		envi = e.makeEnv()
		e.RUnlock()
	} else {
		envi = selfEnv
	}

	return envi
}

func (e *engine) defaultOption() {
	e.Lock()
	e.opt.NodeCompatibility = true
	e.opt.FieldNameMapper = UncapFieldNameMapper
	e.opt.TagMapperOption.Tag = "json"
	e.opt.TagMapperOption.UncapMethod = true
	e.Unlock()
}

func (e *engine) enableCoreModules(envi *environment) {
	// core modules
	cores := slices.Collect(maps.Keys(coreModules))

	// remove excluded modules
	for _, exc := range e.opt.CoreModules.Excludes {
		cores = slices.DeleteFunc(cores, func(s string) bool {
			return s == exc
		})
	}

	// add included module
	for _, inc := range e.opt.CoreModules.Includes {
		if !slices.Contains(cores, inc) {
			cores = append(cores, inc)
		}
	}

	// apply enabler
	for _, mod := range cores {
		if fn, ok := coreModules[mod]; ok {
			fn(envi.Runtime)
		}
	}
}
func (e *engine) applyOption() {
	e.Lock()
	defer e.Unlock()

	// setup node compatibility
	if e.opt.NodeCompatibility {
		e.reg = new(require.Registry)
	} else {
		e.reg = nil
	}
	e.env = e.makeEnv()
}

func (e *engine) runScript(ret chan<- ese.ResWithErr, envi *environment, sc ese.Script) {
	src, err := sc.Source()
	if err != nil {
		ret <- ese.ResWithErr{Err: err}
		return
	}
	val, err := envi.RunScript(sc.Name(), src)
	if err != nil {
		ret <- ese.ResWithErr{Err: err}
	} else if val == nil {
		ret <- ese.ResWithErr{Res: ese.NewResult(envi)}
	} else {
		ret <- ese.ResWithErr{Res: ese.NewResult(envi, val.Export())}
	}
}

func (e *engine) Run(ctx context.Context, script ese.Script) (*ese.Result, error) {
	envi := e.prepareEnv()
	envi.ClearInterrupt()

	ret := make(chan ese.ResWithErr, 1)
	go e.runScript(ret, envi, script)
	for {
		select {
		case <-ctx.Done():
			slog.Debug("Execution canceled", "engine", ID)
			// interrupted
			err := ErrInterrupted
			if ce := ctx.Err(); ce != nil {
				err = fmt.Errorf("%w: %v", err, ce)
			}
			e.env.Interrupt(err.Error())

			return nil, err
		case rv := <-ret:
			envi.doneRun = true
			e.Lock()
			e.env = envi
			e.Unlock()

			return rv.Res, rv.Err
		}
	}
}
func (e *engine) Execute(ctx context.Context, script ese.Script, params map[string]any) (*ese.Result, error) {
	e.Lock()
	defer e.Unlock()

	envi := e.env
	envi.ClearInterrupt()
	for name, val := range params {
		if err := envi.Set(name, val); err != nil {
			return nil, err
		}
	}
	ret := make(chan ese.ResWithErr, 1)
	go e.runScript(ret, envi, script)
	for {
		select {
		case <-ctx.Done():
			// interrupted
			err := ErrInterrupted
			if ce := ctx.Err(); ce != nil {
				err = fmt.Errorf("%w: %v", err, ce)
			}
			e.env.Interrupt(err.Error())

			return nil, err
		case rv := <-ret:
			return rv.Res, rv.Err
		}
	}
}

func (e *engine) doCall(ctx context.Context, ret chan<- ese.ResWithErr, fn string, args ...any) {
	// avoid warning
	_ = ctx

	// clear any interrupt
	e.env.ClearInterrupt()
	sv, err := e.env.getValue(fn)
	if err != nil {
		ret <- ese.ResWithErr{Err: err}
		return
	}
	fc, ok := goja.AssertFunction(sv)
	if !ok {
		ret <- ese.ResWithErr{Err: fmt.Errorf("%w: %s", ErrInvalidCallable, fn)}
		return
	}
	vargs := make([]goja.Value, 0, len(args))
	for _, arg := range args {
		v := e.env.ToValue(arg)
		vargs = append(vargs, v)
	}
	res, err := fc(goja.Undefined(), vargs...)
	if err != nil {
		ret <- ese.ResWithErr{Err: err}
	} else if res == nil {
		ret <- ese.ResWithErr{Res: ese.NewResult(e.env)}
	} else {
		ret <- ese.ResWithErr{Res: ese.NewResult(e.env, res.Export())}
	}
}

func (e *engine) Call(ctx context.Context, fn string, args ...any) (*ese.Result, error) {
	e.RLock()
	defer e.RUnlock()

	ret := make(chan ese.ResWithErr, 1)
	go e.doCall(ctx, ret, fn, args...)

	for {
		select {
		case <-ctx.Done():
			// interrupted
			err := ErrInterrupted
			if ce := ctx.Err(); ce != nil {
				err = fmt.Errorf("%w: %v", err, ce)
			}
			e.env.Interrupt(err.Error())

			return nil, err
		case rv := <-ret:
			// finished
			return rv.Res, rv.Err
		}
	}
}
func (e *engine) Configure(conf pola.FormattedText) error {
	e.Lock()
	err := conf.Decode(&e.opt)
	e.Unlock()

	if err != nil {
		return err
	}
	e.applyOption()
	return nil
}

func (e *engine) Reset() ese.Environment {
	envi := e.makeEnv()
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
