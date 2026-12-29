//go:build !windows
// +build !windows

package main

import (
	"debug/buildinfo"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The golua command, built as "go build" and "go install" build it, must be
// able to import a Go package.  It is built with a profile (default.pgo),
// and a plugin is only accepted by a program built the same way as it was.
// The tests of the packages cannot see that: a test binary is built without
// the profile.  So this one builds the command and has it import a package.
func TestCommandImportsGoPackage(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the golua command and a plugin")
	}
	dir := t.TempDir()
	bin := buildCommand(t, dir)
	if info, err := buildinfo.ReadFile(bin); err == nil {
		for _, s := range info.Settings {
			if s.Key == "-pgo" {
				t.Logf("the command was built with the profile %s", s.Value)
			}
		}
	}
	cmd := exec.Command(bin, "-e", `local go = require("golib"); print(go.import("fmt").Sprintf("%s-%d", "imported", 42))`)
	cmd.Env = append(os.Environ(), "GOLUA_PLUGINS_ROOT="+filepath.Join(dir, "plugins"))
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "imported-42") {
		t.Fatalf("importing fmt: %v\n%s", err, out)
	}
}

// The golua command must save the data of open files when os.exit ends it, and
// close the runtime if asked to.
func TestCommandExit(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the golua command")
	}
	dir := t.TempDir()
	bin := buildCommand(t, dir)
	for _, test := range []struct{ args, out string }{
		{`3`, "buf"},
		{`3, true`, "bufclose gc "},
	} {
		cmd := exec.Command(bin, "-e", `
			x = setmetatable({}, {__gc = function() io.write("gc ") end})
			local y <close> = setmetatable({}, {__close = function() io.write("close ") end})
			f = io.open("out.txt", "w")
			f:write("data")
			io.stdout:setvbuf("full")
			io.write("buf")
			os.exit(`+test.args+`)`)
		cmd.Dir = t.TempDir()
		out, _ := cmd.Output()
		if code := cmd.ProcessState.ExitCode(); code != 3 || string(out) != test.out {
			t.Errorf("os.exit(%s): exit code %d and output %q, want 3 and %q", test.args, code, out, test.out)
		}
		data, err := os.ReadFile(filepath.Join(cmd.Dir, "out.txt"))
		if err != nil || string(data) != "data" {
			t.Errorf("os.exit(%s): the file has %q, error: %v", test.args, data, err)
		}
	}
}

func buildCommand(t *testing.T, dir string) string {
	bin := filepath.Join(dir, "golua")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("building the command: %s\n%s", err, out)
	}
	return bin
}
