package debuglib

import (
	"errors"
	"strings"

	"github.com/arnodel/golua/lib/packagelib"
	rt "github.com/arnodel/golua/runtime"
)

// LibLoader can load the debug lib.
var LibLoader = packagelib.Loader{
	Load: load,
	Name: "debug",
}

func load(r *rt.Runtime) (rt.Value, func()) {
	pkg := rt.NewTable()
	pkgVal := rt.TableValue(pkg)
	r.SetEnv(r.GlobalEnv(), "debug", pkgVal)

	rt.SolemnlyDeclareCompliance(
		rt.ComplyCpuSafe|rt.ComplyMemSafe|rt.ComplyTimeSafe|rt.ComplyIoSafe,

		r.SetEnvGoFunc(pkg, "gethook", gethook, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "getinfo", getinfo, 3, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "getupvalue", getupvalue, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "setupvalue", setupvalue, 3, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "upvaluejoin", upvaluejoin, 4, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "setmetatable", setmetatable, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "sethook", sethook, 4, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "traceback", traceback, 3, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "upvalueid", upvalueid, 2, false, rt.NoYieldAcross),
	)

	return pkgVal, nil
}

func getinfo(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	var (
		thread *rt.Thread
		info   *rt.DebugInfo
		what   string
		fIdx   int
	)
	thread, ok := c.Arg(0).TryThread()
	if !ok {
		thread = t
	} else {
		fIdx = 1
	}
	if c.NArgs() < 1+fIdx {
		return nil, errors.New("missing argument: f")
	}
	switch arg := c.Arg(fIdx); arg.Type() {
	case rt.IntType:
		info = levelInfo(thread, arg.AsInt())
	case rt.FunctionType:
		info = functionInfo(arg.AsCallable())
	case rt.FloatType:
		idx, tp := rt.FloatToInt(arg.AsFloat())
		if tp != rt.IsInt {
			return nil, errors.New("f should be an integer or function")
		}
		info = levelInfo(thread, idx)
	default:
		return nil, errors.New("f should be an integer or function")
	}
	// TODO: support what arg
	_ = what
	next := c.Next()
	if info == nil {
		t.Push1(next, rt.NilValue)
	} else {
		res := t.NewTableWithCapacity(0, 3)
		t.SetEnv(res, "name", rt.StringValue(info.Name))
		t.SetEnv(res, "currentline", rt.IntValue(int64(info.CurrentLine)))
		t.SetEnv(res, "source", rt.StringValue(info.Source))
		t.Push1(next, rt.TableValue(res))
	}
	return next, nil
}

// levelInfo returns the debug info of what is running at the given level of the
// thread's stack, or nil if the stack has fewer levels.
func levelInfo(thread *rt.Thread, level int64) *rt.DebugInfo {
	cont := thread.CurrentCont()
	for level > 0 && cont != nil {
		cont = cont.Parent()
		level--
	}
	if cont == nil {
		return nil
	}
	return cont.DebugInfo()
}

// functionInfo returns the debug info of f, or nil if it is of a type that has
// none.  Lua functions and Go functions do.
func functionInfo(f rt.Callable) *rt.DebugInfo {
	if f, ok := f.(interface{ DebugInfo() *rt.DebugInfo }); ok {
		return f.DebugInfo()
	}
	return nil
}

func getupvalue(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.CheckNArgs(2); err != nil {
		return nil, err
	}
	f, err := c.ClosureArg(0)
	if err != nil {
		return nil, err
	}
	upv, err := c.IntArg(1)
	if err != nil {
		return nil, err
	}
	up := int(upv) - 1
	next := c.Next()
	if up >= 0 && up < int(f.Code.UpvalueCount) {
		t.Push(next, rt.StringValue(f.Code.UpNames[up]), f.GetUpvalue(up))
	}
	return next, nil
}

func setupvalue(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.CheckNArgs(3); err != nil {
		return nil, err
	}
	f, err := c.ClosureArg(0)
	if err != nil {
		return nil, err
	}
	upv, err := c.IntArg(1)
	if err != nil {
		return nil, err
	}
	up := int(upv) - 1
	next := c.Next()
	if up >= 0 && up < int(f.Code.UpvalueCount) {
		t.Push1(next, rt.StringValue(f.Code.UpNames[up]))
		f.SetUpvalue(up, c.Arg(2))
	}
	return next, nil
}

func upvaluejoin(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.CheckNArgs(4); err != nil {
		return nil, err
	}
	f1, err := c.ClosureArg(0)
	if err != nil {
		return nil, err
	}
	upv1, err := c.IntArg(1)
	if err != nil {
		return nil, err
	}
	f2, err := c.ClosureArg(2)
	if err != nil {
		return nil, err
	}
	upv2, err := c.IntArg(3)
	if err != nil {
		return nil, err
	}
	up1 := int(upv1) - 1
	up2 := int(upv2) - 1
	if up1 < 0 || up1 >= int(f1.Code.UpvalueCount) || up2 < 0 || up2 >= int(f2.Code.UpvalueCount) {
		return nil, errors.New("Invalid upvalue index")
	}
	f1.Upvalues[up1] = f2.Upvalues[up2]
	return c.Next(), nil
}

