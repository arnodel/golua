package oslib

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/arnodel/golua/lib/packagelib"
	rt "github.com/arnodel/golua/runtime"
	"github.com/arnodel/golua/safeio"
	"github.com/arnodel/strftime"
)

// LibLoader can load the os lib.
var LibLoader = packagelib.Loader{
	Load: load,
	Name: "os",
}

func load(r *rt.Runtime) (rt.Value, func()) {
	pkg := rt.NewTable()

	rt.SolemnlyDeclareCompliance(
		rt.ComplyCpuSafe|rt.ComplyMemSafe|rt.ComplyTimeSafe|rt.ComplyIoSafe,

		r.SetEnvGoFunc(pkg, "clock", clock, 0, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "date", date, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "difftime", difftime, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "time", timef, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "getenv", getenv, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "tmpname", tmpname, 0, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "remove", remove, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "rename", rename, 2, false, rt.NoYieldAcross),
	)
	// These functions are not safe - I don't know what compliance category to
	// put them in.
	r.SetEnvGoFunc(pkg, "setlocale", setlocale, 2, false, rt.NoYieldAcross)
	r.SetEnvGoFunc(pkg, "exit", exit, 2, false, rt.NoYieldAcross)
	r.SetEnvGoFunc(pkg, "execute", execute, 1, false, rt.NoYieldAcross)
	return rt.TableValue(pkg), nil
}

// dateDirectiveCPU is the CPU that os.date requires for each directive in its
// format, on top of one unit per 4 bytes of the format.  Most directives are
// about as much work as 50 iterations of an empty Lua loop, which require one
// unit each.
const dateDirectiveCPU = 50

func date(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	var (
		err    error
		utc    bool
		now    time.Time
		format string
		date   rt.Value
	)
	if !c.HasNonNilArg(0) {
		format = "%c"
	} else {
		format, err = c.StringArg(0)
		if err != nil {
			return nil, err
		}
	}

	// If format starts with "!" it means UTC
	if len(format) > 0 && format[0] == '!' {
		utc = true
		format = format[1:]
	}

	// Get the time value
	if c.HasNonNilArg(1) {
		var t int64
		t, err = c.IntArg(1)
		if err != nil {
			return nil, err
		}
		now = time.Unix(t, 0)
	} else {
		now = time.Now()
	}
	if utc {
		now = now.UTC()
	}
	switch format {
	case "*t":
		{
			tbl := t.NewTableWithCapacity(0, 9)
			setTableFields(t.Runtime, tbl, now)
			date = rt.TableValue(tbl)
		}
	default:
		{
			t.RequireCPU(uint64(len(format)/4 + dateDirectiveCPU*strings.Count(format, "%")))
			dateStr, fmtErr := strftime.StrictFormat(format, now)
			if fmtErr != nil {
				return nil, fmtErr
			}
			t.RequireBytes(len(dateStr))
			date = rt.StringValue(dateStr)
		}
	}
	return c.PushingNext1(t.Runtime, date), nil
}

func difftime(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.CheckNArgs(2); err != nil {
		return nil, err
	}
	t2, err := c.IntArg(0)
	if err != nil {
		return nil, err
	}
	t1, err := c.IntArg(1)
	if err != nil {
		return nil, err
	}
	return c.PushingNext1(t.Runtime, rt.IntValue(t2-t1)), nil
}

func exit(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	var (
		code  = 0
		close = false
	)
	if c.HasNonNilArg(0) {
		if success, ok := c.Arg(0).TryBool(); !ok {
			n, err := c.IntArg(0)
			if err != nil {
				return nil, err
			}
			code = int(n)
		} else if !success {
			code = 1
		}
	}
	if c.NArgs() > 1 {
		close = rt.Truth(c.Arg(1))
	}
	if close {
		// TODO: "close" the runtime, i.e. cleanup.
		_ = close
	}
	os.Exit(code)
	return nil, nil
}

func execute(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	// No args = check if shell is available
	if !c.HasNonNilArg(0) {
		var shell string
		if runtime.GOOS == "windows" {
			shell = "cmd.exe"
		} else {
			shell = "sh"
		}
		_, err := exec.LookPath(shell)
		return c.PushingNext1(t.Runtime, rt.BoolValue(err == nil)), nil
	}

	cmdStr, err := c.StringArg(0)
	if err != nil {
		return nil, err
	}

	// Build shell command
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd.exe", "/c", cmdStr)
	} else {
		cmd = exec.Command("sh", "-c", cmdStr)
	}
	// Run in the context's working directory (empty means the process's).
	cmd.Dir = t.WorkDir()

	// Pipe stdout to Runtime.Stdout (fall back to os.Stdout if nil)
	// Note: stderr is not redirected, matching C system() behavior
	stdout := t.Runtime.Stdout
	if stdout == nil {
		stdout = os.Stdout
	}
	cmd.Stdout = stdout

	// Run synchronously
	runErr := cmd.Run()

	// Return values per Lua spec
	next := c.Next()
	ps := cmd.ProcessState

	if ps != nil && ps.Success() {
		// Success: true, "exit", 0
		t.Runtime.Push(next, rt.BoolValue(true))
		t.Runtime.Push(next, rt.StringValue("exit"))
		t.Runtime.Push(next, rt.IntValue(0))
	} else if ps != nil {
		// Process ran but failed
		t.Runtime.Push(next, rt.NilValue)

		// Determine exit type and code
		exitType := rt.StringValue("exit")
		exitCode := rt.IntValue(int64(ps.ExitCode()))

		if !ps.Exited() {
			// Terminated by signal
			exitType = rt.StringValue("signal")
			if runtime.GOOS != "windows" {
				ws := ps.Sys().(syscall.WaitStatus)
				exitCode = rt.IntValue(int64(ws.Signal()))
			}
		}

		t.Runtime.Push(next, exitType)
		t.Runtime.Push(next, exitCode)
	} else {
		// Command couldn't be started (ps is nil)
		t.Runtime.Push(next, rt.NilValue)
		t.Runtime.Push(next, rt.StringValue(runErr.Error()))
		t.Runtime.Push(next, rt.IntValue(1))
	}
	return next, nil
}

