package ank

import (
	"io/fs"

	"github.com/ipsusila/ese"
	"github.com/ipsusila/pola"
	"github.com/mattn/anko/env"
)

var _ ese.Environment = (*environment)(nil)

type environment struct {
	*env.Env
	doneRun bool
	loc     fs.FS
}

func newEnvironment() *environment {
	return &environment{Env: env.NewEnv(), doneRun: false}
}

// Remove implements ese.Environment.
func (e *environment) Remove(name string) (any, error) {
	v, err := e.Get(name)
	if err != nil {
		return v, err
	}
	e.Delete(name)
	return v, nil
}

func (e *environment) IsDefined(name string) bool {
	_, err := e.Get(name)
	return err == nil
}

func (e *environment) Native() any {
	return e.Env
}

func (e *environment) withScript(sc ese.Script) {
	if loc, err := sc.Location(); err == nil {
		e.loc = loc
	}
}

func (e *environment) load(name string) (string, error) {
	lf := e.loc
	if lf == nil {
		l, err := pola.CurrentDirFS()
		if err != nil {
			return "", err
		}
		lf = l
	}

	content, err := fs.ReadFile(lf, name)
	if err != nil {
		return "", err
	}

	return string(content), nil
}
