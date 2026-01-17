package gen_test

import (
	"testing"

	"github.com/ipsusila/ese/impl/ank/gen"
	"github.com/stretchr/testify/assert"
)

func TestGenStdPackages(t *testing.T) {
	goVer := "1.23.0"
	rootPkgDir := "pkg"
	tgtPkgName := "std"
	err := gen.GenerateStdPackages(goVer, rootPkgDir, tgtPkgName)
	assert.NoError(t, err)
}

func TestGenCurrent(t *testing.T) {
	pkgVer := ""
	pkgImport := "github.com/ipsusila/ese/impl/ank/gen"
	pkgSrcDir := "."
	tgtOutPkgDir := "tst"
	tgtOutPkg := "usr"
	rootDirs := []string{}
	err := gen.GenerateCustomPackages(pkgVer, pkgImport, pkgSrcDir, tgtOutPkgDir, tgtOutPkg, rootDirs...)
	assert.NoError(t, err)
}
