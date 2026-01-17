package ank

import (
	"github.com/ipsusila/ese"
)

const (
	ID = "anko"
)

type maker struct{}

func (maker) Make(opts ...ese.MakerOption) (ese.Engine, error) {
	return makeEngine(opts...), nil
}

func init() {
	ese.Register(ID, maker{})
}
