package ese

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/ipsusila/pola"
)

const (
	anonScript = "<anonym>"
)

// Script that manages source to be executed
type Script interface {
	Name() string
	Source() (string, error)
	Location() (fs.FS, error)
}

// MultipleScript combines multiple script sources into single source
type MultipleScript []Script

func (m MultipleScript) Name() string {
	if len(m) == 1 {
		return m[0].Name()
	}

	// multiple scripts
	sb := strings.Builder{}
	for _, sc := range m {
		sb.WriteString(sc.Name())
		sb.WriteByte('\n')
	}
	return sb.String()
}
func (m MultipleScript) Source() (string, error) {
	switch len(m) {
	case 0:
		return "", ErrEmptyScript
	case 1:
		return m[0].Source()
	}

	// multiple script, combine it
	sb := strings.Builder{}
	for _, sc := range m {
		src, err := sc.Source()
		if err != nil {
			return sb.String(), err
		}
		sb.WriteString(src)
		sb.WriteByte('\n')
	}
	if sb.Len() == 0 {
		return "", ErrEmptyScript
	}
	return sb.String(), nil
}
func (m MultipleScript) Location() (fs.FS, error) {
	return pola.CurrentDirFS()
}

// StringScript alias for "string"
type StringScript string

func (s StringScript) Source() (string, error) {
	if s == "" || len(strings.TrimSpace(string(s))) == 0 {
		return "", ErrEmptyScript
	}
	return string(s), nil
}
func (s StringScript) Name() string {
	return anonScript
}
func (s StringScript) Location() (fs.FS, error) {
	return pola.CurrentDirFS()
}

// ByteScript alias for "[]byte"
type ByteScript []byte

func (b ByteScript) Source() (string, error) {
	if len(b) == 0 {
		return "", ErrEmptyScript
	}
	cb := bytes.TrimSpace(b)
	if len(cb) == 0 {
		return "", ErrEmptyScript
	}
	return string(cb), nil
}
func (b ByteScript) Name() string {
	return anonScript
}
func (b ByteScript) Location() (fs.FS, error) {
	return pola.CurrentDirFS()
}

// FileScript load source code from given file name
type FileScript string

func (f FileScript) Source() (string, error) {
	src, err := os.ReadFile(string(f))
	if err != nil {
		return "", nil
	}
	return ByteScript(src).Source()
}
func (f FileScript) Name() string {
	return string(f)
}

func (f FileScript) Location() (fs.FS, error) {
	absName, err := filepath.Abs(string(f))
	if err != nil {
		return nil, err
	}
	return os.DirFS(filepath.Dir(absName)), nil
}

// FsScript load source code from file
type FsScript struct {
	f    fs.FS
	name string
}

// NewFsScript load script from given FS
func NewFsScript(f fs.FS, name string) Script {
	return &FsScript{f: f, name: name}
}
func (f *FsScript) Source() (string, error) {
	src, err := fs.ReadFile(f.f, f.name)
	if err != nil {
		return "", err
	}
	return ByteScript(src).Source()
}
func (f *FsScript) Name() string {
	return f.name
}
func (f *FsScript) Location() (fs.FS, error) {
	return f.f, nil
}

// ImportScriptsFromDir loads all script from given directory
// See filepath.Glob for supported pattern.
func ImportScriptsFromDir(dir, pattern string) ([]Script, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if !strings.HasSuffix(absDir, string(os.PathSeparator)) {
		absDir += string(os.PathSeparator)
	}
	pattern = strings.TrimLeft(pattern, string(os.PathSeparator))
	if pattern == "" {
		pattern = "*"
	}

	matches, err := filepath.Glob(absDir + pattern)
	if err != nil {
		return nil, err
	}
	if len(matches) == 0 {
		return nil, ErrScriptNotExist
	}

	// check each file
	scripts := []Script{}
	for _, file := range matches {
		s, err := os.Stat(file)
		if err == nil && !s.IsDir() {
			scripts = append(scripts, FileScript(file))
		}
	}
	if len(scripts) == 0 {
		return nil, ErrScriptNotExist
	}
	return scripts, nil
}

// ImportScriptsFromFS loads all script with given pattern.
// See fs.Glob for the supported pattern
func ImportScriptsFromFS(fsys fs.FS, pattern string) ([]Script, error) {
	names, err := fs.Glob(fsys, pattern)
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		return nil, ErrScriptNotExist
	}
	scripts := []Script{}
	for _, name := range names {
		s, err := fs.Stat(fsys, name)
		if err == nil && !s.IsDir() {
			scripts = append(scripts, NewFsScript(fsys, name))
		}
	}
	if len(scripts) == 0 {
		return nil, ErrScriptNotExist
	}
	return scripts, nil
}
