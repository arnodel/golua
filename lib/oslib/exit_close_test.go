package oslib_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/arnodel/golua/lib"
	rt "github.com/arnodel/golua/runtime"
)

const exitScriptVar = "GOLUA_TEST_EXIT_SCRIPT"

// What the scripts of TestExitSavesAndCloses start with.  The files they write
// are in the working directory.
const exitScriptPrelude = `
local function closing(name)
    return setmetatable({}, {__close = function(_, err) print("close " .. name, err) end})
end
local function collected(name)
    return setmetatable({}, {__gc = function() print("gc " .. name) end})
end
local function write(name, data)
    local f = assert(io.open(name, "w"))
    f:write(data)
    return f
end
`

// What os.exit does before the process ends: the data written to open files is
// saved, and with a true second argument the runtime is closed.  As in
// TestExit each script runs in a new process.
func TestExitSavesAndCloses(t *testing.T) {
	if src := os.Getenv(exitScriptVar); src != "" {
		r := rt.New(nil)
		lib.LoadAll(r)
		chunk, err := r.CompileAndLoadLuaChunk("exit", []byte(exitScriptPrelude+src), rt.TableValue(r.GlobalEnv()))
		if err == nil {
			_, err = rt.Call1(r.MainThread(), rt.FunctionValue(chunk))
		}
		t.Fatalf("still running, error: %v", err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name string
		src  string
		code int
		out  string // The standard output
		file string // The contents of the file "out", if not empty
	}{
		{
			name: "open file",
			src:  `f = write("out", "data") os.exit()`,
			file: "data",
		},
		{
			name: "open file that nothing refers to",
			src:  `write("out", "data") collectgarbage() os.exit()`,
			file: "data",
		},
		{
			name: "default output",
			src:  `io.output("out") io.write("data") os.exit()`,
			file: "data",
		},
		{
			name: "standard output",
			src:  `print("a") io.write("b") os.exit()`,
			out:  "a\nb",
		},
		{
			name: "standard output with full buffering",
			src:  `io.stdout:setvbuf("full") io.write("buf") os.exit()`,
			out:  "buf",
		},
		{
			name: "standard output that nothing refers to",
			src:  `io.stdout = nil io.output("out") collectgarbage() collectgarbage() print("a") os.exit()`,
			out:  "a\n",
		},
		{
			name: "no metamethod is called",
			src: `
				x = collected("x")
				f = write("out", "data")
				local a <close> = closing("a")
				os.exit(false)`,
			code: 1,
			file: "data",
		},
		{
			name: "in pcall",
			src:  `pcall(function() f = write("out", "data") os.exit(3) end) print("no")`,
			code: 3,
			file: "data",
		},
		{
			name: "in a coroutine",
			src:  `coroutine.wrap(function() f = write("out", "data") os.exit(3) end)() print("no")`,
			code: 3,
			file: "data",
		},
		{
			name: "close",
			src: `
				x, y = collected("x"), collected("y")
				f = write("out", "data")
				local a <close> = closing("a")
				local b <close> = closing("b")
				os.exit(true, true)`,
			out:  "close b\tnil\nclose a\tnil\ngc y\ngc x\n",
			file: "data",
		},
		{
			name: "close in pcall",
			src: `
				local a <close> = closing("a")
				pcall(function()
					local b <close> = closing("b")
					os.exit(3, true)
				end)
				print("no")`,
			code: 3,
			out:  "close b\tnil\nclose a\tnil\n",
		},
		{
			name: "metamethods write to a file when closing",
			src: `
				local f = io.open("out", "w")
				x = setmetatable({}, {__gc = function() f:write("gc") end})
				local a <close> = setmetatable({}, {__close = function() f:write("close ") end})
				os.exit(true, true)`,
			file: "close gc",
		},
		{
			// Only the main thread is closed, as in Lua: the variables
			// of a coroutine stay as they are.
			name: "close in a coroutine",
			src: `
				local a <close> = closing("a")
				coroutine.wrap(function()
					local b <close> = closing("b")
					os.exit(3, true)
				end)()
				print("no")`,
			code: 3,
			out:  "close a\tnil\n",
		},
		{
			// The main thread waits for the coroutine that calls os.exit
			// and for those that its own handler resumes.
			name: "handler that resumes coroutines, in a coroutine",
			src: `
				local function values(x)
					return coroutine.wrap(function()
						local c <close> = closing(x) -- needs a goroutine
						for i = 1, 3 do coroutine.yield(x .. i) end
					end)
				end
				local a <close> = setmetatable({}, {__close = function()
					local f, g = values("f"), values("g")
					print(f(), g(), f(), g(), select(2, coroutine.running()))
				end})
				coroutine.wrap(function()
					local b <close> = closing("b")
					os.exit(3, true)
				end)()`,
			code: 3,
			out:  "f1\tg1\tf2\tg2\ttrue\n",
		},
		{
			name: "error in a handler",
			src: `
				f = write("out", "data")
				local a <close> = closing("a")
				local b <close> = setmetatable({}, {__close = function() error("oops", 0) end})
				os.exit(4, true)`,
			code: 4,
			out:  "close a\toops\n",
			file: "data",
		},
		{
			name: "os.exit in a handler",
			src: `
				x = collected("x")
				local a <close> = closing("a")
				local b <close> = setmetatable({}, {__close = function() os.exit(5, true) end})
				os.exit(4, true)`,
			code: 5,
			out:  "close a\tnil\ngc x\n",
		},
		{
			name: "os.exit in a finalizer",
			src: `
				f = write("out", "data")
				local a <close> = closing("a")
				setmetatable({}, {__gc = function() os.exit(5, true) end})
				for i = 1, 10 do collectgarbage() end`,
			code: 5,
			out:  "close a\tnil\n",
			file: "data",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			cmd := exec.Command(exe, "-test.run=^TestExitSavesAndCloses$")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), exitScriptVar+"="+test.src)
			var stderr strings.Builder
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			if cmd.ProcessState == nil {
				t.Fatal(err)
			}
			if code := cmd.ProcessState.ExitCode(); code != test.code {
				t.Errorf("exit code %d, want %d; stderr: %s", code, test.code, stderr.String())
			}
			if string(out) != test.out {
				t.Errorf("output %q, want %q", out, test.out)
			}
			if test.file != "" {
				data, err := os.ReadFile(filepath.Join(dir, "out"))
				if err != nil || string(data) != test.file {
					t.Errorf("the file has %q, want %q (error: %v)", data, test.file, err)
				}
			}
		})
	}
}

