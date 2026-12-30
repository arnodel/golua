package runtimelib

import (
	"errors"
	"fmt"
	"strings"

	"github.com/arnodel/golua/lib/packagelib"
	rt "github.com/arnodel/golua/runtime"
	"github.com/arnodel/golua/safeio"
)

var LibLoader = packagelib.Loader{
	Load: load,
	Name: "runtime",
}

func load(r *rt.Runtime) (rt.Value, func()) {
	if !rt.QuotasAvailable {
		return rt.NilValue, nil
	}
	pkg := rt.NewTable()

	rt.SolemnlyDeclareCompliance(
		rt.ComplyCpuSafe|rt.ComplyMemSafe|rt.ComplyTimeSafe|rt.ComplyIoSafe,

		r.SetEnvGoFunc(pkg, "callcontext", callcontext, 2, true),
		r.SetEnvGoFunc(pkg, "context", context, 0, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "killcontext", killnow, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "stopcontext", stopnow, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "contextdue", due, 1, false, rt.NoYieldAcross),
	)

	createContextMetatable(r)

	return rt.TableValue(pkg), nil
}

func context(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	ctx := newContextValue(t.Runtime, t.RuntimeContext())
	return c.PushingNext1(t.Runtime, ctx), nil
}

func callcontext(t *rt.Thread, c *rt.GoCont) (next rt.Cont, retErr error) {
	quotas, err := c.TableArg(0)
	if err != nil {
		return nil, err
	}
	var (
		flagsV      = quotas.Get(rt.StringValue("flags"))
		limitsV     = quotas.Get(rt.StringValue("kill"))
		softLimitsV = quotas.Get(rt.StringValue("stop"))
		fsV         = quotas.Get(rt.StringValue("fs"))
		cwdV        = quotas.Get(rt.StringValue("cwd"))
		workDir     string
		hardLimits  rt.RuntimeResources
		softLimits  rt.RuntimeResources
		f           = c.Arg(1)
		fArgs       = c.Etc()
		flags       rt.ComplianceFlags
	)
	if !limitsV.IsNil() {
		var err error
		hardLimits, err = getResources(t, limitsV)
		if err != nil {
			return nil, err
		}
	}
	if !softLimitsV.IsNil() {
		var err error
		softLimits, err = getResources(t, softLimitsV)
		if err != nil {
			return nil, err
		}
	}
	if !flagsV.IsNil() {
		flagsStr, ok := flagsV.TryString()
		if !ok {
			return nil, errors.New("flags must be a string")
		}
		for _, name := range strings.Fields(flagsStr) {
			flags, ok = flags.AddFlagWithName(name)
			if !ok {
				return nil, fmt.Errorf("unknown flag: %q", name)
			}
		}
	}

	if !cwdV.IsNil() {
		var ok bool
		workDir, ok = cwdV.TryString()
		if !ok || workDir == "" {
			return nil, errors.New("cwd must be a non-empty string")
		}
	}

	var fsAccess *safeio.FSAccess
	if !fsV.IsNil() {
		grants, err := getFSGrants(t, fsV)
		if err != nil {
			return nil, err
		}
		fsAccess, err = t.FSAccess().Restrict(grants)
		if err != nil {
			return nil, err
		}
	}

	next = c.Next()
	res := rt.NewTerminationWith(c, 0, true)

	ctx, err := t.CallContext(rt.RuntimeContextDef{
		HardLimits:    hardLimits,
		SoftLimits:    softLimits,
		RequiredFlags: flags,
		FSAccess:      fsAccess,
		WorkDir:       workDir,
	}, func() error {
		err := rt.Call(t, f, fArgs, res)
		if rt.IsContFunctionCall(err) {
			// Unlike other Go code that waits for Lua code, a context is
			// not left by calling a continuation captured outside it: the
			// code that starts a context gets it back, whatever runs in it.
			return errors.New("attempt to leave a context by calling a continuation")
		}
		return err
	})
	t.Push1(next, newContextValue(t.Runtime, ctx))
	switch ctx.Status() {
	case rt.StatusDone:
		t.Push(next, res.Etc()...)
	case rt.StatusError:
		t.Push1(next, rt.ErrorValue(err))
	}
	return next, nil
}

