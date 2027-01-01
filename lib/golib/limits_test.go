//go:build !noquotas

package golib_test

import (
	"io"
	"strings"
	"testing"

	"github.com/arnodel/golua/lib"
	"github.com/arnodel/golua/lib/golib"
	rt "github.com/arnodel/golua/runtime"
)

// Go values can't be used in a context with a hard limit or a compliance flag,
// as the documentation says.
func TestGoValuesRefusedWithLimits(t *testing.T) {
	type point struct{ X int }
	for _, ctx := range []string{"{kill={cpu=100000}}", "{kill={memory=100000}}", "{flags='iosafe'}"} {
		for _, use := range []string{"f({X=3})", "p.X", "tostring(p)", "(function() p.X = 4 end)()", "golib.import and golib.import('fmt') or error('missing flags')"} {
			t.Run(ctx+" "+use, func(t *testing.T) {
				r := rt.New(io.Discard)
				defer lib.LoadAll(r)()
				env := r.GlobalEnv()
				r.SetEnv(env, "f", golib.NewGoValue(r, func(p *point) int { return p.X }))
				r.SetEnv(env, "p", golib.NewGoValue(r, &point{1}))
				src := "local err runtime.callcontext(" + ctx + ", function() _, err = pcall(function() return " + use + " end) end) return err"
				clos, err := r.CompileAndLoadLuaChunk("test", []byte(src), rt.TableValue(env))
				if err != nil {
					t.Fatal(err)
				}
				got, err := rt.Call1(r.MainThread(), rt.FunctionValue(clos))
				if err != nil {
					t.Fatal(err)
				}
				if msg, _ := got.ToString(); !strings.Contains(msg, "missing flags") {
					t.Errorf("got %q, want an error about missing flags", msg)
				}
			})
		}
	}
}
