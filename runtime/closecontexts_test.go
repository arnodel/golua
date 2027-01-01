//go:build !noquotas

package runtime

import (
	"errors"
	"io"
	"runtime"
	"testing"
)

type closeRecorder struct{ closed bool }

func (c *closeRecorder) ReleaseResources(*UserData) { c.closed = true }

// What a context used is charged to its parent when it ends, which can
// terminate the parent.  Closing a runtime with such contexts still in place
// (a coroutine suspended inside them leaves them there) ends them all, and
// gives the error rather than panicking.
func TestCloseTerminatesParent(t *testing.T) {
	r := New(io.Discard)
	rec := new(closeRecorder)
	u := r.NewUserDataValue(rec, nil)
	def := RuntimeContextDef{HardLimits: RuntimeResources{Memory: 1000}}
	r.PushContext(def)
	r.RequireMem(600)
	r.PushContext(RuntimeContextDef{})
	r.PushContext(def)
	// The innermost context can only use 400, and is over that.
	err := func() (err error) {
		defer r.Close(&err)
		r.RequireMem(600)
		return nil
	}()
	var termErr ContextTerminationError
	if !errors.As(err, &termErr) {
		t.Errorf("got error %v, want a termination error", err)
	}
	if r.parent != nil {
		t.Error("a context is still in place")
	}
	if !rec.closed {
		t.Error("a value of the root context wasn't released")
	}
	runtime.KeepAlive(u)
}

// A panic that doesn't come from a limit carries on, once the contexts are
// closed.
func TestCloseOtherPanic(t *testing.T) {
	r := New(io.Discard)
	rec := new(closeRecorder)
	u := r.NewUserDataValue(rec, nil)
	r.PushContext(RuntimeContextDef{GCPolicy: IsolateGCPolicy})
	meta := NewTable()
	r.SetEnvGoFunc(meta, "__gc", func(*Thread, *GoCont) (Cont, error) { panic("from a finalizer") }, 1, false)
	tbl := NewTable()
	r.SetRawMetatable(TableValue(tbl), meta)
	func() {
		defer func() {
			if p := recover(); p != "from a finalizer" {
				t.Errorf("recovered %v, want the finalizer's panic", p)
			}
		}()
		r.Close(nil)
	}()
	if r.parent != nil || !rec.closed {
		t.Errorf("context still in place: %t, root value released: %t", r.parent != nil, rec.closed)
	}
	runtime.KeepAlive(u)
	runtime.KeepAlive(tbl)
}
