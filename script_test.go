package ese_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/ipsusila/ese"
	"github.com/ipsusila/pola"
	"github.com/stretchr/testify/assert"
)

func TestLoadScripts(t *testing.T) {
	dir := "testdata/anko"
	pattern := "*.ank"
	scripts, err := ese.ImportScriptsFromDir(dir, pattern)
	assert.NoError(t, err)
	assert.NotEmpty(t, scripts)

	for _, sc := range scripts {
		loc, err := sc.Location()
		fmt.Printf("Location: `%s`, error: %v\n", loc, err)
	}
}

func TestFsScript(t *testing.T) {
	dir := "testdata/anko"
	name := "call-funcs.ank"
	sc := ese.NewFsScript(os.DirFS(dir), name)
	loc, err := sc.Location()
	assert.NoError(t, err)

	src, err := sc.Source()
	fmt.Printf("Location: `%v`, error: %v, content=%s\n", loc, err, src)

	df, err := pola.CurrentDirFS()
	fmt.Printf("PWD: %v, err: %v\n", df, err)
}
