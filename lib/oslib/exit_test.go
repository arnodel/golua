package oslib_test

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"testing"

	"github.com/arnodel/golua/lib"
	rt "github.com/arnodel/golua/runtime"
)

const exitCallVar = "GOLUA_TEST_EXIT_CALL"

// os.exit ends the process, so each call is made in a new process that runs
// this same test, with the Lua code to run in an environment variable.
func TestExit(t *testing.T) {
	if src := os.Getenv(exitCallVar); src != "" {
		r := rt.New(io.Discard)
		lib.LoadAll(r)
		chunk, err := r.CompileAndLoadLuaChunk("exit", []byte(src), rt.TableValue(r.GlobalEnv()))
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
		src  string
		code int
	}{
		{`os.exit()`, 0},
		{`os.exit(nil)`, 0},
		{`os.exit(true)`, 0},
		{`os.exit(false)`, 1},
		{`os.exit(0)`, 0},
		{`os.exit(3)`, 3},
		{`os.exit(4.0)`, 4},
		{`os.exit("5")`, 5},
		{`os.exit(6, true)`, 6},
		// Not an integer: an error, so that the next call runs
		{`if not pcall(os.exit, "x") then os.exit(7) end`, 7},
		{`if not pcall(os.exit, 1.5) then os.exit(8) end`, 8},
	} {
		t.Run(test.src, func(t *testing.T) {
			cmd := exec.Command(exe, "-test.run=^TestExit$")
			cmd.Env = append(os.Environ(), exitCallVar+"="+test.src)
			out, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			if err != nil && !errors.As(err, &exitErr) {
				t.Fatal(err)
			}
			if code := cmd.ProcessState.ExitCode(); code != test.code {
				t.Errorf("exit code %d, want %d; output: %s", code, test.code, out)
			}
		})
	}
}
