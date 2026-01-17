package gen

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/ipsusila/pola"
)

type pkgItem struct {
	importPath string
	expValue   string
	expType    string
}

type pkgGen struct {
	isStd      bool
	outDir     string
	outPkgName string
	hints      *pola.GoPackageHints
}

func newPkgGen(isStd bool, hints *pola.GoPackageHints, outDir, tgtPkgName string) *pkgGen {
	return &pkgGen{
		isStd:      isStd,
		hints:      hints,
		outDir:     outDir,
		outPkgName: tgtPkgName,
	}
}

func (g *pkgGen) generateInit(items []pkgItem) error {
	fname := g.outPkgName + "_pkg.go"
	fname = filepath.Join(g.outDir, fname)
	fd, err := os.Create(fname)
	if err != nil {
		return err
	}
	defer fd.Close()

	// generate list of items
	var sb strings.Builder
	for _, item := range items {
		fmt.Fprintf(&sb, "\tpkg.Add(\"%s\", %s, %s)\n", item.importPath, item.expValue, item.expType)
	}

	// Create Name with uppercase
	var ucSB strings.Builder
	pn := g.outPkgName
	for i, c := range pn {
		if i == 0 {
			ucSB.WriteRune(unicode.ToUpper(c))
		} else {
			ucSB.WriteRune(c)
		}
	}
	uc := ucSB.String()

	fmt.Fprintf(fd,
		`// Auto generated file
package %s

import (
	"github.com/ipsusila/ese/impl/ank"
)

var %sPkgID = "%s"

func init() {
	pkg := ank.NewPackage(%sPkgID, "Auto-generated package")

	// List of package items for ver %s
%s

	ank.RegisterPackage(pkg)
}
`, pn, uc, pn, uc, g.hints.GoVersion, sb.String())

	return nil

}

func (g *pkgGen) generate() error {
	if err := os.MkdirAll(g.outDir, 0755); err != nil {
		return err
	}

	// Generate each package
	packages := []pkgItem{}
	for _, h := range g.hints.Hints {
		res := NewInspectionResult()
		if err := InspectDir(res, h); err == nil {
			tp := filepath.Join(g.outDir, h.OutputFilename())
			if werr := res.WriteFile(tp, g.outPkgName, h.ImportPath); werr != nil {
				return werr
			}

			hv := res.HasExportedValue()
			ht := res.HasExportedType()
			if hv || ht {
				item := pkgItem{
					importPath: res.Hint.ImportPath,
					expValue:   "nil",
					expType:    "nil",
				}
				if hv {
					item.expValue = res.ValueName()
				}
				if ht {
					item.expType = res.TypeName()
				}
				packages = append(packages, item)
			}
		}
	}

	// cteate top package definition
	if err := g.generateInit(packages); err != nil {
		return err
	}

	return nil
}

// GenerateStdPackages generate package immport from hints
func GenerateStdPackages(goVer, rootPkgDir, tgtPkgName string, rootDir ...string) error {
	hints, err := pola.GetStdGoPackageHints(goVer, rootDir...)
	if err != nil {
		return err
	}
	if goVer == "" {
		goVer = hints.GoVersion
	}

	vDir := "go" + goVer
	outDir := filepath.Join(rootPkgDir, vDir, tgtPkgName)
	return newPkgGen(true, hints, outDir, tgtPkgName).generate()
}

// GenerateCustomPackages generate custom package import
func GenerateCustomPackages(version, importPath, pkgSrcDir, rootPkgDir, tgtPkgName string, rootDir ...string) error {
	hints, err := pola.GetGoPackageHints(version, importPath, pkgSrcDir, rootDir...)
	if err != nil {
		return err
	}

	outDir := filepath.Join(rootPkgDir, tgtPkgName)
	return newPkgGen(false, hints, outDir, tgtPkgName).generate()

}
