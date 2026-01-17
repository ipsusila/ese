package ese_test

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ipsusila/ese"
	"github.com/ipsusila/pola"
	"github.com/lmittmann/tint"
	"github.com/stretchr/testify/assert"

	_ "github.com/ipsusila/ese/impl/ank"
	_ "github.com/ipsusila/ese/impl/ank/std"
	_ "github.com/ipsusila/ese/impl/gjs"
)

const (
	TestData = "testdata"
	EngAnko  = "anko"
	EngGoja  = "goja"
)

type engineTestDesc struct {
	engineId      string
	scriptDir     string
	scriptPattern string
	call          string
	callArgs      []any
	options       []ese.MakerOption

	expFail bool
	expErr  error
}

type funcArgTestDesc struct {
	name   string
	minArg int
}

var (
	logLevel *slog.LevelVar = new(slog.LevelVar)
)

func TestMain(m *testing.M) {
	logLevel.Set(slog.LevelDebug)
	logger := slog.New(tint.NewHandler(os.Stderr, &tint.Options{
		Level:      slog.LevelDebug,
		TimeFormat: time.TimeOnly,
	}))
	slog.SetDefault(logger)

	exitCode := m.Run()
	os.Exit(exitCode)
}

func getScript(t *testing.T, d engineTestDesc) []ese.Script {
	dir := filepath.Join(TestData, d.engineId)
	if d.scriptDir != "" {
		dir = d.scriptDir
	}
	scripts, err := ese.ImportScriptsFromDir(dir, d.scriptPattern)
	assert.NoError(t, err)

	return scripts
}

func testEngineForId(t *testing.T, d engineTestDesc) ese.Engine {
	//1. create engine
	eng, err := ese.NewEngine(d.engineId, d.options...)
	assert.NoError(t, err)
	assert.NotNil(t, eng)

	//2. load scripts to be executed
	scripts := getScript(t, d)

	//3. run the script
	ctx := context.Background()
	ret, err := eng.Run(ctx, ese.MultipleScript(scripts))
	if d.expFail {
		assert.Error(t, err)
		return eng
	} else {
		assert.NoError(t, err)
	}

	//4. get the results
	fmt.Println("RESULT>>")
	fmt.Println(ret)

	if d.call != "" {
		res, err := eng.Call(ctx, d.call, d.callArgs...)
		if d.expErr == nil {
			assert.Nil(t, err, "call: `%s` args: %v", d.call, d.callArgs)
		} else {
			assert.NotNil(t, err, "call: `%s` args: %v", d.call, d.callArgs)
		}
		fmt.Println("Called:", d.call, ",#args:", len(d.callArgs), "result:", res)
	}
	return eng
}

func TestEngines(t *testing.T) {
	opts := []ese.MakerOption{
		//ese.WithConfiguration(pola.JsonText(`{"Debug": true}`)),
	}
	testsDesc := []engineTestDesc{
		{engineId: EngAnko, scriptPattern: "*.ank", options: opts},
		{engineId: EngGoja, scriptPattern: "t-hello.js"},
		{engineId: EngGoja, scriptPattern: "t-prime.js"},
		{engineId: EngGoja, scriptPattern: "t-url_search_params.js"},
		{engineId: EngGoja, scriptPattern: "t-url_test.js"},
		{engineId: EngGoja, scriptPattern: "t-buffer_from.js"},
		{engineId: EngGoja, scriptPattern: "t-buffer_from_base64.js"},
	}

	arg0 := []any{}
	arg1 := []any{"Host arg1"}
	arg2 := []any{"Host arg1+number", 2}
	arg3 := []any{"Host arg1", "Arg2+num", 3}
	args := [][]any{arg0, arg1, arg2, arg3}
	funcs := []funcArgTestDesc{
		{"func0", 0},
		{"func1", 1},
		{"func1var", 0},
		{"func2", 2},
		{"func2var", 1},
		{"a1", 1},
		{"println", 0},
	}
	for _, fn := range funcs {
		for _, argv := range args {
			if len(argv) >= fn.minArg {
				td := engineTestDesc{
					engineId:      EngAnko,
					scriptPattern: "call-funcs.ank",
					options:       opts,
					call:          fn.name,
					callArgs:      argv,
				}
				testsDesc = append(testsDesc, td)
			}
		}
	}

	// Test Anko engine
	for _, td := range testsDesc {
		testEngineForId(t, td)
	}
}