func upvalueid(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.CheckNArgs(2); err != nil {
		return nil, err
	}
	f, err := c.ClosureArg(0)
	if err != nil {
		return nil, err
	}
	upv, err := c.IntArg(1)
	if err != nil {
		return nil, err
	}
	up := int(upv) - 1
	if up < 0 || up >= int(f.Code.UpvalueCount) {
		return c.PushingNext1(t.Runtime, rt.NilValue), nil
	}
	return c.PushingNext1(t.Runtime, rt.LightUserDataValue(rt.LightUserData{Data: f.Upvalues[up]})), nil
}

func setmetatable(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	var err error
	if err = c.CheckNArgs(2); err != nil {
		return nil, err
	}
	v := c.Arg(0)
	var meta *rt.Table
	if !c.Arg(1).IsNil() {
		meta, err = c.TableArg(1)
		if err != nil {
			return nil, err
		}
	}
	t.SetRawMetatable(v, meta)
	return c.PushingNext1(t.Runtime, v), nil
}

func gethook(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	var (
		err    error
		thread = t
	)
	if c.NArgs() > 0 {
		thread, err = c.ThreadArg(0)
		if err != nil {
			return nil, err
		}
	}
	hooks := thread.DebugHooks
	return c.PushingNext(t.Runtime, hooks.Hook, rt.StringValue(getMaskString(hooks.DebugHookFlags)), rt.IntValue(int64(hooks.HookLineCount))), nil
}

func getMaskString(flags rt.DebugHookFlags) string {
	var b strings.Builder
	if flags&rt.HookFlagCall != 0 {
		b.WriteByte('c')
	}
	if flags&rt.HookFlagReturn != 0 {
		b.WriteByte('r')
	}
	if flags&rt.HookFlagLine != 0 {
		b.WriteByte('l')
	}
	return b.String()
}

func sethook(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	var (
		argOffset int
		err       error
		thread    = t
		hook      rt.Value
		mask      string
		count     int64
	)

	// Special case when resetting hook

	if c.NArgs() == 1 {
		thread, err = c.ThreadArg(0)
		if err != nil {
			return nil, err
		}
	}
	if c.NArgs() < 2 {
		thread.SetupHooks(rt.DebugHooks{})
		return c.Next(), nil
	}

	// Get arguments (at least 2)

	thread, err = c.ThreadArg(0)
	if err != nil {
		thread = t
	} else {
		if err = c.CheckNArgs(3); err != nil {
			return nil, err
		}
		argOffset = 1
	}
	hook = c.Arg(argOffset)
	mask, err = c.StringArg(argOffset + 1)
	if err != nil {
		return nil, err
	}
	if c.NArgs() > argOffset+2 {
		count, err = c.IntArg(argOffset + 2)
		if err != nil {
			return nil, err
		}
	}

	var flags rt.DebugHookFlags
	for _, r := range mask {
		switch r {
		case 'c':
			flags |= rt.HookFlagCall
		case 'r':
			flags |= rt.HookFlagReturn
		case 'l':
			flags |= rt.HookFlagLine
		}
	}
	if count < 0 {
		count = 0
	}

	thread.SetupHooks(rt.DebugHooks{
		DebugHookFlags: flags,
		HookLineCount:  int(count),
		Hook:           hook,
	})
	return c.Next(), nil
}

func traceback(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	var (
		cont            = t.CurrentCont()
		msgString       = ""
		nArgs           = c.NArgs()
		level     int64 = 1
	)
	if nArgs > 0 {
		msgIndex := 0
		arg0 := c.Arg(0)
		if arg0.Type() == rt.ThreadType {
			cont = arg0.AsThread().CurrentCont()
			msgIndex = 1
		}
		if nArgs > msgIndex {
			msg := c.Arg(msgIndex)
			if !msg.IsNil() {
				var ok bool
				msgString, ok = msg.TryString()
				if !ok {
					return c.PushingNext1(t.Runtime, msg), nil
				}
			}
		}
		if nArgs > msgIndex+1 {
			var err error
			level, err = c.IntArg(msgIndex + 1)
			if err != nil {
				return nil, err
			}
		}
	}
	for level > 0 && cont != nil {
		cont = cont.Next()
		level--
	}
	tb := rt.StringValue(t.Traceback(msgString, cont))
	return c.PushingNext1(t.Runtime, tb), nil
}

var Traceback = rt.NewGoFunction(traceback, "traceback", 3, false, rt.NoYieldAcross)
