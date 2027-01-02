package runtime

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"

	"github.com/arnodel/golua/runtime/internal/luagc"
)

// A Runtime is a Lua runtime.  It contains all the global state of the runtime
// (in particular a reference to the global environment and the main thread).
//
// A Runtime, and the values that belong to it, must not be used by several
// goroutines at the same time.  Different Runtimes can run at the same time.
type Runtime struct {
	globalEnv *Table // The global table

	stringMeta *Table // Metatable for all string values
	numberMeta *Table // Metatable for all numeric values
	boolMeta   *Table // Metatable for all boolan values
	nilMeta    *Table // Metatable for nil

	Stdout     io.Writer // This is useful for testing / repls
	mainThread *Thread   // An initialised Runtimes comes with this thread
	gcThread   *Thread   // Thread for running Lua finalizers
	registry   *Table    // The registry table can store data global to the runtime

	resumeDepth int // How deep resumes of light threads are nested (see lightthread.go)

	warner         Warner // Lua 5.4 introduces a warning system, implemented by this
	reservedGlobal bool   // when true, "global" is a reserved keyword (LUA_COMPAT_GLOBAL off)

	exit func(code int) // Ends the program for os.exit, os.Exit if nil (see SetExit)

	// This has an almost empty implementation when the noquotas build tag is
	// set.  It should allow the compiler to compile away almost all runtime
	// context manager methods.
	runtimeContextManager

	// Object pools used to minimise the overhead of Go memory management.
	regPool     valuePool   // Reuses register arrays ([]Value).
	argsPool    valuePool   // Reuses argument arrays ([]Value).
	luaContPool luaContPool // Reuses Lua continuations.
	goContPool  goContPool  // Reuses Go continuations.
}

type runtimeOptions struct {
	regPoolSize       uint
	reservedGlobal    bool
	runtimeContextDef *RuntimeContextDef
}

var defaultRuntimeOptions = runtimeOptions{
	regPoolSize: regPoolSize,
}

// A RuntimeOption configures the Runtime.
type RuntimeOption func(*runtimeOptions)

// WithRegPoolSize sets how many released register and argument slices
// of the smallest size class (capacity 8) a new Runtime keeps for reuse; each
// larger class keeps half as many as the one before.  The default is 64.
func WithRegPoolSize(sz uint) RuntimeOption {
	return func(rtOpts *runtimeOptions) {
		rtOpts.regPoolSize = sz
	}
}

// WithRegSetMaxAge does nothing: released register sets are kept until
// reused, by size class, and no longer age.
//
// Deprecated: it is kept so that existing callers still compile.
func WithRegSetMaxAge(age uint) RuntimeOption {
	return func(rtOpts *runtimeOptions) {}
}

func WithRuntimeContext(def RuntimeContextDef) RuntimeOption {
	return func(rtOpts *runtimeOptions) {
		rtOpts.runtimeContextDef = &def
	}
}

// WithReservedGlobal makes "global" a reserved keyword in the scanner.
// By default "global" is a context-sensitive soft keyword handled by the
// parser, matching Lua 5.5 with LUA_COMPAT_GLOBAL defined.
func WithReservedGlobal() RuntimeOption {
	return func(rtOpts *runtimeOptions) {
		rtOpts.reservedGlobal = true
	}
}

// New returns a new pointer to a Runtime with the given stdout.  Call Close when
// done with it.
func New(stdout io.Writer, opts ...RuntimeOption) *Runtime {
	rtOpts := defaultRuntimeOptions
	for _, opt := range opts {
		opt(&rtOpts)
	}
	r := &Runtime{
		globalEnv:      NewTable(),
		Stdout:         stdout,
		registry:       NewTable(),
		warner:         NewLogWarner(os.Stderr, "Lua warning: "),
		reservedGlobal: rtOpts.reservedGlobal,
		regPool:        mkValuePool(rtOpts.regPoolSize),
		argsPool:       mkValuePool(rtOpts.regPoolSize),
	}

	mainThread := NewThread(r)
	mainThread.status = ThreadOK
	r.mainThread = mainThread

	gcThread := NewThread(r)
	gcThread.status = ThreadOK
	r.gcThread = gcThread

	r.runtimeContextManager.initRoot()

	if rtOpts.runtimeContextDef != nil {
		r.PushContext(*rtOpts.runtimeContextDef)
	}

	return r
}

