package runtime_test

import (
	"io"
	gort "runtime"
	"testing"
	"weak"

	"github.com/arnodel/golua/lib"
	rt "github.com/arnodel/golua/runtime"
)

// TestUnclosedRuntimeIsFreed checks that the garbage collector frees a runtime
// that the program has dropped without calling Close.
func TestUnclosedRuntimeIsFreed(t *testing.T) {
	tests := []struct{ name, src string }{
		{"empty chunk", ``},
		{"global table", `t = {} for i = 1, 1000 do t[i] = i end`},
		{"value with __gc", `t = setmetatable({}, {__gc = function() end})`},
		{"suspended coroutine", `co = coroutine.create(function() coroutine.yield() end) coroutine.resume(co)`},
		{"open file", `f = io.tmpfile()`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			r := runWithoutClosing(t, test.src)
			// Values with __gc need more than one collection to go.
			for i := 0; i < 10 && r.Value() != nil; i++ {
				gort.GC()
			}
			if r.Value() != nil {
				t.Fatal("the runtime is still in memory after 10 collections")
			}
		})
	}
}

// runWithoutClosing runs src in a new runtime with the standard library and
// returns a weak pointer to that runtime.
func runWithoutClosing(t *testing.T, src string) weak.Pointer[rt.Runtime] {
	r := rt.New(io.Discard)
	lib.LoadAll(r)
	chunk, err := r.CompileAndLoadLuaChunk("test", []byte(src), rt.TableValue(r.GlobalEnv()))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rt.Call1(r.MainThread(), rt.FunctionValue(chunk)); err != nil {
		t.Fatal(err)
	}
	return weak.Make(r)
}
