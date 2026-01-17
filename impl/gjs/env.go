package gjs

import (
	"errors"
	"fmt"

	"github.com/dop251/goja"
	"github.com/ipsusila/ese"
)

var _ ese.Environment = (*environment)(nil)

var (
	ErrInterrupted        = errors.New("execution interrupted")
	ErrVariableNotDefined = errors.New("variable not defined")
	ErrInvalidCallable    = errors.New("invalid function/callable")
)

type getter interface {
	Get(string) goja.Value
}

type environment struct {
	*goja.Runtime
	doneRun bool
}

func newEnvironment() *environment {
	env := environment{
		Runtime: goja.New(),
		doneRun: false,
	}
	return &env
}

func (e *environment) getValue(name string) (goja.Value, error) {
	return e.getValueFrom(e.Runtime, name)
}

func (e *environment) getValueFrom(g getter, name string) (goja.Value, error) {
	var val goja.Value
	ex := e.Try(func() {
		val = g.Get(name)
	})
	if ex != nil {
		return nil, ex
	} else if val == nil {
		return nil, fmt.Errorf("%w: `%s`", ErrVariableNotDefined, name)
	}
	return val, nil
}

func (e *environment) Define(name string, value any) error {
	return e.Set(name, value)
}

func (e *environment) DefineType(name string, aType any) error {
	// TODO:
	return nil
}

func (e *environment) Get(name string) (any, error) {
	val, err := e.getValueFrom(e.Runtime, name)
	if err != nil {
		return nil, err
	}
	return val.Export(), nil
}
func (e *environment) Remove(name string) (any, error) {
	obj := e.Runtime.GlobalObject()
	if obj == nil {
		return nil, fmt.Errorf("invalid runtime, global not defined")
	}

	val, err := e.getValueFrom(obj, name)
	if err != nil {
		return val, err
	}
	return val, obj.Delete(name)
}
func (e *environment) IsDefined(name string) bool {
	_, err := e.getValueFrom(e.Runtime, name)
	return err == nil
}

func (e *environment) Native() any {
	return e.Runtime
}