// GlobalEnv returns the global environment of the runtime.
func (r *Runtime) GlobalEnv() *Table {
	return r.globalEnv
}

// Registry returns the Value associated with key in the runtime's registry.
func (r *Runtime) Registry(key Value) Value {
	return r.registry.Get(key)
}

// SetRegistry sets the value associated with the key k to v in the registry.
func (r *Runtime) SetRegistry(k, v Value) {
	r.SetTable(r.registry, k, v)
}

// MainThread returns the runtime's main thread.
func (r *Runtime) MainThread() *Thread {
	return r.mainThread
}

// SetStringMeta sets the runtime's string metatable (all strings in a runtime
// have the same metatable).
func (r *Runtime) SetStringMeta(meta *Table) {
	r.stringMeta = meta
}

// SetWarner replaces the current warner (Lua 5.4)
func (r *Runtime) SetWarner(warner Warner) {
	r.warner = warner
}

// Warn emits a warning with the given message (Lua 5.4).  The default warner is
// off to start with.  It can be switch on / off by sending it a message "@on" /
// "@off".
func (r *Runtime) Warn(msgs ...string) {
	if r.warner != nil {
		r.warner.Warn(msgs...)
	}
}

// RawMetatable returns the raw metatable for a value (that is, not looking at
// the metatable's '__metatable' key).
func (r *Runtime) RawMetatable(v Value) *Table {
	if v.IsNil() {
		return r.nilMeta
	}
	switch v.Type() {
	case StringType:
		return r.stringMeta
	case FloatType, IntType:
		return r.numberMeta
	case BoolType:
		return r.boolMeta
	case TableType:
		return v.AsTable().Metatable()
	case UserDataType:
		return v.AsUserData().Metatable()
	default:
		return nil
	}
}

// SetRawMetatable sets the metatable for value v to meta.
func (r *Runtime) SetRawMetatable(v Value, meta *Table) {
	if v.IsNil() {
		r.nilMeta = meta
	}
	switch v.Type() {
	case StringType:
		r.stringMeta = meta
	case FloatType, IntType:
		r.numberMeta = meta
	case BoolType:
		r.boolMeta = meta
	case TableType:
		tbl := v.AsTable()
		tbl.SetMetatable(meta)
		if !RawGet(meta, MetaFieldGcValue).IsNil() {
			r.addFinalizer(tbl, luagc.Finalize)
		}
	case UserDataType:
		udata := v.AsUserData()
		udata.SetMetatable(meta)
		r.addFinalizer(udata, udata.MarkFlags())
	default:
		// Should there be an error here?
	}
}

func (r *Runtime) addFinalizer(ref luagc.Value, flags luagc.MarkFlags) {
	if flags != 0 {
		r.weakRefPool.Mark(ref, flags)
	}
}

func (r *Runtime) runPendingFinalizers() {

	// Running finalizers may panic if we run out of resources
	pendingFinalize := r.weakRefPool.ExtractPendingFinalize()
	if len(pendingFinalize) > 0 {
		r.runFinalizers(pendingFinalize)
	}

	// If we get there, releasing resources should not panic
	pendingRelease := r.weakRefPool.ExtractPendingRelease()
	if len(pendingRelease) > 0 {
		releaseResources(pendingRelease)
	}
}

func (r *Runtime) runFinalizers(refs []luagc.Value) {
	for _, ref := range refs {
		term := NewTerminationWith(nil, 0, false)
		v := AsValue(ref)
		err, _ := metacall(r.gcThread, v, metaGc, []Value{v}, term)
		if err != nil {
			r.Warn(fmt.Sprintf("error in finalizer: %s", err))
		}
	}
}

