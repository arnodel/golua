package runtime

import (
	"fmt"
	"io"
	"strings"
	"testing"
)

// An opcode has a limited number of bits for the index of a constant, the
// length of a jump and so on.  Source that needs more gives an error, and
// source just under the limit works.
func TestCompileLimits(t *testing.T) {
	list := func(n int, item func(i int) string) string {
		var b strings.Builder
		for i := 0; i < n; i++ {
			b.WriteString(item(i))
		}
		return b.String()
	}
	constants := func(n int) string {
		return "return #{" + list(n, func(i int) string { return fmt.Sprintf(`"k%d",`, i) }) + "}"
	}
	functions := func(n int) string {
		return "local f " + list(n, func(int) string { return "f=function() end " }) + "return 1"
	}
	// The main function is a constant, and so is each string.  That leaves
	// one for last when n is 65,534.
	stringsThen := func(last string) func(n int) string {
		return func(n int) string {
			return "local a,t=1,{} " + list(n, func(i int) string { return fmt.Sprintf("a='k%d' ", i) }) + last
		}
	}
	// Each of these statements is one opcode.
	stats := func(n int) string {
		return list(n, func(int) string { return "a=a+b " })
	}
	skip := func(n int) string {
		return "local a,b=0,1 if b==2 then " + stats(n) + "end return a"
	}
	loop := func(n int) string {
		return "local a,b=0,1 for i=1,2 do " + stats(n) + "end return a"
	}
	while := func(n int) string {
		return "local a,b=0,1 while a<2 do " + stats(n) + "end return a"
	}
	gotoBack := func(n int) string {
		return "local a,b=0,1 ::top:: " + stats(n) + "if a<2 then goto top end return a"
	}
	varargs := func(n int) string {
		return "local x" + strings.Repeat(",x", n-1) + " = ... return 1"
	}
	closes := func(n int) string {
		return strings.Repeat("local x<close> =nil ", n) + "return 1"
	}
	for _, c := range []struct {
		name     string
		source   func(n int) string
		ok       int    // works with this many
		want     int64  // and gives this
		tooMany  int    // fails with this many
		errorHas string // and this error
	}{
		{"constants", constants, 49000, 49000, 50000, "too many constants"},
		{"functions", functions, 65535, 1, 65536, "too many constants"},
		{"last is a string", stringsThen("a='end' return #a"), 65534, 3, 65535, "too many constants"},
		{"last is a function", stringsThen("a=function() return 4 end return a()"), 65534, 4, 65535, "too many constants"},
		{"last is a key to get", stringsThen("return t.last or 5"), 65534, 5, 65535, "too many constants"},
		{"last is a key to set", stringsThen("t.last=6 return t.last"), 65534, 6, 65535, "too many constants"},
		{"jump forward", skip, 32700, 0, 32800, "jump too long"},
		{"jump far forward", skip, 32700, 0, 70000, "jump too long"},
		{"for loop", loop, 32700, 65400, 32800, "jump too long"},
		{"while loop", while, 32700, 32700, 32800, "jump too long"},
		{"goto back", gotoBack, 32700, 32700, 32800, "jump too long"},
		{"values from ...", varargs, 256, 1, 257, "too many values taken from '...'"},
		{"variables to close", closes, 65536, 1, 65537, "too many variables to close"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := New(io.Discard)
			clos, err := r.CompileAndLoadLuaChunk("test", []byte(c.source(c.ok)), TableValue(r.GlobalEnv()))
			if err != nil {
				t.Fatalf("%d: %s", c.ok, err)
			}
			got, err := Call1(r.MainThread(), FunctionValue(clos))
			if err != nil || got != IntValue(c.want) {
				t.Errorf("%d: got %v, %v, want %d", c.ok, got, err, c.want)
			}
			_, err = r.CompileAndLoadLuaChunk("test", []byte(c.source(c.tooMany)), TableValue(r.GlobalEnv()))
			if err == nil || !strings.HasPrefix(err.Error(), "test: "+c.errorHas) {
				t.Errorf("%d: got error %v, want %q", c.tooMany, err, "test: "+c.errorHas)
			}
		})
	}
}
