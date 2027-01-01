//go:build !noquotas

package runtime

import (
	"io"
	"strings"
	"testing"
)

// A compilation gives back all the memory it was charged, except for the size
// that it returns, and no more than that.  More would let a script go over its
// limit by failing to compile something many times.
func TestCompileReleasesMemory(t *testing.T) {
	for _, c := range []struct {
		name, source, errorHas string
	}{
		{"compiles", "local x = 1 return x", ""},
		{"syntax error", "local x = = 1", "unexpected symbol"},
		{"error in a goto", "goto nowhere", "no visible label"},
		{"over a limit of the opcodes", "local x" + strings.Repeat(",x", 256) + " = ...", "too many values"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := New(io.Discard)
			defer r.Close(nil)
			r.PushContext(RuntimeContextDef{HardLimits: RuntimeResources{Memory: 1000000}})
			// Usage doesn't go below 0, so there must be enough of it to see
			// that too much is released.
			r.RequireMem(100000)
			before := r.UsedResources().Memory

			_, size, err := r.CompileLuaChunk("test", []byte(c.source))
			if c.errorHas == "" && err != nil || c.errorHas != "" && (err == nil || !strings.Contains(err.Error(), c.errorHas)) {
				t.Fatalf("got error %v, want %q", err, c.errorHas)
			}
			if after := r.UsedResources().Memory; after != before+size {
				t.Errorf("used %d before, %d after with %d for the unit", before, after, size)
			}
		})
	}
}
