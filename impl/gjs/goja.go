package gjs

import (
	"github.com/ipsusila/ese"
)

const (
	ID = "goja"
)

type maker struct{}

func (maker) Make(opts ...ese.MakerOption) (ese.Engine, error) {
	return makeEngine(opts...)
}

func init() {
	ese.Register(ID, maker{})
}
