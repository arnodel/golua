//go:build !noquotas
// +build !noquotas

package runtime

import (
	"errors"
	"io"
	"testing"
)

// TestGoContReleaseOnSuccess verifies that a GoCont's args, etc, and struct
// are all released back to their pools and memory accounting is balanced after
// a successful call, with fewer arguments than the function declares, as many,
// or more.
func TestGoContReleaseOnSuccess(t *testing.T) {
	r := New(io.Discard)
	mt := r.MainThread()

	// Register a Go function with 2 named args and variadic.
	env := r.GlobalEnv()
	SolemnlyDeclareCompliance(
		ComplyCpuSafe|ComplyMemSafe,
		r.SetEnvGoFunc(env, "testfn", func(t *Thread, c *GoCont) (Cont, error) {
			return c.PushingNext1(t.Runtime, IntValue(42)), nil
		}, 2, true),
	)

	args := []Value{IntValue(1), IntValue(2), IntValue(3)}
	for n := 0; n <= len(args); n++ {
		ctx, err := mt.CallContext(RuntimeContextDef{
			HardLimits: RuntimeResources{Cpu: 10000, Memory: 100000},
		}, func() error {
			term := NewTerminationWith(nil, 1, false)
			return Call(mt, env.Get(StringValue("testfn")), args[:n], term)
		})
		if err != nil {
			t.Fatal(err)
		}
		if mem := ctx.UsedResources().Memory; mem != 0 {
			t.Errorf("memory accounting not balanced after successful GoCont call with %d args: used=%d", n, mem)
		}
	}
}

// TestGoContReleaseOnError verifies that the memory accounting of a Go
// continuation is balanced when the function returns an error.  The
// continuation itself is left to the garbage collector because error handling
// and tracebacks can still use it.
func TestGoContReleaseOnError(t *testing.T) {
	r := New(io.Discard)
	mt := r.MainThread()

	env := r.GlobalEnv()
	SolemnlyDeclareCompliance(
		ComplyCpuSafe|ComplyMemSafe,
		r.SetEnvGoFunc(env, "failfn", func(t *Thread, c *GoCont) (Cont, error) {
			return nil, errors.New("intentional error")
		}, 2, true),
	)

	ctx, err := mt.CallContext(RuntimeContextDef{
		HardLimits: RuntimeResources{Cpu: 10000, Memory: 100000},
	}, func() error {
		term := NewTerminationWith(nil, 1, false)
		return Call(mt, env.Get(StringValue("failfn")), []Value{IntValue(1), IntValue(2), IntValue(3)}, term)
	})
	if err == nil {
		t.Fatal("expected error from failfn")
	}
	if mem := ctx.UsedResources().Memory; mem != 0 {
		t.Errorf("memory accounting not balanced after erroring GoCont call: used=%d", mem)
	}
}

// TestGoContReleaseOnProtectedError verifies the same balancing when the
// error is caught by a protected call, the case in the issue report.  The
// protectedCall is made directly so this test does not depend on its own
// memory accounting: what is measured is the erroring Go continuation.
func TestGoContReleaseOnProtectedError(t *testing.T) {
	r := New(io.Discard)
	mt := r.MainThread()

	env := r.GlobalEnv()
	SolemnlyDeclareCompliance(
		ComplyCpuSafe|ComplyMemSafe,
		r.SetEnvGoFunc(env, "failfn", func(t *Thread, c *GoCont) (Cont, error) {
			return nil, errors.New("intentional error")
		}, 2, true),
	)

	ctx, err := mt.CallContext(RuntimeContextDef{
		HardLimits: RuntimeResources{Cpu: 10000, Memory: 100000},
	}, func() error {
		term := NewTerminationWith(nil, 2, false)
		p := &protectedCall{
			next:             term,
			name:             "test",
			closeStackHeight: mt.closeStack.size(),
			depth:            mt.protectedCallDepth + 1,
		}
		mt.protectedCallDepth = p.depth
		return Call(mt, env.Get(StringValue("failfn")), []Value{IntValue(1), IntValue(2), IntValue(3)}, p)
	})
	if err != nil {
		t.Fatalf("protected call should catch the error: %v", err)
	}
	if mem := ctx.UsedResources().Memory; mem != 0 {
		t.Errorf("memory accounting not balanced after protected GoCont error: used=%d", mem)
	}
}

