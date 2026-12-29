//go:build !noquotas
// +build !noquotas

package runtime

import (
	"fmt"
	"strings"
	"time"

	"github.com/arnodel/golua/safeio"
)

const QuotasAvailable = true

// When tracking time, the runtimeContextManager will take the opportunity to
// update the time spent in the context when the CPU is increased.  It doesn't
// do that every time because it would slow down the runtime too much for little
// benefit.  This value sets the amount of CPU required that triggers a time
// update.
const cpuThresholdIncrement = 10000

type runtimeContextManager struct {
	hardLimits    RuntimeResources
	softLimits    RuntimeResources
	usedResources RuntimeResources

	requiredFlags ComplianceFlags

	status RuntimeContextStatus

	parent *runtimeContextManager

	// id numbers the contexts of a runtime in the order they were pushed,
	// from lastID which they share; the root is 0.  As contexts nest, a
	// live context with a smaller id than another is its ancestor.
	id     uint64
	lastID *uint64

	// live is the manager that holds the current context, which is this one
	// unless this is the copy of an ancestor or of a finished context.
	live *runtimeContextManager

	// handle stands for this context outside the manager, see contextHandle.
	handle *contextHandle

	messageHandler Callable

	// The continuation that was running when the context started: the
	// protected calls further down its chain were made outside the context.
	startCont Cont

	trackCpu         bool
	trackMem         bool
	trackTime        bool
	stopLevel        StopLevel
	startTime        uint64
	nextCpuThreshold uint64

	weakRefPool *WeakPool
	gcPolicy    GCPolicy

	fsAccess *safeio.FSAccess

	// workDir is the directory relative paths resolve against, or empty for
	// the process's working directory.
	workDir string
}

var _ RuntimeContext = (*runtimeContextManager)(nil)

func (m *runtimeContextManager) initRoot() {
	m.lastID = new(uint64)
	m.live = m
	m.handle = &contextHandle{live: m}
	m.gcPolicy = IsolateGCPolicy
	m.weakRefPool = NewWeakPool()
	m.fsAccess = safeio.Unrestricted
}

func (m *runtimeContextManager) HardLimits() RuntimeResources {
	return m.hardLimits
}

func (m *runtimeContextManager) SoftLimits() RuntimeResources {
	return m.softLimits
}

func (m *runtimeContextManager) UsedResources() RuntimeResources {
	return m.usedResources
}

func (m *runtimeContextManager) Status() RuntimeContextStatus {
	return m.status
}

func (m *runtimeContextManager) setStatus(st RuntimeContextStatus) {
	m.status = st
}

func (m *runtimeContextManager) RequiredFlags() ComplianceFlags {
	return m.requiredFlags
}

func (m *runtimeContextManager) CheckRequiredFlags(flags ComplianceFlags) error {
	missingFlags := m.requiredFlags &^ flags
	if missingFlags != 0 {
		return fmt.Errorf("missing flags: %s", strings.Join(missingFlags.Names(), " "))
	}
	return nil
}

func (m *runtimeContextManager) Parent() RuntimeContext {
	if m.parent == nil {
		return nil
	}
	return m.parent.handle
}

// SetStopLevel asks for the context to stop.  A HardStop terminates it, which
// ends the contexts that run inside it too: the current one is terminated now,
// and each of the others, up to and including m, when it is current again (see
// PopContext).  A context that has finished is not affected.
func (m *runtimeContextManager) SetStopLevel(stopLevel StopLevel) {
	m.stopLevel |= stopLevel
	if stopLevel&HardStop == 0 || m.status != StatusLive {
		return
	}
	for c := m.live; c != m; c = c.parent {
		c.stopLevel |= HardStop
	}
	// Not m.KillContext(): the panic unwinds the current context, so m would
	// be marked as killed and go on running, with limits that no longer
	// apply.
	m.live.KillContext()
}

func (m *runtimeContextManager) Due() bool {
	return m.stopLevel&SoftStop != 0 || !m.softLimits.Dominates(m.usedResources)
}

// RuntimeContext returns the current context.  What it returns stands for that
// context from then on, also when it is not the current one any more.
func (m *runtimeContextManager) RuntimeContext() RuntimeContext {
	return m.handle
}

