package iolib_test

import (
	"bytes"
	"os"
	"os/exec"
	"testing"

	"github.com/arnodel/golua/lib"
	rt "github.com/arnodel/golua/runtime"
)

const stdoutScriptVar = "GOLUA_TEST_STDOUT_SCRIPT"

func runScript(r *rt.Runtime, src string) error {
	defer lib.LoadAll(r)()
	defer r.Close(nil)
	chunk, err := r.CompileAndLoadLuaChunk("stdout", []byte(src), rt.TableValue(r.GlobalEnv()))
	if err == nil {
		_, err = rt.Call1(r.MainThread(), rt.FunctionValue(chunk))
	}
	return err
}

// print writes to the standard output, as io.stdout does, so what both write
// is in order whatever the buffer mode is and whenever it changes.  Each
// script runs in a new process, to have a standard output of its own.
func TestPrintAndStdout(t *testing.T) {
	if src := os.Getenv(stdoutScriptVar); src != "" {
		if err := runScript(rt.New(nil), src); err != nil {
			t.Fatal(err)
		}
		os.Exit(0) // Before the test prints its result
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const write = ` print("1") io.write("2") print("3") io.stdout:write("4") print("5") `
	const written = "1\n23\n45\n"
	for _, test := range []struct{ name, src, out string }{
		{"no setvbuf", write, written},
		{"no buffering", `io.stdout:setvbuf("no")` + write, written},
		{"line buffering", `io.stdout:setvbuf("line")` + write, written},
		{"full buffering", `io.stdout:setvbuf("full")` + write, written},
		{"small buffer", `io.stdout:setvbuf("full", 2)` + write, written},
		{
			"changes of mode",
			write + `for _, mode in ipairs{"full", "no", "line", "full"} do io.stdout:setvbuf(mode)` + write + `end`,
			written + written + written + written + written,
		},
		{
			"another default output",
			`io.output(io.tmpfile()) io.stdout:setvbuf("no") print("a") io.write("b") print("c")`,
			"a\nc\n",
		},
		{
			"closing the standard output",
			`io.stdout:setvbuf("full") io.stdout:close() print("a") io.write("b")`,
			"a\nb",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			cmd := exec.Command(exe, "-test.run=^TestPrintAndStdout$")
			cmd.Env = append(os.Environ(), stdoutScriptVar+"="+test.src)
			out, err := cmd.Output()
			if err != nil || string(out) != test.out {
				t.Errorf("output %q, want %q (error: %v)", out, test.out, err)
			}
		})
	}
}

// If the program that embeds golua gives the runtime an output, print writes
// there whatever happens to io.stdout.
func TestPrintToGivenOutput(t *testing.T) {
	var out bytes.Buffer
	if err := runScript(rt.New(&out), `print("a") io.stdout:setvbuf("no") print("b")`); err != nil {
		t.Fatal(err)
	}
	if out.String() != "a\nb\n" {
		t.Errorf("output %q", out.String())
	}
}
