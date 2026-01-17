package ank

import (
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/ipsusila/pola"
	"golang.org/x/mod/semver"
)

const (
	StdPkgID = "std"
	ExtPkgID = "ext"
	v0       = "v0.0.0"
)

var (
	pkgManager = pola.NewSyncRegistry[string, []*Pkg]()
)

type Pkg struct {
	sync.RWMutex
	name     string
	version  string
	desc     string
	wrapper  bool
	packages map[string]map[string]reflect.Value
	types    map[string]map[string]reflect.Type
}

type PkgFilter struct {
	Version  string   `json:"version"`
	Includes []string `json:"includes"`
	Excludes []string `json:"excludes"`
}

// RegisterPackage register a package so that it can be imported from engine
func RegisterPackage(pkg *Pkg) {
	if pkg.version == "" {
		pkg.version = v0
	}
	if !semver.IsValid(pkg.version) {
		panic("Invalid package version:" + pkg.version + ", for package:" + pkg.name)
	}
	name := pkg.Name()
	if !pkgManager.Exists(name) {
		pkgManager.MustRegister(name, []*Pkg{pkg})
		return
	}

	// get same version, if found merge it
	merged := false
	pkgs := pkgManager.MustGet(name)
	for _, p := range pkgs {
		if p.version == pkg.version {
			p.Merge(pkg)
			merged = true
		}
	}

	// if not merged, append the new package and re-sort
	if !merged {
		pkgs = append(pkgs, pkg)
		slices.SortFunc(pkgs, func(a *Pkg, b *Pkg) int {
			return semver.Compare(b.version, a.version)
		})
	}

	pkgManager.MustRegister(name, pkgs)
}

// GetPackage for given name and optionally version
func GetPackage(name string, version ...string) *Pkg {
	if !pkgManager.Exists(name) {
		return nil
	}
	pkgs := pkgManager.MustGet(name)
	if len(pkgs) == 0 {
		return nil
	}

	// version is not specified
	if len(version) == 0 || strings.TrimSpace(version[0]) == "" {
		return pkgs[0]
	}

	// exact version match
	ver := version[0]
	for _, p := range pkgs {
		if p.version == ver {
			return p
		}
	}

	// Try prefix match. ver is 1.8 -> match to 1.8.1, 1.8.2 etc
	verPfx := ver + "."
	for _, p := range pkgs {
		if strings.HasPrefix(p.version, verPfx) {
			return p
		}
	}

	return nil
}

// NewPackageVersion create package with given version and optionally a description text
func NewPackageVersion(name, version string, desc ...string) *Pkg {
	pkg := Pkg{
		name:     name,
		version:  version,
		wrapper:  false,
		packages: make(map[string]map[string]reflect.Value),
		types:    make(map[string]map[string]reflect.Type),
	}
	if len(desc) > 0 {
		pkg.desc = desc[0]
	}

	return &pkg
}

// NewPackage create package without version information and optionally a description text
func NewPackage(name string, desc ...string) *Pkg {
	return NewPackageVersion(name, v0, desc...)
}

// WrapPackage wrap existing package and types definition
func WrapPackage(packages map[string]map[string]reflect.Value, types map[string]map[string]reflect.Type) *Pkg {
	return &Pkg{
		wrapper:  true,
		packages: packages,
		types:    types,
	}
}

func (p *Pkg) Name() string {
	p.RLock()
	defer p.RUnlock()

	return p.name
}
func (p *Pkg) Version() string {
	p.RLock()
	defer p.RUnlock()

	return p.version
}
func (p *Pkg) Description() string {
	p.RLock()
	defer p.RUnlock()

	return p.desc
}
func (p *Pkg) Packages() map[string]map[string]reflect.Value {
	p.RLock()
	defer p.RUnlock()

	return p.packages
}
func (p *Pkg) Types() map[string]map[string]reflect.Type {
	p.RLock()
	defer p.RUnlock()

	return p.types
}

func (p *Pkg) Add(name string, val map[string]reflect.Value, typ map[string]reflect.Type) {
	p.Lock()
	defer p.Unlock()

	if len(val) > 0 {
		p.packages[name] = val
	}

	if len(typ) > 0 {
		p.types[name] = typ
	}
}

func (p *Pkg) Clone() *Pkg {
	p.RLock()
	defer p.RUnlock()

	other := Pkg{
		name:     p.name,
		version:  p.version,
		desc:     p.desc,
		wrapper:  false,
		packages: make(map[string]map[string]reflect.Value),
		types:    make(map[string]map[string]reflect.Type),
	}
	for key, mrv := range p.packages {
		m := make(map[string]reflect.Value)
		for k, rv := range mrv {
			m[k] = rv
		}
		other.packages[key] = m
	}

	for key, mrt := range p.types {
		m := make(map[string]reflect.Type)
		for k, rt := range mrt {
			m[k] = rt
		}
		other.types[key] = m
	}

	return &other
}
func (p *Pkg) Clear() {
	p.Lock()
	if p.wrapper {
		for key := range p.packages {
			delete(p.packages, key)
		}
		for key := range p.types {
			delete(p.types, key)
		}
	} else {
		p.packages = make(map[string]map[string]reflect.Value)
		p.types = make(map[string]map[string]reflect.Type)
	}
	p.Unlock()
}

func (p *Pkg) Merge(other *Pkg) {
	p.Lock()
	defer p.Unlock()

	other.RLock()
	for k, v := range other.packages {
		p.packages[k] = v
	}
	for k, v := range other.types {
		p.types[k] = v
	}
	other.RUnlock()
}

func (p *Pkg) CopyTo(dest *Pkg) {
	p.RLock()
	defer p.RUnlock()

	dest.Lock()
	for k, v := range p.packages {
		dest.packages[k] = v
	}
	for k, v := range p.types {
		dest.types[k] = v
	}
	dest.Unlock()
}

func (p *Pkg) AssignTo(packages map[string]map[string]reflect.Value, types map[string]map[string]reflect.Type) {
	p.RLock()
	defer p.RUnlock()

	for key, pkg := range p.packages {
		packages[key] = pkg
	}
	for key, typ := range p.types {
		types[key] = typ
	}
}

func (p *Pkg) Include(names ...string) *Pkg {
	p.RLock()
	defer p.RUnlock()

	pkgs := make(map[string]map[string]reflect.Value)
	typs := make(map[string]map[string]reflect.Type)
	for _, name := range names {
		if pk, ok := p.packages[name]; ok {
			pkgs[name] = pk
		}
		if pt, ok := p.types[name]; ok {
			typs[name] = pt
		}
	}

	return WrapPackage(pkgs, typs)
}

func (p *Pkg) Exclude(names ...string) *Pkg {
	p.RLock()
	defer p.RUnlock()

	exNames := make(map[string]int)
	for _, name := range names {
		exNames[name] = 1
	}

	pkgs := make(map[string]map[string]reflect.Value)
	typs := make(map[string]map[string]reflect.Type)
	for k, p := range p.packages {
		if _, ok := exNames[k]; ok {
			continue
		}
		pkgs[k] = p
	}

	for k, t := range p.types {
		if _, ok := exNames[k]; ok {
			continue
		}
		typs[k] = t
	}

	return WrapPackage(pkgs, typs)
}
func (p *Pkg) Filter(filter *PkgFilter) *Pkg {
	if len(filter.Includes) > 0 {
		return p.Include(filter.Includes...)
	} else if len(filter.Excludes) > 0 {
		return p.Exclude(filter.Excludes...)
	}
	return p
}
