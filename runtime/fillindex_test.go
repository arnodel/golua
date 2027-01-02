package runtime

import (
	"fmt"
	"io"
	"strings"
	"testing"
)

// A table constructor can end with a call or "..." whatever the number of
// items before it: 255, 32,767 and 65,535 are where the opcodes for the index
// of the first value change.
func TestFillTableIndex(t *testing.T) {
	for _, n := range []int{0, 1, 253, 254, 255, 256, 257, 300, 32766, 32767, 32768, 70000} {
		last := "0"
		if n == 0 {
			last = "nil"
		}
		for _, tail := range []string{"g()", "..."} {
			src := "local function g() return 'a', nil, 'c' end\n" +
				"local function f(...) local x, y = 1, 2 local t = {" + strings.Repeat("0,", n) + tail + "} " +
				fmt.Sprintf("return x + y == 3 and t[%d] == %s and t[%d] == 'a' and t[%d] == nil and t[%d] == 'c' and t[%d] == nil end\n",
					n, last, n+1, n+2, n+3, n+4) +
				"return f('a', nil, 'c')"
			r := New(io.Discard)
			clos, err := r.CompileAndLoadLuaChunk("test", []byte(src), TableValue(r.GlobalEnv()))
			if err != nil {
				t.Errorf("%d items before %s: %s", n, tail, err)
				continue
			}
			if got, err := Call1(r.MainThread(), FunctionValue(clos)); err != nil || got != BoolValue(true) {
				t.Errorf("%d items before %s: wrong items in the table (%v, %v)", n, tail, got, err)
			}
		}
	}
}