func (m *runtimeContextManager) PushContext(ctx RuntimeContextDef) {
	if m.trackTime {
		m.updateTimeUsed()
	}
	parent := *m
	m.startTime = now()
	m.hardLimits = m.hardLimits.Remove(m.usedResources).Merge(ctx.HardLimits)
	m.softLimits = m.hardLimits.Merge(m.softLimits).Merge(ctx.SoftLimits)
	m.usedResources = RuntimeResources{}
	m.requiredFlags |= ctx.RequiredFlags

	if ctx.HardLimits.Cpu > 0 {
		m.requiredFlags |= ComplyCpuSafe
	}
	if ctx.HardLimits.Memory > 0 {
		m.requiredFlags |= ComplyMemSafe
	}
	if ctx.HardLimits.Millis > 0 {
		m.requiredFlags |= ComplyTimeSafe
	}
	if ctx.FSAccess != nil {
		if ctx.FSAccess.Parent() != m.fsAccess {
			panic("RuntimeContextDef.FSAccess must be derived from the current context's FSAccess")
		}
		m.fsAccess = ctx.FSAccess
		m.requiredFlags |= ComplyIoSafe
	} else if m.requiredFlags&ComplyIoSafe != 0 && m.fsAccess.IsUnrestricted() {
		m.fsAccess = safeio.NoAccess
	}
	m.trackTime = m.hardLimits.Millis > 0 || m.softLimits.Millis > 0
	m.trackCpu = m.hardLimits.Cpu > 0 || m.softLimits.Cpu > 0 || m.trackTime
	m.trackMem = m.hardLimits.Memory > 0 || m.softLimits.Memory > 0
	m.workDir = resolveWorkDir(m.workDir, ctx.WorkDir)
	m.status = StatusLive
	m.messageHandler = ctx.MessageHandler
	m.parent = &parent
	*m.lastID++
	m.id = *m.lastID
	m.handle = &contextHandle{live: m.live}
	if ctx.GCPolicy == IsolateGCPolicy || ctx.HardLimits.Millis > 0 || ctx.HardLimits.Cpu > 0 || ctx.HardLimits.Memory > 0 {
		m.weakRefPool = NewWeakPool()
		m.gcPolicy = IsolateGCPolicy
	} else {
		m.weakRefPool = parent.weakRefPool
		m.gcPolicy = ShareGCPolicy
	}
}

func (m *runtimeContextManager) GCPolicy() GCPolicy {
	return m.gcPolicy
}

func (m *runtimeContextManager) PopContext() RuntimeContext {
	if m == nil || m.parent == nil {
		return nil
	}
	if m.gcPolicy == IsolateGCPolicy {
		m.weakRefPool.ExtractAllMarkedFinalize()
		releaseResources(m.weakRefPool.ExtractAllMarkedRelease())
	}
	if m.fsAccess != m.parent.fsAccess {
		_ = m.fsAccess.Close()
	}
	mCopy := *m
	if mCopy.status == StatusLive {
		mCopy.status = StatusDone
	}
	mCopy.handle.final = &mCopy
	// The parent is the current context again before it is charged what the
	// popped context used, because that charge can terminate the parent.  If
	// it was charged first, the termination would leave the popped context
	// in place, and the next pop would remove the wrong one.
	*m = *m.parent
	// All of the charge is recorded before anything can terminate the parent,
	// so that the parent's own parent is charged for it in turn.
	if m.trackCpu {
		m.usedResources.Cpu += mCopy.usedResources.Cpu
	}
	if m.trackMem {
		m.usedResources.Memory += mCopy.usedResources.Memory
	}
	if m.stopLevel&HardStop != 0 {
		// It was stopped while it was not current, see SetStopLevel.
		m.KillContext()
	}
	// The amounts are recorded already: these test the limits.
	m.RequireCPU(0)
	m.RequireMem(0)
	if m.trackTime {
		m.updateTimeUsed()
	}
	return mCopy.handle
}

func (m *runtimeContextManager) RequireCPU(cpuAmount uint64) {
	if m.trackCpu {
		// The path with limit is "outlined" so RequireCPU can be inlined,
		// minimising the overhead when there is no limit.
		m.requireCPU(cpuAmount)
	}
}

//go:noinline
func (m *runtimeContextManager) requireCPU(cpuAmount uint64) {
	if m.stopLevel&HardStop != 0 {
		m.KillContext()
	}
	cpuUsed := m.usedResources.Cpu + cpuAmount
	// The amount is recorded before the limit is tested, so that it counts
	// even if it terminates the context.  Some callers do their work first and
	// ask for its CPU afterwards (a pattern match does), and without this a
	// context terminated by such a request would charge its parent nothing
	// for that work.
	m.usedResources.Cpu = cpuUsed
	if atLimit(cpuUsed, m.hardLimits.Cpu) {
		m.TerminateContext("CPU limit of %d exceeded", m.hardLimits.Cpu)
	}
	if m.trackTime && m.nextCpuThreshold <= cpuUsed {
		m.nextCpuThreshold = cpuUsed + cpuThresholdIncrement
		m.updateTimeUsed()
	}
}

func (m *runtimeContextManager) UnusedCPU() uint64 {
	return m.hardLimits.Cpu - m.usedResources.Cpu
}

func (m *runtimeContextManager) RequireMem(memAmount uint64) {
	if m.trackMem {
		// The path with limit is "outlined" so RequireMem can be inlined,
		// minimising the overhead when there is no limit.
		m.requireMem(memAmount)
	}
}