// The data written to a command is sent to it, and a temporary file is
// removed.
func TestExitPopenAndTmpfile(t *testing.T) {
	if os.Getenv(exitScriptVar) != "" {
		t.Skip("in the process of another test")
	}
	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("needs /bin/sh")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range []string{``, `true, true`} {
		dir := t.TempDir()
		cmd := exec.Command(exe, "-test.run=^TestExitSavesAndCloses$")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "TMPDIR="+dir, exitScriptVar+`=
			t = io.tmpfile()
			t:write("data")
			p = io.popen("cat > part && mv part piped", "w")
			p:write("piped")
			os.exit(`+args+`)`)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("os.exit(%s): %v, output: %s", args, err, out)
		}
		// Nothing waits for the command, which can end after the process.
		piped := filepath.Join(dir, "piped")
		data, err := os.ReadFile(piped)
		for i := 0; err != nil && i < 500; i++ {
			time.Sleep(10 * time.Millisecond)
			data, err = os.ReadFile(piped)
		}
		if err != nil || string(data) != "piped" {
			t.Errorf("os.exit(%s): the command got %q, error: %v", args, data, err)
		}
		if files, err := os.ReadDir(dir); err != nil || len(files) != 1 {
			t.Errorf("os.exit(%s): files left: %v, error: %v", args, files, err)
		}
	}
}
