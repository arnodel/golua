package runtime_test

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	rt "github.com/arnodel/golua/runtime"
)

// FuzzCompile compiles any input as a Lua chunk.  It may be rejected with an
// error, but it must not crash the scanner, the parser or the compiler, every
// function the compiler emits must pass the bytecode verifier (loading a
// compiled unit panics if one doesn't), and compiling the same source twice
// must give the same code.
//
// The seeds are the Lua files of the repository.  To fuzz:
//
//	go test -run '^$' -fuzz FuzzCompile ./runtime
func FuzzCompile(f *testing.F) {
	for _, pattern := range []string{"lua/*.lua", "../lib/*/lua/*.lua", "../benchmarks/*/*.lua"} {
		paths, err := filepath.Glob(pattern)
		if err != nil {
			f.Fatal(err)
		}
		for _, path := range paths {
			src, err := os.ReadFile(path)
			if err != nil {
				f.Fatal(err)
			}
			f.Add(src)
		}
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		r := rt.New(nil)
		defer r.Close(nil)
		unit, _, err := r.CompileLuaChunk("fuzz", src)
		if err != nil {
			return
		}
		r.LoadLuaUnit(unit, rt.TableValue(r.GlobalEnv()))
		again, _, err := r.CompileLuaChunk("fuzz", src)
		if err != nil {
			t.Fatalf("compiles once, then fails: %s", err)
		}
		if !reflect.DeepEqual(unit, again) {
			t.Fatal("compiling twice gives different code")
		}
	})
}

// FuzzChunk loads any input as a binary chunk, without running it.  It may be
// rejected with an error, but it must not crash or hang the program, and a chunk
// that loads must survive a round trip: its dump must load, and give the same
// dump again.
//
// The chunk is loaded without limits, as a context with limits loads no binary
// chunk.  To fuzz:
//
//	go test -run '^$' -fuzz FuzzChunk ./runtime
func FuzzChunk(f *testing.F) {
	r := rt.New(nil)
	f.Cleanup(func() { r.Close(nil) })
	env := rt.TableValue(r.GlobalEnv())
	dump := func(c *rt.Closure) ([]byte, error) {
		var w bytes.Buffer
		_, err := rt.MarshalConst(&w, rt.CodeValue(r.RefactorCodeConsts(c.Code)), 0)
		return w.Bytes(), err
	}
	for _, src := range []string{
		"",
		"return 1, 2.5, 'x', nil, true",
		"local a = {1, 2, x = 3} for i, v in ipairs(a) do print(i, v) end",
		"local x = 0 return function(...) x = x + select('#', ...) return x end",
		"for i = 1, 10 do if i > 5 then goto e end end ::e::",
		"local t <close> = setmetatable({}, {__close = print}) return pcall(error, t)",
		"return (f(g(1, 2, 3), 4) .. 'a'):upper() == #'abc' // 2",
	} {
		c, err := r.CompileAndLoadLuaChunk("seed", []byte(src), env)
		if err != nil {
			f.Fatal(err)
		}
		chunk, err := dump(c)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(chunk)
	}
	f.Fuzz(func(t *testing.T, chunk []byte) {
		// The fuzzer has no time limit for one input, but it does report the
		// input that made the process crash.
		timer := time.AfterFunc(10*time.Second, func() { panic("this chunk takes too long to load") })
		defer timer.Stop()
		c, err := r.LoadFromSourceOrCode("fuzz", chunk, "b", env, false)
		if err != nil {
			return
		}
		dump1, err := dump(c)
		if err != nil {
			t.Fatalf("loads but can't be dumped: %s", err)
		}
		c, err = r.LoadFromSourceOrCode("fuzz", dump1, "b", env, false)
		if err != nil {
			t.Fatalf("its dump doesn't load: %s", err)
		}
		dump2, err := dump(c)
		if err != nil {
			t.Fatalf("its dump loads but can't be dumped: %s", err)
		}
		if !bytes.Equal(dump1, dump2) {
			t.Fatal("dumping it a second time gives a different chunk")
		}
	})
}
