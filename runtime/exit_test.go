package runtime_test

import (
	"bytes"
	"testing"

	"github.com/arnodel/golua/lib"
	rt "github.com/arnodel/golua/runtime"
)

// A program that embeds golua can have os.exit end the Lua code only, with a
// function that returns (see Runtime.SetExit).
func TestSetExit(t *testing.T) {
	const closing = `local a <close> = setmetatable({}, {__close = function() print("close") end}) `
	for _, test := range []struct {
		name, src string
		code      int
		out       string
	}{
		{"main thread", `os.exit(3) print("no")`, 3, "gc\n"},
		{"in pcall", closing + `print(pcall(os.exit, 3))`, 3, "gc\n"},
		{"in a coroutine", `print(coroutine.wrap(function() os.exit(3) end)())`, 3, "gc\n"},
		{"in a coroutine with a goroutine", `print(coroutine.wrap(function() ` + closing + `os.exit(3) end)())`, 3, "gc\n"},
		{"close", closing + `os.exit(3, true) print("no")`, 3, "close\ngc\n"},
		{"close in a coroutine", closing + `coroutine.wrap(function() os.exit(3, true) end)() print("no")`, 3, "close\ngc\n"},
		{"close in a coroutine with a goroutine", closing + `coroutine.wrap(function() ` + closing + `os.exit(3, true) end)() print("no")`, 3, "close\ngc\n"},
		{"finalizer that opens a file", `y = setmetatable({}, {__gc = function() io.tmpfile() end}) os.exit()`, 0, "gc\n"},
		{"in a context", closing + `runtime.callcontext({}, function() os.exit(3, true) end) print("no")`, 3, "close\ngc\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if test.name == "in a context" && !rt.QuotasAvailable {
				t.Skip("only a context with quotas ends the ones it is in")
			}
			var out bytes.Buffer
			r := rt.New(&out)
			defer lib.LoadAll(r)()
			codes := []int{}
			r.SetExit(func(code int) { codes = append(codes, code) })
			err := func() (err error) {
				defer r.Close(&err)
				src := `x = setmetatable({}, {__gc = function() print("gc") end}) ` + test.src
				chunk, err := r.CompileAndLoadLuaChunk("exit", []byte(src), rt.TableValue(r.GlobalEnv()))
				if err != nil {
					return err
				}
				_, err = rt.Call1(r.MainThread(), rt.FunctionValue(chunk))
				return err
			}()
			if _, ok := err.(rt.ContextTerminationError); !ok {
				t.Errorf("error %v, want a ContextTerminationError", err)
			}
			if len(codes) != 1 || codes[0] != test.code {
				t.Errorf("exit codes %v, want %d once", codes, test.code)
			}
			if out.String() != test.out {
				t.Errorf("output %q, want %q", out.String(), test.out)
			}
		})
	}
}
