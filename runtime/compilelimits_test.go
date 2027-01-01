package runtime

import (
	"fmt"
	"io"
	"strings"
	"testing"
)

// An opcode has 16 bits for the index of a constant.  Source that needs more
// constants gives an error, and source just under the limit works.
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
	for _, c := range []struct {
		name     string
		source   func(n int) string
		ok       int    // works with this many
		want     int64  // and gives this
		tooMany  int    // fails with this many
		errorHas string // and this error
	}{
		{"constants", constants, 49000, 49000, 50000, "too many constants"},
		{"functions", functions, 65000, 1, 66000, "too many constants"},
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
			if err == nil || !strings.Contains(err.Error(), c.errorHas) {
				t.Errorf("%d: got error %v, want %q", c.tooMany, err, c.errorHas)
			}
		})
	}
}