//go:noinline
func (m *runtimeContextManager) requireMem(memAmount uint64) {
	if m.stopLevel&HardStop != 0 {
		m.KillContext()
	}
	memUsed := m.usedResources.Memory + memAmount
	// The amount is recorded before the limit is tested, so that it counts
	// even if it terminates the context.  Some callers have the memory in use
	// by the time they ask for it (a table that grows does), and without this
	// a context terminated by such a request would charge its parent nothing
	// for memory that can outlive it.
	m.usedResources.Memory = memUsed
	if atLimit(memUsed, m.hardLimits.Memory) {
		m.TerminateContext("memory limit of %d exceeded", m.hardLimits.Memory)
	}
}

func (m *runtimeContextManager) RequireSize(sz uintptr) (mem uint64) {
	mem = uint64(sz)
	m.RequireMem(mem)
	return
}

func (m *runtimeContextManager) RequireArrSize(sz uintptr, n int) (mem uint64) {
	mem = uint64(sz) * uint64(n)
	m.RequireMem(mem)
	return
}

func (m *runtimeContextManager) RequireBytes(n int) (mem uint64) {
	mem = uint64(n)
	m.RequireMem(mem)
	return
}

func (m *runtimeContextManager) ReleaseMem(memAmount uint64) {
	// Releasing memory is less reliable than requiring it: it can be
	// released in a context other than the one it was charged to.  A
	// context can't use less than nothing, and a panic here can happen on a
	// coroutine's goroutine, where nothing recovers it.
	if m.hardLimits.Memory > 0 {
		m.usedResources.Memory -= min(memAmount, m.usedResources.Memory)
	}
}

// contextID returns the id of the current context, for releaseMemIn.
func (m *runtimeContextManager) contextID() uint64 {
	return m.id
}

// releaseMemIn releases memory that was required in the context with the
// given id, which need not be the current one.  If that context is live, the
// memory goes back to it.  If it has finished, its usage was charged to its
// parent, or further up if that has finished too: to its deepest live
// ancestor, which is the deepest live context with a smaller id.
func (m *runtimeContextManager) releaseMemIn(id uint64, memAmount uint64) {
	c := m
	for c.id > id && c.parent != nil {
		c = c.parent
	}
	c.ReleaseMem(memAmount)
}

func (m *runtimeContextManager) ReleaseSize(sz uintptr) {
	m.ReleaseMem(uint64(sz))
}

func (m *runtimeContextManager) ReleaseArrSize(sz uintptr, n int) {
	m.ReleaseMem(uint64(sz) * uint64(n))
}

func (m *runtimeContextManager) ReleaseBytes(n int) {
	m.ReleaseMem(uint64(n))
}

func (m *runtimeContextManager) UnusedMem() uint64 {
	return m.hardLimits.Memory - m.usedResources.Memory
}

func (m *runtimeContextManager) updateTimeUsed() {
	m.usedResources.Millis = now() - m.startTime
	if atLimit(m.usedResources.Millis, m.hardLimits.Millis) {
		m.TerminateContext("time limit of %d exceeded", m.hardLimits.Millis)
	}
}

// LinearUnused returns an amount of resource combining memory and cpu.  It is
// useful when calling functions whose time complexity is a linear function of
// the size of their output.  As cpu ticks are "smaller" than memory ticks, the
// cpuFactor arguments allows specifying an increased "weight" for cpu ticks.
func (m *runtimeContextManager) LinearUnused(cpuFactor uint64) uint64 {
	mem := m.UnusedMem()
	cpu := m.UnusedCPU() * cpuFactor
	switch {
	case cpu == 0:
		return mem
	case mem == 0:
		return cpu
	case cpu > mem:
		return mem
	default:
		return cpu
	}
}

// LinearRequire can be used to actually consume (part of) the resource budget
// returned by LinearUnused (with the same cpuFactor).  It requests amt of
// memory and amt / cpuFactor of CPU.
//
// Both amounts are recorded before either limit is tested, so they both count
// when one of them terminates the context.
func (m *runtimeContextManager) LinearRequire(cpuFactor uint64, amt uint64) {
	if m.trackMem {
		m.usedResources.Memory += amt
	}
	m.RequireCPU(amt / cpuFactor)
	// The memory is recorded already: this tests its limit.
	m.RequireMem(0)
}

// KillContext forcefully terminates the context with the message "force kill".
func (m *runtimeContextManager) KillContext() {
	m.TerminateContext("force kill")
}

// TerminateContext forcefully terminates the context with the given message.
func (m *runtimeContextManager) TerminateContext(format string, args ...interface{}) {
	if m.status != StatusLive {
		return
	}
	m.status = StatusKilled
	panic(ContextTerminationError{
		message: fmt.Sprintf(format, args...),
	})
}

// FSAccess returns the filesystem access allowed in the current context.
func (m *runtimeContextManager) FSAccess() *safeio.FSAccess {
	return m.fsAccess
}

// WorkDir returns the directory relative paths resolve against in the current
// context, or the empty string for the process's working directory.
func (m *runtimeContextManager) WorkDir() string {
	return m.workDir
}

// Current unix time in ms
func now() uint64 {
	return uint64(time.Now().UnixNano() / 1e6)
}
