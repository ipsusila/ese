package ext

import (
	"github.com/ipsusila/ese/impl/ank"
)

func init() {
	pkg := ank.NewPackage(ank.ExtPkgID, "External/additional packages for Anko")

	// Add updated packages
	pkg.Add("github.com/mattn/go-isatty", valIsAtty, nil)

	ank.RegisterPackage(pkg)
}
