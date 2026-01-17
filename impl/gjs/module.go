package gjs

import (
	"github.com/dop251/goja"
	"github.com/dop251/goja_nodejs/buffer"
	"github.com/dop251/goja_nodejs/console"
	"github.com/dop251/goja_nodejs/process"
	"github.com/dop251/goja_nodejs/url"
)

const (
	modConsole = "console"
	modUrl     = "url"
	modBuffer  = "buffer"
	modProcess = "process"
)

var (
	coreModules = map[string]func(r *goja.Runtime){
		modConsole: console.Enable,
		modUrl:     url.Enable,
		modBuffer:  buffer.Enable,
		modProcess: process.Enable,
	}
)