func getResources(t *rt.Thread, resources rt.Value) (res rt.RuntimeResources, err error) {
	res.Cpu, err = getResVal(t, resources, cpuString)
	if err != nil {
		return
	}
	res.Memory, err = getResVal(t, resources, memoryString)
	if err != nil {
		return
	}
	res.Millis, err = getTimeVal(t, resources)
	if err != nil {
		return
	}
	return
}

func getResVal(t *rt.Thread, resources rt.Value, key rt.Value) (uint64, error) {
	val, err := rt.Index(t, resources, key)
	if err != nil {
		return 0, err
	}
	return validateResVal(key, val)
}

func validateResVal(key rt.Value, val rt.Value) (uint64, error) {
	if val.IsNil() {
		return 0, nil
	}
	n, ok := rt.ToIntNoString(val)
	if !ok {
		name, _ := key.ToString()
		return 0, fmt.Errorf("%s must be an integer", name)
	}
	if n <= 0 {
		name, _ := key.ToString()
		return 0, fmt.Errorf("%s must be a positive integer", name)
	}
	return uint64(n), nil
}

func getTimeVal(t *rt.Thread, resources rt.Value) (uint64, error) {
	val, err := rt.Index(t, resources, secondsString)
	if err != nil {
		return 0, err
	}
	if !val.IsNil() {
		return validateTimeVal(t, val, 1000, secondsName)
	}
	val, err = rt.Index(t, resources, millisString)
	if err != nil {
		return 0, err
	}
	return validateTimeVal(t, val, 1, millisName)
}

func validateTimeVal(t *rt.Thread, val rt.Value, factor float64, name string) (uint64, error) {
	if val.IsNil() {
		return 0, nil
	}
	s, ok := t.ToFloat(val)
	if !ok {
		return 0, fmt.Errorf("%s must be a numeric value", name)
	}
	if s <= 0 {
		return 0, fmt.Errorf("%s must be positive", name)
	}
	return uint64(s * factor), nil
}

// getFSGrants reads a list of grants of the form {dir="path", allowed="rw"}.
func getFSGrants(t *rt.Thread, val rt.Value) ([]safeio.FSGrant, error) {
	sz, err := rt.IntLen(t, val)
	if err != nil {
		return nil, err
	}
	var grants []safeio.FSGrant
	for i := int64(1); i <= sz; i++ {
		grantV, err := rt.Index(t, val, rt.IntValue(i))
		if err != nil {
			return nil, err
		}
		grant, err := getFSGrant(t, grantV)
		if err != nil {
			return nil, fmt.Errorf("fs grant #%d: %w", i, err)
		}
		grants = append(grants, grant)
	}
	return grants, nil
}

func getFSGrant(t *rt.Thread, val rt.Value) (g safeio.FSGrant, err error) {
	dirV, err := rt.Index(t, val, dirString)
	if err != nil {
		return
	}
	dir, ok := dirV.TryString()
	if !ok || dir == "" {
		return g, fmt.Errorf("%s must be a non-empty string", dirName)
	}
	allowedV, err := rt.Index(t, val, allowedString)
	if err != nil {
		return
	}
	allowed, ok := allowedV.TryString()
	if !ok {
		return g, fmt.Errorf("%s must be a string", allowedName)
	}
	actions, err := safeio.ParseFSActions(allowed)
	if err != nil {
		return
	}
	// Like cwd, a relative dir is relative to the current context's working
	// directory.
	return safeio.FSGrant{Dir: safeio.InWorkDir(t.Runtime, dir), Actions: actions}, nil
}

const (
	secondsName = "seconds"
	millisName  = "millis"
	cpuName     = "cpu"
	memoryName  = "memory"
	dirName     = "dir"
	allowedName = "allowed"
)

var (
	secondsString = rt.StringValue(secondsName)
	millisString  = rt.StringValue(millisName)
	cpuString     = rt.StringValue(cpuName)
	memoryString  = rt.StringValue(memoryName)
	dirString     = rt.StringValue(dirName)
	allowedString = rt.StringValue(allowedName)
)
