package std

import (
	"github.com/ipsusila/ese/impl/ank"
	"github.com/mattn/anko/env"
	_ "github.com/mattn/anko/packages"
)

func init() {
	// Load standard package from official anko repository
	stdPkg := ank.WrapPackage(env.Packages, env.PackageTypes)
	pkg := ank.NewPackage(ank.StdPkgID, "Standard packages that is shipped with Anko")
	pkg.Merge(stdPkg)

	// Add updated packages.
	// Package shipped with anko will be overwriten
	pkg.Add("log/slog", valLogSlog, typLogSlog)
	pkg.Add("time", valTime, typTime)
	pkg.Add("math", valMath, nil)
	pkg.Add("math/rand", valMathRand, typMathRand)
	pkg.Add("bufio", valBufio, typBufio)
	pkg.Add("database/sql", valDatabaseSql, typDatabaseSql)

	ank.RegisterPackage(pkg)
}