func (t *Thread) CollectGarbage() {
	if t != t.gcThread {
		runtime.GC()
		runtime.GC() // Ensure AddCleanup callbacks from the first cycle have run
		t.runPendingFinalizers()
	}
}

// Close ends the use of r: it calls the __gc metamethods that have not run yet,
// releases the resources that Lua values still hold, such as open files, and
// ends any runtime context still in place.
//
// It is meant to be deferred right after New:
//
//	r := New(stdout)
//	defer r.Close(nil)
//
// Deferred like this, it also recovers from the panic that ends a context when
// it runs out of a resource.  Pass a pointer to an error to receive it: it is
// stored there unless there is an error already.  Other panics carry on.
//
// The garbage collector frees the memory of a runtime that is dropped without
// being closed, but its remaining __gc metamethods are never called.
func (r *Runtime) Close(err *error) {
	keepTermination(recover(), err)
	r.closeContexts(err)
}

// closeContexts ends the current context and then the ones it runs in.  For
// each, it runs the finalizers that are left and pops the context, or releases
// the resources of the runtime if it's the root context.
//
// Each step is deferred, so that it happens even if the one before panics.
func (r *Runtime) closeContexts(err *error) {
	if r.parent == nil {
		defer func() {
			releaseResources(r.weakRefPool.ExtractAllMarkedRelease())
		}()
	} else {
		defer r.closeContexts(err)
		defer func() {
			// The parent is charged for what this context used, which can
			// terminate it.
			defer recoverTermination(err)
			r.PopContext()
		}()
	}
	defer recoverTermination(err)
	r.runFinalizers(r.weakRefPool.ExtractAllMarkedFinalize())
}

// recoverTermination, when deferred, recovers from the panic that ends a
// context and keeps its error in err.  Other panics carry on.
func recoverTermination(err *error) {
	keepTermination(recover(), err)
}

// keepTermination stores the recovered value p in err, unless err is nil or
// has an error already.  It panics with p if it isn't a termination error.
func keepTermination(p any, err *error) {
	if p == nil {
		return
	}
	termErr, ok := p.(ContextTerminationError)
	if !ok {
		panic(p)
	}
	if err != nil && *err == nil {
		*err = termErr
	}
}

// Metatable returns the metatalbe of v (looking for '__metatable' in the raw
// metatable).
func (r *Runtime) Metatable(v Value) Value {
	meta := r.RawMetatable(v)
	if meta == nil {
		return NilValue
	}
	metam := RawGet(meta, metaNames[metaMetatable])
	if metam != NilValue {
		return metam
	}
	return TableValue(meta)
}

// Set a value in a table, requiring memory if needed, and always consuming >0
// CPU.
func (r *Runtime) SetTable(t *Table, k, v Value) {
	r.RequireCPU(1)
	r.RequireMem(t.Set(k, v))
}

var errTableIndexIsNil = errors.New("table index is nil")
var errTableIndexIsNaN = errors.New("table index is NaN")

// SetTableCheck sets k => v in table T if possible, returning an error if k is
// nil or NaN.
func (r *Runtime) SetTableCheck(t *Table, k, v Value) error {
	if k.IsNil() {
		return errTableIndexIsNil
	}
	if k.IsNaN() {
		return errTableIndexIsNaN
	}
	r.SetTable(t, k, v)
	return nil
}

func (r *Runtime) metaGetS(v Value, k string) Value {
	if id, ok := metaIDs[k]; ok {
		return r.metaGet(v, id)
	}
	meta := r.RawMetatable(v)
	if meta == nil {
		return NilValue
	}
	return meta.getString(StringValue(k))
}

// metaGet returns the metamethod id of v's metatable, or nil, from the
// metatable's cache.
func (r *Runtime) metaGet(v Value, id metaID) Value {
	meta := r.RawMetatable(v)
	if meta == nil {
		return NilValue
	}
	return meta.metaField(id)
}
