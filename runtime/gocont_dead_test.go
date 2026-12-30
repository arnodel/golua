//go:build !noquotas
// +build !noquotas

package runtime

import (
	"errors"
	"io"
	"testing"
	"unsafe"
)

func chargedGoContMemory(c *GoCont) uint64 {
	mem := uint64(unsafe.Sizeof(GoCont{}))
	if c.args != nil {
		mem += uint64(unsafe.Sizeof(Value{})) * uint64(len(c.args))
	}
	if c.etc != nil {
		mem += uint64(unsafe.Sizeof(Value{})) * uint64(len(c.etc))
	}
	return mem
}

func retainedErroredGoContMemory(c Cont) uint64 {
	var mem uint64
	for c != nil {
		next := c.Next()
		if h, ok := c.(*messageHandlerCont); ok {
			if g, ok := h.c.(*GoCont); ok {
				mem += chargedGoContMemory(g)
			}
		} else if g, ok := c.(*GoCont); ok {
			mem += chargedGoContMemory(g)
		}
		c = next
	}
	return mem
}

// TestGoContReleaseOnDeadCoroutine checks that memory accounting never drops
// below the Go continuation memory a dead coroutine still retains for a
// traceback.  Error handling may drop the argument slices, but the coroutine
// itself keeps the continuation object.  Run this both for a light thread and
// for one that needed a goroutine.
func TestGoContReleaseOnDeadCoroutine(t *testing.T) {
	for _, tc := range []struct {
		name    string
		noYield bool
	}{
		{name: "light", noYield: true},
		{name: "goroutine", noYield: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testGoContReleaseOnDeadCoroutine(t, tc.noYield)
		})
	}
}

func testGoContReleaseOnDeadCoroutine(t *testing.T, noYield bool) {
	t.Helper()
	r := New(io.Discard)
	mt := r.MainThread()
	var opts []GoFunctionOption
	if noYield {
		opts = append(opts, NoYieldAcross)
	}
	failfn := NewGoFunction(func(t *Thread, c *GoCont) (Cont, error) {
		return nil, errors.New("intentional error")
	}, "failfn", 2, true, opts...)
	SolemnlyDeclareCompliance(ComplyCpuSafe|ComplyMemSafe, failfn)

	const threads = 4
	const varargs = 100000
	resumeArgs := make([]Value, varargs)
	for i := range resumeArgs {
		resumeArgs[i] = IntValue(int64(i))
	}

	var cos []*Thread
	ctx, err := mt.CallContext(RuntimeContextDef{
		HardLimits: RuntimeResources{Cpu: 1000000, Memory: 20000000},
	}, func() error {
		for i := 0; i < threads; i++ {
			co := NewThread(r)
			co.Start(failfn)
			_, err := co.Resume(mt, resumeArgs)
			if err == nil {
				t.Error("expected error from coroutine body")
			}
			cos = append(cos, co)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	var retained uint64
	for _, co := range cos {
		if tb := r.Traceback("", co.CurrentCont()); tb != "in function failfn (file [Go])" {
			t.Errorf("dead coroutine traceback changed: %q", tb)
		}
		retained += retainedErroredGoContMemory(co.CurrentCont())
		for c := co.CurrentCont(); c != nil; c = c.Next() {
			if h, ok := c.(*messageHandlerCont); ok {
				if g, ok := h.c.(*GoCont); ok && (len(g.args) != 0 || len(g.etc) != 0) {
					t.Errorf("dead coroutine still references %d declared and %d variadic argument slots", len(g.args), len(g.etc))
				}
			}
		}
	}
	if mem := ctx.UsedResources().Memory; mem < retained {
		t.Errorf("counted memory below retained Go continuation memory: counted=%d retained=%d", mem, retained)
	}
}
