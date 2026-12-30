package iolib

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"syscall"

	"github.com/arnodel/golua/lib/packagelib"
	rt "github.com/arnodel/golua/runtime"
)

// BufferedStdFiles sets wether std files should be buffered
var BufferedStdFiles bool = true

type ioKeyType struct{}

var ioKey = rt.AsValue(ioKeyType{})

// LibLoader can load the io lib.
var LibLoader = packagelib.Loader{
	Load: load,
	Name: "io",
}

func load(r *rt.Runtime) (rt.Value, func()) {
	methods := rt.NewTable()

	meta := rt.NewTable()
	r.SetEnv(meta, "__name", rt.StringValue("file"))
	r.SetEnv(meta, "__index", rt.TableValue(methods))

	rt.SolemnlyDeclareCompliance(
		rt.ComplyCpuSafe|rt.ComplyMemSafe|rt.ComplyIoSafe,

		r.SetEnvGoFunc(methods, "read", fileread, 1, true, rt.NoYieldAcross),
		r.SetEnvGoFunc(methods, "lines", filelines, 1, true, rt.NoYieldAcross),
		r.SetEnvGoFunc(methods, "close", fileclose, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(methods, "flush", fileflush, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(methods, "seek", fileseek, 3, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(methods, "setvbuf", filesetvbuf, 3, false, rt.NoYieldAcross),
		// TODO: setvbuf,
		r.SetEnvGoFunc(methods, "write", filewrite, 1, true, rt.NoYieldAcross),

		r.SetEnvGoFunc(meta, "__close", file__close, 1, false, rt.NoYieldAcross),
		// r.SetEnvGoFunc(meta, "__gc", file__close, 1, false, rt.NoYieldAcross),
	)

	rt.SolemnlyDeclareCompliance(
		rt.ComplyCpuSafe|rt.ComplyMemSafe|rt.ComplyTimeSafe|rt.ComplyTimeSafe|rt.ComplyIoSafe,

		r.SetEnvGoFunc(meta, "__tostring", tostring, 1, false, rt.NoYieldAcross),
	)

	var (
		stdoutOpts = statusNotClosable
		stderrOpts = statusNotClosable
		stdinOpts  = statusNotClosable
	)
	if BufferedStdFiles {
		stdoutOpts |= bufferedWrite
		stdinOpts |= bufferedRead
	}

	stdinFile := NewFile(os.Stdin, stdinOpts)
	stdoutFile := NewFile(os.Stdout, stdoutOpts)
	stderrFile := NewFile(os.Stderr, stderrOpts)
	// This is not a good pattern - it has to do for now.
	if r.Stdout == nil {
		r.Stdout = stdoutWriter{stdoutFile}
	}
	stdin := r.NewUserDataValue(stdinFile, meta)
	stdout := r.NewUserDataValue(stdoutFile, meta)
	stderr := r.NewUserDataValue(stderrFile, meta) // I''m guessing, don't buffer stderr?

	r.SetRegistry(ioKey, rt.AsValue(&ioData{
		defaultOutput: stdout.AsUserData(),
		defaultInput:  stdin.AsUserData(),
		metatable:     meta,
		stdFiles:      [...]*rt.UserData{stdin.AsUserData(), stdout.AsUserData(), stderr.AsUserData()},
	}))
	pkg := rt.NewTable()
	r.SetEnv(pkg, "stdin", stdin)
	r.SetEnv(pkg, "stdout", stdout)
	r.SetEnv(pkg, "stderr", stderr)

	rt.SolemnlyDeclareCompliance(
		rt.ComplyCpuSafe|rt.ComplyMemSafe|rt.ComplyIoSafe,

		r.SetEnvGoFunc(pkg, "close", ioclose, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "flush", ioflush, 0, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "input", input, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "lines", iolines, 1, true, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "open", open, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "output", output, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "read", ioread, 0, true, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "tmpfile", tmpfile, 0, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "write", iowrite, 0, true, rt.NoYieldAcross),
	)

	rt.SolemnlyDeclareCompliance(
		rt.ComplyCpuSafe|rt.ComplyMemSafe|rt.ComplyTimeSafe|rt.ComplyIoSafe,

		r.SetEnvGoFunc(pkg, "type", typef, 1, false, rt.NoYieldAcross),
	)

	// popen executes a system command, so it is not safe in any restricted context.
	r.SetEnvGoFunc(pkg, "popen", popen, 2, false, rt.NoYieldAcross)

	// This function should make sure known buffers are flushed before quitting
	var cleanup = func() {
		getIoData(r).defaultOutputFile().Flush()
		stdoutFile.Flush()
		stderrFile.Flush()
	}

	return rt.TableValue(pkg), cleanup
}

// stdoutWriter writes to the current buffer of the standard output, which
// setvbuf replaces.
type stdoutWriter struct{ f *File }

func (w stdoutWriter) Write(b []byte) (int, error) { return w.f.writer.Write(b) }
func (w stdoutWriter) Flush() error                { return w.f.writer.Flush() }

type ioData struct {
	defaultOutput *rt.UserData
	defaultInput  *rt.UserData
	metatable     *rt.Table

	// The standard files are kept for as long as the runtime, whatever Lua
	// code does with io.stdout: print writes to it too, and what it writes is
	// saved when the file is released (see rt.Thread.Exit).
	stdFiles [3]*rt.UserData
}

func getIoData(r *rt.Runtime) *ioData {
	return r.Registry(ioKey).Interface().(*ioData)
}

func (d *ioData) defaultOutputFile() *File {
	return d.defaultOutput.Value().(*File)
}

func (d *ioData) defaultInputFile() *File {
	return d.defaultInput.Value().(*File)
}

func pushingNextIoResult(r *rt.Runtime, c *rt.GoCont, ioErr error) (rt.Cont, error) {
	next := c.Next()
	if ioErr != nil {
		return r.ProcessIoError(next, ioErr)
	}
	r.Push1(next, rt.BoolValue(true))
	return next, nil
}

func ioclose(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	var f *File
	if c.NArgs() == 0 {
		f = getIoData(t.Runtime).defaultOutputFile()
	} else {
		var err error
		f, err = FileArg(c, 0)
		if err != nil {
			return nil, err
		}
	}

	var cont rt.Cont
	var err error
	if f.file == nil {
		cont, err = f.close(t, c)
	} else {
		cont, err = pushingNextIoResult(t.Runtime, c, f.Close())
	}

	return cont, err
}

func fileclose(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	return ioclose(t, c)
}

func file__close(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	f, err := FileArg(c, 0)
	if err != nil {
		return nil, err
	}
	f.cleanup()
	return c.Next(), nil
}

func ioflush(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	var f *File
	if c.NArgs() == 0 {
		f = getIoData(t.Runtime).defaultOutputFile()
	} else {
		var err error
		f, err = FileArg(c, 0)
		if err != nil {
			return nil, err
		}
	}
	return pushingNextIoResult(t.Runtime, c, f.Flush())
}

func fileflush(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	return ioflush(t, c)
}

func errFileOrFilename() error {
	return errors.New("#1 must be a file or a filename")
}

func input(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	ioData := getIoData(t.Runtime)
	if !c.HasNonNilArg(0) {
		return c.PushingNext1(t.Runtime, rt.UserDataValue(ioData.defaultInput)), nil
	}
	var (
		fv  rt.Value
		arg = c.Arg(0)
	)
	switch arg.Type() {
	case rt.StringType:
		f, ioErr := OpenFile(t.Runtime, arg.AsString(), "r")
		if ioErr != nil {
			return nil, ioErr
		}
		fv = t.NewUserDataValue(f, ioData.metatable)
	case rt.UserDataType:
		_, err := FileArg(c, 0)
		if err != nil {
			return nil, errFileOrFilename()
		}
		fv = arg
	default:
		return nil, errFileOrFilename()
	}
	ioData.defaultInput = fv.AsUserData()
	return c.PushingNext1(t.Runtime, fv), nil
}

func output(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	ioData := getIoData(t.Runtime)
	if !c.HasNonNilArg(0) {
		return c.PushingNext1(t.Runtime, rt.UserDataValue(ioData.defaultOutput)), nil
	}
	var (
		fv  rt.Value
		arg = c.Arg(0)
	)
	switch arg.Type() {
	case rt.StringType:
		f, ioErr := OpenFile(t.Runtime, arg.AsString(), "w")
		if ioErr != nil {
			return nil, ioErr
		}
		fv = t.NewUserDataValue(f, ioData.metatable)
	case rt.UserDataType:
		_, err := FileArg(c, 0)
		if err != nil {
			return nil, errFileOrFilename()
		}
		fv = arg
	default:
		return nil, errFileOrFilename()
	}
	// Make sure the current output is flushed
	ioData.defaultOutput.Value().(*File).Flush()
	ioData.defaultOutput = fv.AsUserData()
	return c.PushingNext1(t.Runtime, fv), nil
}

func iolines(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	var (
		ioData    = getIoData(t.Runtime)
		file      *rt.UserData
		eofAction = closeAtEOF
	)
	if !c.HasNonNilArg(0) {
		file = ioData.defaultInput
		eofAction = doNotCloseAtEOF
	} else {
		fname, err := c.StringArg(0)
		if err != nil {
			return nil, err
		}
		f, ioErr := OpenFile(t.Runtime, string(fname), "r")
		if ioErr != nil {
			return nil, ioErr
		}
		file = t.NewUserDataValue(f, ioData.metatable).AsUserData()
	}
	readers, fmtErr := getFormatReaders(t.Runtime, c.Etc())
	if fmtErr != nil {
		return nil, fmtErr
	}
	return c.PushingNext(t.Runtime, rt.FunctionValue(lines(t.Runtime, file, readers, eofAction))), nil
}

func filelines(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	if _, err := FileArg(c, 0); err != nil {
		return nil, err
	}
	readers, fmtErr := getFormatReaders(t.Runtime, c.Etc())
	if fmtErr != nil {
		return nil, fmtErr
	}

	return c.PushingNext(t.Runtime, rt.FunctionValue(lines(t.Runtime, c.Arg(0).AsUserData(), readers, doNotCloseAtEOF))), nil
}

const (
	closeAtEOF      = 1
	doNotCloseAtEOF = 0
)

// lines returns an iterator over what readers read from file.
//
// The iterator holds the Lua value of the file, not just the *File in it.  A
// file is closed when its Lua value is collected, and the iterator can be all
// that refers to it, as in
//
//	for line in io.open(name):lines() do ... end
func lines(r *rt.Runtime, file *rt.UserData, readers []formatReader, flags int) *rt.GoFunction {
	if len(readers) == 0 {
		readers = []formatReader{lineReader(false)}
	}
	iterator := func(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
		next := c.Next()
		f := file.Value().(*File)
		// if f.closed {
		// 	return next, nil
		// }
		err := read(r, f, readers, next)
		if err != nil {
			if err == io.EOF {
				if flags&closeAtEOF != 0 {
					if err := f.Close(); err != nil {
						return t.ProcessIoError(next, err)
					}
				}
				t.Push1(next, rt.NilValue)
				return next, nil
			}
			return nil, err
		}
		return next, nil
	}
	iterGof := r.NewGoFunction(iterator, "linesiterator", 0, false, rt.NoYieldAcross)
	iterGof.SolemnlyDeclareCompliance(rt.ComplyCpuSafe | rt.ComplyMemSafe | rt.ComplyIoSafe)
	return iterGof

}

func open(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	fname, err := c.StringArg(0)
	if err != nil {
		return nil, err
	}
	mode := "r"
	if c.HasNonNilArg(1) {
		mode, err = c.StringArg(1)
		if err != nil {
			return nil, err
		}
	}
	f, ioErr := OpenFile(t.Runtime, fname, mode)
	if ioErr != nil {
		return pushingNextIoResult(t.Runtime, c, ioErr)
	}

	fv := t.NewUserDataValue(f, getIoData(t.Runtime).metatable)
	return c.PushingNext(t.Runtime, fv), nil
}

func popen(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	cmdStr, err := c.StringArg(0)
	if err != nil {
		return nil, err
	}

	mode := "r"
	if c.HasNonNilArg(1) {
		mode, err = c.StringArg(1)
		if err != nil {
			return nil, err
		}
	}

	var cmdArgs []string
	if runtime.GOOS == "windows" {
		cmdArgs = []string{"C:\\Windows\\system32\\cmd.exe", "/c", cmdStr}
	} else {
		cmdArgs = []string{"/bin/sh", "-c", cmdStr}
	}

	cmd := exec.Cmd{
		Path: cmdArgs[0],
		Args: cmdArgs,
		Dir:  t.WorkDir(), // the context's working directory (empty means the process's)
	}

	outDummy, inDummy, err := os.Pipe()
	if err != nil {
		return nil, err
	}

	f := &File{
		writer: &nobufWriter{inDummy},
		reader: &nobufReader{outDummy},
		name: cmdStr,
	}

	var stdout io.ReadCloser
	var stdin io.WriteCloser
	switch mode {
		case "r":
			stdout, err = cmd.StdoutPipe()
			f.reader = bufio.NewReader(stdout)
		case "w":
			stdin, err = cmd.StdinPipe()
			f.writer = bufio.NewWriterSize(stdin, 65536)
		default:
			err = errors.New("invalid mode")
	}
	// called *only* from io.close
	f.close = func(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
		err := f.Close()
		if err != nil {
			return pushingNextIoResult(t.Runtime, c, err)
		}
	
		if stdout != nil {
			err := stdout.Close()
			if err != nil {
				return pushingNextIoResult(t.Runtime, c, err)
			}
		}
		if stdin != nil {
			err := stdin.Close()
			if err != nil {
				return pushingNextIoResult(t.Runtime, c, err)
			}
		}

		cont := c.Next()

		cmd.Wait()
		ps := cmd.ProcessState
		if ps.Success() {
			t.Runtime.Push(cont, rt.BoolValue(true))
		} else {
			t.Runtime.Push(cont, rt.NilValue)
		}

		exit := rt.StringValue("exit")
		code := rt.IntValue(int64(ps.ExitCode()))
		if !ps.Exited() {
			// received signal instead of normal exit
			exit = rt.StringValue("signal")
			if runtime.GOOS != "windows" {
				// i can't find out what Sys() is on windows ...
				ws := ps.Sys().(syscall.WaitStatus)
				sig := ws.Signal()
				code = rt.IntValue(int64(sig)) // syscall.Signal
			}
		}

		t.Runtime.Push(cont, exit, code)

		return c.Next(), nil
	}

	if err != nil {
		return pushingNextIoResult(t.Runtime, c, err)
	}

	err = cmd.Start()
	if err != nil {
		return nil, err
	}

	fv := t.NewUserDataValue(f, getIoData(t.Runtime).metatable)
	return c.PushingNext(t.Runtime, fv), nil
}

func typef(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	f, err := FileArg(c, 0)
	var val rt.Value
	if err != nil {
		val = rt.NilValue
	} else if f.IsClosed() {
		val = rt.StringValue("closed file")
	} else {
		val = rt.StringValue("file")
	}
	return c.PushingNext(t.Runtime, val), nil
}

func iowrite(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	return write(t.Runtime, rt.UserDataValue(getIoData(t.Runtime).defaultOutput), c)
}

func filewrite(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	return write(t.Runtime, c.Arg(0), c)
}

func write(r *rt.Runtime, vf rt.Value, c *rt.GoCont) (rt.Cont, error) {
	f, ok := ValueToFile(vf)
	if !ok {
		return nil, errors.New("#1 must be a file")
	}
	if f.IsClosed() {
		return nil, errFileAlreadyClosed
	}
	var err error
	for _, val := range c.Etc() {
		switch val.Type() {
		case rt.StringType:
		case rt.IntType:
		case rt.FloatType:
		default:
			return nil, errors.New("argument must be a string or a number")
		}
		s, _ := val.ToString()
		if err = f.WriteString(s); err != nil {
			break
		}
	}
	next := c.Next()
	if err != nil {
		return r.ProcessIoError(next, err)
	} else {
		r.Push(next, vf)
	}
	return next, nil
}

func fileseek(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	f, err := FileArg(c, 0)
	if err != nil {
		return nil, err
	}
	whence := io.SeekCurrent
	offset := int64(0)
	if c.HasNonNilArg(1) {
		whenceName, err := c.StringArg(1)
		if err != nil {
			return nil, err
		}
		switch whenceName {
		case "cur":
			whence = io.SeekCurrent
		case "set":
			whence = io.SeekStart
		case "end":
			whence = io.SeekEnd
		default:
			return nil, errors.New(`#1 must be "cur", "set" or "end"`)
		}
	}
	if c.HasNonNilArg(2) {
		offsetI, err := c.IntArg(2)
		if err != nil {
			return nil, err
		}
		offset = int64(offsetI)
	}
	pos, ioErr := f.Seek(offset, whence)
	next := c.Next()
	if ioErr != nil {
		t.Push1(next, rt.NilValue)
		t.Push1(next, rt.StringValue(ioErr.Error()))
	} else {
		t.Push1(next, rt.IntValue(pos))
	}
	return next, nil
}

func filesetvbuf(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.CheckNArgs(2); err != nil {
		return nil, err
	}
	f, err := FileArg(c, 0)
	if err != nil {
		return nil, err
	}
	mode, err := c.StringArg(1)
	if err != nil {
		return nil, err
	}
	var size int64
	if c.HasNonNilArg(2) {
		size, err = c.IntArg(2)
		if err != nil {
			return nil, err
		}
	}
	bufErr := f.SetWriteBuffer(mode, int(size))
	if bufErr != nil {
		return nil, bufErr
	}
	return c.PushingNext1(t.Runtime, rt.BoolValue(true)), nil
}

func tmpfile(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	f, err := TempFile(t.Runtime)
	if err != nil {
		return nil, err
	}
	fv := t.NewUserDataValue(f, getIoData(t.Runtime).metatable)
	return c.PushingNext(t.Runtime, fv), nil
}

func tostring(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	f, err := FileArg(c, 0)
	if err != nil {
		return nil, err
	}
	var s string
	if f.IsClosed() {
		s = "file (closed)"
	} else {
		s = fmt.Sprintf("file (%q)", f.Name())
	}
	t.RequireBytes(len(s))
	return c.PushingNext(t.Runtime, rt.StringValue(s)), nil
}
