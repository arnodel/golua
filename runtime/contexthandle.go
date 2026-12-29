//go:build !noquotas
// +build !noquotas

package runtime

// A contextHandle is the RuntimeContext that stands for one context, for as
// long as anything refers to it: while the context is current, while others
// run inside it, and after it has finished.  Each context gets one when it is
// pushed.
//
// The runtimeContextManager cannot be used for that.  The live one always
// holds the current context, whichever that is, and each push or pop changes
// what it holds: the ancestors of the current context are copies.
type contextHandle struct {
	live  *runtimeContextManager // The live manager
	final *runtimeContextManager // The state the context finished in, nil until then
}

var _ RuntimeContext = (*contextHandle)(nil)

// get returns where the state of the context is now: in the live manager if
// it is current, in one of its ancestors if others run inside it, or in the
// copy made when it finished.
func (h *contextHandle) get() *runtimeContextManager {
	if h.final != nil {
		return h.final
	}
	m := h.live
	for m.handle != h {
		m = m.parent
	}
	return m
}

func (h *contextHandle) HardLimits() RuntimeResources     { return h.get().HardLimits() }
func (h *contextHandle) SoftLimits() RuntimeResources     { return h.get().SoftLimits() }
func (h *contextHandle) UsedResources() RuntimeResources  { return h.get().UsedResources() }
func (h *contextHandle) Status() RuntimeContextStatus     { return h.get().Status() }
func (h *contextHandle) Parent() RuntimeContext           { return h.get().Parent() }
func (h *contextHandle) RequiredFlags() ComplianceFlags   { return h.get().RequiredFlags() }
func (h *contextHandle) SetStopLevel(stopLevel StopLevel) { h.get().SetStopLevel(stopLevel) }
func (h *contextHandle) Due() bool                        { return h.get().Due() }
func (h *contextHandle) GCPolicy() GCPolicy               { return h.get().GCPolicy() }