func TestPackages(t *testing.T) {
	opt1 := pola.JsonText(`{
		"debug": false,
		"pkg": {
			"core": true,
			"lookup": true,
			"packages": {
				"std": {
					"includes": ["fmt"]
				}
			}
		}
	}`)

	opt2 := pola.JsonText(`{
		"debug": false,
		"pkg": {
			"core": true,
			"lookup": true,
			"packages": {
				"std": {
					"excludes": ["fmt"]
				}
			}
		}
	}`)

	opt3 := pola.JsonText(`{
		"debug": false,
		"pkg": {
			"core": true,
			"lookup": true,
			"packages": {
				"std": {
					"includes": ["fmt", "io"],
					"excludes": ["fmt"]
				}
			}
		}
	}`)

	opts1 := []ese.MakerOption{ese.WithConfiguration(opt1)}
	opts2 := []ese.MakerOption{ese.WithConfiguration(opt2)}
	opts3 := []ese.MakerOption{ese.WithConfiguration(opt3)}

	script := "pkg-import.ank"
	testsDesc := []engineTestDesc{
		{engineId: EngAnko, scriptPattern: script, options: opts1, expFail: false},
		{engineId: EngAnko, scriptPattern: script, options: opts2, expFail: true},
		{engineId: EngAnko, scriptPattern: script, options: opts3, expFail: false},
	}

	// Test Anko engine
	for _, td := range testsDesc {
		testEngineForId(t, td)
	}
}

func TestExec(t *testing.T) {
	td := engineTestDesc{engineId: EngAnko, scriptPattern: "exec-first.ank"}
	eng := testEngineForId(t, td)
	assert.NotNil(t, eng)

	tds := []engineTestDesc{
		{engineId: EngAnko, scriptPattern: "exec-r1.ank"},
		{engineId: EngAnko, scriptPattern: "exec-rw2.ank"},
	}

	wg := sync.WaitGroup{}
	wg.Add(len(tds))
	ctx := context.Background()
	for idx, td := range tds {
		scripts := getScript(t, td)
		go func(i int, sc ese.Script) {
			defer wg.Done()
			fmt.Printf("Exec idx=%d\n", i)
			res, err := eng.Execute(ctx, sc, nil)
			fmt.Printf("  RES[%d]:%v, err: %v\n", i, res, err)
		}(idx, scripts[0])
	}
	wg.Wait()

	a, err := eng.Environment().Get("A")
	fmt.Printf("Global variables A=%v, err: %v\n", a, err)
}

func TestInterruptGoja(t *testing.T) {
	script := ese.StringScript(`
	var i = 0;
	for (;;) {
		i++;
		sleep("100ms");
	}`)

	eng, err := ese.NewEngine(EngGoja)
	assert.NoError(t, err)

	to := 3 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), to)
	defer cancel()

	res, err := eng.Run(ctx, script)
	assert.Error(t, err)
	assert.Nil(t, res)
}

func TestInterruptAnko(t *testing.T) {
	script := ese.StringScript(`
	i = 0
	for {
		i++
		//sleep("100ms")
	}`)

	eng, err := ese.NewEngine(EngAnko)
	assert.NoError(t, err)

	to := 3 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), to)
	defer cancel()

	res, err := eng.Run(ctx, script)
	assert.Error(t, err)
	assert.Nil(t, res)
}

func TestExecCallGoja(t *testing.T) {
	scRun := ese.FileScript(filepath.Join(TestData, EngGoja, "t-run.js"))
	scExec := ese.FileScript(filepath.Join(TestData, EngGoja, "t-run_exec.js"))

	eng, err := ese.NewEngine(EngGoja)
	assert.NoError(t, err)

	to := 3 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), to)
	defer cancel()

	// Run
	res, err := eng.Run(ctx, scRun)
	assert.NoError(t, err)
	fmt.Println("Run-Res>>", res)

	// Execute
	params := map[string]any{
		"a": 20,
		"b": 11,
	}
	res, err = eng.Execute(ctx, scExec, params)
	assert.NoError(t, err)
	fmt.Println("Exec-Res>>", res)

	// Call
	res, err = eng.Call(ctx, "add", 100, 101)
	assert.NoError(t, err)
	fmt.Println("Call-Res>>", res)

	// Call object
	res, err = eng.Call(ctx, "retObject")
	assert.NoError(t, err)
	fmt.Printf("Call object: %v, %#v. Error: %v\n", res, res, err)
}
