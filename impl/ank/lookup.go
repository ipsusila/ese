package ank

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
	"time"

	"github.com/ipsusila/pola"
	"github.com/mattn/anko/env"
	"github.com/mattn/anko/parser"
	"github.com/mattn/anko/vm"
)

type extLookup struct {
	sync.RWMutex
	env      *environment
	packages map[string]reflect.Value
	types    map[string]reflect.Type
}

func newExtLookup() *extLookup {
	el := &extLookup{
		packages: map[string]reflect.Value{
			"errors":  reflect.ValueOf(joinErrors),
			"error":   reflect.ValueOf(errors.New),
			"errorf":  reflect.ValueOf(fmt.Errorf),
			"print":   reflect.ValueOf(fmt.Print),
			"println": reflect.ValueOf(fmt.Println),
			"printf":  reflect.ValueOf(fmt.Printf),
			"scan":    reflect.ValueOf(fmt.Scan),
			"scanln":  reflect.ValueOf(fmt.Scanln),
			"scanf":   reflect.ValueOf(fmt.Scanf),
			"sleep":   reflect.ValueOf(sleepSec),
		},
		types: map[string]reflect.Type{
			"int16":  reflect.TypeOf(int16(1)),
			"uint16": reflect.TypeOf(uint16(1)),
			"int8":   reflect.TypeOf(int8(1)),
			"uint8":  reflect.TypeOf(uint8(1)),
		},
	}
	el.packages["include"] = reflect.ValueOf(el.load)
	el.packages["load"] = reflect.ValueOf(el.load)
	el.packages["defined"] = reflect.ValueOf(el.defined)

	return el
}

func joinErrors(errs ...any) error {
	if len(errs) == 0 {
		return nil
	}

	args := []error{}
	for _, v := range errs {
		if e, ok := v.(error); ok {
			args = append(args, e)
		} else if s, ok := v.(string); ok {
			args = append(args, errors.New(s))
		} else {
			args = append(args, fmt.Errorf("%v", v))
		}
	}
	return errors.Join(args...)
}

func sleepSec(sec any) {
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

func (l *extLookup) Get(symbol string) (reflect.Value, error) {
	l.RLock()
	v, ok := l.packages[symbol]
	l.RUnlock()

	// return error if symbol not found
	if !ok {
		return env.NilValue, fmt.Errorf("undefined symbol `%s`", symbol)
	}
	return v, nil
}
func (l *extLookup) Type(symbol string) (reflect.Type, error) {
	l.RLock()
	t, ok := l.types[symbol]
	l.RUnlock()

	if !ok {
		return env.NilType, fmt.Errorf("undefined type `%s`", symbol)
	}
	return t, nil
}

func (l *extLookup) withEnvironment(env *environment) {
	l.Lock()
	l.env = env
	l.Unlock()
}

func (l *extLookup) defined(s string) bool {
	l.RLock()
	env := l.env
	l.RUnlock()

	if env != nil {
		return env.IsDefined(s)
	}
	return false
}

func (l *extLookup) load(name string) any {
	l.RLock()
	env := l.env
	l.RUnlock()

	// env not defined
	if env == nil {
		return nil
	}

	body, err := env.load(name)
	if err != nil {
		panic(err)
	}
	scanner := new(parser.Scanner)
	scanner.Init(body)
	stmts, err := parser.Parse(scanner)
	if err != nil {
		if pe, ok := err.(*parser.Error); ok {
			pe.Filename = name
			panic(pe)
		}
		panic(err)
	}
	rv, err := vm.Run(env.Env, nil, stmts)
	if err != nil {
		panic(err)
	}
	return rv
}