func timef(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if !c.HasNonNilArg(0) {
		now := time.Now().Unix()
		return c.PushingNext1(t.Runtime, rt.IntValue(now)), nil
	}
	tbl, err := c.TableArg(0)
	if err != nil {
		return nil, err
	}
	var fieldErr error
	var getField = func(dest *int, name string, required bool) bool {
		if fieldErr != nil {
			return false
		}
		var val rt.Value
		val, fieldErr = rt.Index(t, rt.TableValue(tbl), rt.StringValue(name))
		if fieldErr != nil {
			return false
		}
		if val == rt.NilValue {
			if required {
				fieldErr = fmt.Errorf("required field '%s' missing", name)
				return false
			}
			return true
		}
		iVal, ok := val.TryInt()
		if !ok {
			fieldErr = fmt.Errorf("field '%s' is not an integer", name)
			return false
		}
		*dest = int(iVal)
		return true
	}
	var (
		year, month, day int
		hour, min, sec   = 12, 0, 0
	)
	ok := getField(&year, "year", true) &&
		getField(&month, "month", true) &&
		getField(&day, "day", true) &&
		getField(&hour, "hour", false) &&
		getField(&min, "min", false) &&
		getField(&sec, "sec", false)
	if !ok {
		return nil, fieldErr
	}
	// TODO: deal with DST - I have no idea how to do that.

	date := time.Date(year, time.Month(month), day, hour, min, sec, 0, time.Local)
	setTableFields(t.Runtime, tbl, date)
	return c.PushingNext1(t.Runtime, rt.IntValue(date.Unix())), nil
}

func setlocale(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if !c.HasNonNilArg(0) {
		// This asks for the current locale
		return c.PushingNext1(t.Runtime, rt.StringValue("C")), nil
	}
	locale, err := c.StringArg(0)
	if err != nil {
		return nil, err
	}
	// Just pretend we can set the "C" locale and none other
	if locale != "C" {
		return c.PushingNext1(t.Runtime, rt.NilValue), nil
	}
	return c.PushingNext1(t.Runtime, rt.StringValue(locale)), nil
}

func getenv(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	name, err := c.StringArg(0)
	if err != nil {
		return nil, err
	}
	val, ok := os.LookupEnv(name)
	valV := rt.NilValue
	if ok {
		t.RequireBytes(len(val))
		valV = rt.StringValue(val)
	}
	return c.PushingNext1(t.Runtime, valV), nil
}

func tmpname(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	f, ioErr := safeio.TempFile(t.Runtime, "", "")
	if ioErr != nil {
		return t.ProcessIoError(c.Next(), ioErr)
	}
	defer f.Close()
	name := f.Name()
	t.RequireBytes(len(name))
	return c.PushingNext1(t.Runtime, rt.StringValue(name)), nil
}

func remove(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	name, err := c.StringArg(0)
	if err != nil {
		return nil, err
	}
	ioErr := safeio.RemoveFile(t.Runtime, name)
	if ioErr != nil {
		return t.ProcessIoError(c.Next(), ioErr)
	}
	return c.PushingNext1(t.Runtime, rt.BoolValue(true)), nil
}

func rename(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.CheckNArgs(2); err != nil {
		return nil, err
	}
	oldName, err := c.StringArg(0)
	if err != nil {
		return nil, err
	}
	newName, err := c.StringArg(1)
	if err != nil {
		return nil, err
	}
	ioErr := safeio.RenameFile(t.Runtime, oldName, newName)
	if ioErr != nil {
		return t.ProcessIoError(c.Next(), ioErr)
	}
	return c.PushingNext1(t.Runtime, rt.BoolValue(true)), nil
}

//
// Utils
//

func setTableFields(r *rt.Runtime, tbl *rt.Table, now time.Time) {
	r.SetEnv(tbl, "year", rt.IntValue(int64(now.Year())))
	r.SetEnv(tbl, "month", rt.IntValue(int64(now.Month())))
	r.SetEnv(tbl, "day", rt.IntValue(int64(now.Day())))
	r.SetEnv(tbl, "hour", rt.IntValue(int64(now.Hour())))
	r.SetEnv(tbl, "min", rt.IntValue(int64(now.Minute())))
	r.SetEnv(tbl, "sec", rt.IntValue(int64(now.Second())))
	// Weeks start on Sunday according to Lua!
	wday := now.Weekday() + 1
	if wday == 8 {
		wday = 1
	}
	r.SetEnv(tbl, "wday", rt.IntValue(int64(wday)))
	r.SetEnv(tbl, "yday", rt.IntValue(int64(now.YearDay())))
	r.SetEnv(tbl, "isdst", rt.BoolValue(now.IsDST()))

}
