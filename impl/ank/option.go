package ank

import (
	"strings"

	"github.com/ipsusila/ese"
	"github.com/ipsusila/pola"
)

// PkgOption stores package option for Anko scripting engine
type PkgOption struct {
	Core     bool                 `json:"core"`
	Lookup   bool                 `json:"lookup"`
	Packages map[string]PkgFilter `json:"packages"`
}

// Option stores available option for Anko engine
type Option struct {
	applied bool
	Debug   bool      `json:"debug"`
	Pkg     PkgOption `json:"pkg"`
}

// DefaultOption
func DefaultOption() Option {
	return Option{
		Debug: true,
		Pkg: PkgOption{
			Core:     true,
			Lookup:   true,
			Packages: make(map[string]PkgFilter),
		},
	}
}

func getNameVersion(namever string) (string, string) {
	var name, version string
	pos := strings.IndexByte(namever, '@')
	if pos == -1 {
		name = namever
		version = v0
	} else {
		name = namever[:pos]
		version = namever[pos+1:]
	}

	return name, version
}

func WithOption(op Option) ese.MakerOption {
	return func(e ese.Engine) {
		if eng, ok := e.(*engine); ok {
			eng.withOption(op)
		}
	}
}

func WithDebug(debug ...bool) ese.MakerOption {
	return func(e ese.Engine) {
		if eng, ok := e.(*engine); ok {
			eng.withDebug(debug...)
		}
	}
}

func WithCorePackage(core ...bool) ese.MakerOption {
	return func(e ese.Engine) {
		if eng, ok := e.(*engine); ok {
			eng.withCorePackage(core...)
		}
	}
}

func WithExternalLookup(lookup ...bool) ese.MakerOption {
	return func(e ese.Engine) {
		if eng, ok := e.(*engine); ok {
			eng.withExternalLookup(lookup...)
		}
	}
}

func WithPackages(namever string, pkgs ...string) ese.MakerOption {
	return func(e ese.Engine) {
		if eng, ok := e.(*engine); ok {
			name, version := getNameVersion(namever)
			eng.withPackagesVersion(name, version, pkgs...)
		}
	}
}

func WithoutPackages(namever string, pkgs ...string) ese.MakerOption {
	return func(e ese.Engine) {
		if eng, ok := e.(*engine); ok {
			name, version := getNameVersion(namever)
			eng.withoutPackagesVersion(name, version, pkgs...)
		}
	}
}

func WithStdPackages(pkgs ...string) ese.MakerOption {
	return func(e ese.Engine) {
		if eng, ok := e.(*engine); ok {
			eng.withPackagesVersion(StdPkgID, v0, pkgs...)
		}
	}
}

func WithoutStdPackages(pkgs ...string) ese.MakerOption {
	return func(e ese.Engine) {
		if eng, ok := e.(*engine); ok {
			eng.withoutPackagesVersion(StdPkgID, v0, pkgs...)
		}
	}
}

func WithPackageConfiguration(name string, conf pola.FormattedText) ese.MakerOption {
	return func(e ese.Engine) {
		if eng, ok := e.(*engine); ok {
			eng.withPackageConfiguration(name, conf)
		}
	}
}