// TestGoContReleaseInChargeContext verifies that the memory is released in
// the context it was charged to, even if the continuation is released after a
// smaller context has started.  The second release must do nothing.
func TestGoContReleaseInChargeContext(t *testing.T) {
	r := New(io.Discard)
	mt := r.MainThread()
	gofn := NewGoFunction(func(t *Thread, c *GoCont) (Cont, error) {
		return c.Next(), nil
	}, "noop", 2, true)
	term := NewTerminationWith(nil, 0, false)
	limits := RuntimeResources{Cpu: 10000, Memory: 100000}

	_, err := mt.CallContext(RuntimeContextDef{HardLimits: limits}, func() error {
		c := NewGoCont(mt, gofn, term)
		if mem := r.UsedResources().Memory; mem == 0 {
			t.Fatal("NewGoCont did not charge memory")
		}
		_, err := mt.CallContext(RuntimeContextDef{HardLimits: limits}, func() error {
			c.releaseErrored(r, false)
			return nil
		})
		if err != nil {
			return err
		}
		if mem := r.UsedResources().Memory; mem != 0 {
			t.Errorf("memory was not released in its charging context: used=%d", mem)
		}
		r.RequireMem(100)
		c.releaseErrored(r, false)
		if mem := r.UsedResources().Memory; mem != 100 {
			t.Errorf("second releaseErrored changed memory: used=%d", mem)
		}
		r.ReleaseMem(100)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestLuaContReleaseOnSuccess verifies that a LuaCont's registers, cells, and
// struct are released after a successful Lua function call.
func TestLuaContReleaseOnSuccess(t *testing.T) {
	r := New(io.Discard)
	mt := r.MainThread()

	// Compile outside the context so compilation artifacts don't count.
	chunk, err := r.CompileAndLoadLuaChunk("test", []byte(`
		local function f(a, b, c) return a + b + c end
		return f(1, 2, 3)
	`), TableValue(r.GlobalEnv()))
	if err != nil {
		t.Fatal(err)
	}

	ctx, err := mt.CallContext(RuntimeContextDef{
		HardLimits: RuntimeResources{Cpu: 10000, Memory: 100000},
	}, func() error {
		term := NewTerminationWith(nil, 1, false)
		return Call(mt, FunctionValue(chunk), nil, term)
	})
	if err != nil {
		t.Fatal(err)
	}

	mem := ctx.UsedResources().Memory
	if mem != 0 {
		t.Errorf("memory accounting not balanced after successful Lua call: used=%d", mem)
	}
}

// TestLuaContReleaseOnError verifies that a LuaCont's resources are released
// when a Lua function errors (going through the RunContinuation error path).
// We run twice and verify memory doesn't grow, allowing a small fixed residual
// from error handling itself (e.g. the error value).
func TestLuaContReleaseOnError(t *testing.T) {
	r := New(io.Discard)
	mt := r.MainThread()

	// Compile outside the context so compilation artifacts don't count.
	chunk, err := r.CompileAndLoadLuaChunk("test", []byte(`
		local function f(a, b, c) error("intentional") end
		return f(1, 2, 3)
	`), TableValue(r.GlobalEnv()))
	if err != nil {
		t.Fatal(err)
	}

	// Run twice: if continuations leak, memory grows each iteration.
	var memFirst, memSecond uint64
	for i := 0; i < 2; i++ {
		ctx, err := mt.CallContext(RuntimeContextDef{
			HardLimits: RuntimeResources{Cpu: 10000, Memory: 100000},
		}, func() error {
			term := NewTerminationWith(nil, 1, false)
			return Call(mt, FunctionValue(chunk), nil, term)
		})
		if err == nil {
			t.Fatal("expected error from Lua error()")
		}
		mem := ctx.UsedResources().Memory
		if i == 0 {
			memFirst = mem
		} else {
			memSecond = mem
		}
	}

	if memSecond > memFirst {
		t.Errorf("memory grows across erroring Lua calls: first=%d, second=%d", memFirst, memSecond)
	}
}
