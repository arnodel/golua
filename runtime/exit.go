package runtime

import "os"

// SetExit sets the function that ends the program when Lua code calls
// os.exit.  It is given the exit code, once the runtime has done its part (see
// Thread.Exit).  The default is os.Exit, which nil restores.
//
// A program that embeds golua can use it to do some work of its own before it
// ends, or to end the Lua code only.  For the latter exit can just return:
// the Lua code stops there, as if its context had been killed, which pcall
// does not catch.  Deferring Runtime.Close recovers from that.  Lua code must
// not run in the runtime again after it.
func (r *Runtime) SetExit(exit func(code int)) {
	r.exit = exit
}

// Exit ends the program with the given exit code, the way os.exit does.  It
// must be called by the code that t is running, and does not return.
//
// The resources that Lua values hold are released first, so that the data
// written to open files is saved.  No Lua code runs, unless closeState is true.
// Then the to-be-closed variables of the main thread that are pending are
// closed and the __gc metamethods are called before that, as when the runtime
// is closed.  The variables of other threads are not closed, as in Lua, even
// if t is one of them.
//
// Unlike Close, it leaves the runtime contexts in place: the code it is called
// from is still running in them.
func (t *Thread) Exit(code int, closeState bool) {
	if closeState {
		t.closeMainThread()
		t.forEachWeakPool(func(p *WeakPool) {
			t.runFinalizers(p.ExtractAllMarkedFinalize())
		})
	}
	t.forEachWeakPool(func(p *WeakPool) {
		releaseResources(p.ExtractAllMarkedRelease())
	})
	if t.exit == nil {
		os.Exit(code)
	}
	t.exit(code)

	// The program goes on, so only the Lua code ends.  Stopping the root
	// context ends all those inside it.
	root := t.RuntimeContext()
	for p := root.Parent(); p != nil; p = root.Parent() {
		root = p
	}
	root.SetStopLevel(HardStop)
	// Without quotas a context cannot be stopped from outside.
	t.TerminateContext("force kill")
}

// closeMainThread closes the pending to-be-closed variables of the main
// thread.  If t is another thread then the main thread is waiting for it (or
// for one that waits for it, and so on), and nothing else uses its state.
func (t *Thread) closeMainThread() {
	main := t.mainThread
	if t != main {
		// The main thread's goroutine is receiving from its channel.  If a
		// handler resumes a coroutine, what that yields must come here and
		// not there, so it needs another channel.
		ch := main.resumeCh
		main.resumeCh = nil
		defer func() { main.resumeCh = ch }()
	}
	// As the program is ending, an error in a handler is only passed to the
	// next one.
	_ = main.cleanupCloseStack(nil, 0, nil)
}

// forEachWeakPool calls f with the pool of the current context and those of
// the contexts it is in, the innermost first.
func (r *Runtime) forEachWeakPool(f func(*WeakPool)) {
	var last *WeakPool
	for m := &r.runtimeContextManager; m != nil; m = m.parent {
		// A context can share the pool of its parent.
		if m.weakRefPool != last {
			last = m.weakRefPool
			f(last)
		}
	}
}
