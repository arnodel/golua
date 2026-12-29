package stringlib_test

import (
	"testing"
	"time"

	"github.com/arnodel/golua/lib"
	rt "github.com/arnodel/golua/runtime"
)

// The targets below call string functions with any arguments.  The functions
// may return an error, but they must not panic, and the limits on CPU and
// memory must stop them in good time.  To fuzz, for instance:
//
//	go test -run '^$' -fuzz FuzzMatch ./lib/stringlib

func FuzzMatch(f *testing.F) {
	for _, ptn := range []string{
		"l+", "(h)(.-)o", "^%s*(.-)%s*$", "%f[%w]%w+", "%b()", "()a()", "[^%a%d_]-", "[a-z]*%1", "(a*(.)%w(%s*))",
		"[]]", "[%]x-]", "%x%p%c%g%u%l", ".-", "%", "[a", "(", "%f", "%b", "^", "$", "a$b", "[^", "%z", "\x00[\x00-\xff]",
	} {
		f.Add("hello (world) aa\x00b_1", ptn, int64(1), 1.5)
		f.Add("", ptn, int64(-3), 0.0)
	}
	fuzzCalls(f, `
		local s, ptn, init = ...
		pcall(string.find, s, ptn, init)
		pcall(string.match, s, ptn, init)
		pcall(string.gsub, s, ptn, "<%0>")
		pcall(string.gsub, s, ptn, "%1", 3)
		pcall(string.gsub, s, "%w", ptn) -- as a replacement
		pcall(function()
			for x, y in string.gmatch(s, ptn, init) do end
		end)
	`)
}

func FuzzFormat(f *testing.F) {
	for _, format := range []string{
		"%d", "%5.2s|%-10q", "%q", "%x%X%#x%o", "%e%E%g%G%f%a%A", "%+.3d% d%05d", "%c%i%u", "%%", "%s %s",
		"%.20s", "%99.99f", "%-+ #0d", "%.3q", "%5c", "%.0f", "%#o", "%#.3g", "%",
	} {
		f.Add(format, "a\nb\x00c", int64(42), 1.5)
		f.Add(format, "", int64(-1<<63), -1e300)
	}
	fuzzCalls(f, `
		local format, s, n, x = ...
		pcall(string.format, format)
		pcall(string.format, format, n)
		pcall(string.format, format, x)
		pcall(string.format, format, s)
		pcall(string.format, format, n, x, s)
		pcall(string.format, format, s, x, n)
		pcall(string.format, format, nil, true)
	`)
}

func FuzzPack(f *testing.F) {
	for _, format := range []string{
		"i4", "<i8>I2", "s1z", "!8 bXi8", "fdnjJT", "c5x", "=lLhHB", "s8", "i16", "!16 i3 Xd", "I17", "c0", "zz", "s",
		"!3i4", "<!4 b i4 z x",
	} {
		f.Add(format, "\x05\x00\x00\x00\x00\x00\x00\x00hello\x00\xff\xff", int64(2), 2.5)
		f.Add(format, "\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff", int64(-1), 1e10)
	}
	fuzzCalls(f, `
		local format, s, n, x = ...
		pcall(string.packsize, format)
		pcall(string.unpack, format, s)
		pcall(string.unpack, format, s, n)
		pcall(string.pack, format, n, n, n)
		pcall(string.pack, format, x, x, x)
		pcall(string.pack, format, s, s, s)
		pcall(string.pack, format, n, x, s)
		pcall(string.pack, format, s, n, x)
	`)
}

// fuzzCalls runs the Lua code src on each input, under limits.
func fuzzCalls(f *testing.F, src string) {
	r := rt.New(nil)
	f.Cleanup(func() { r.Close(nil) })
	lib.LoadAll(r)
	calls, err := r.CompileAndLoadLuaChunk("calls", []byte(src), rt.TableValue(r.GlobalEnv()))
	if err != nil {
		f.Fatal(err)
	}
	limits := rt.RuntimeContextDef{HardLimits: rt.RuntimeResources{Cpu: 5_000_000, Memory: 32_000_000}}
	f.Fuzz(func(t *testing.T, s1, s2 string, n int64, x float64) {
		if len(s1) > 100 || len(s2) > 100 {
			return
		}
		// The fuzzer has no time limit for one input, but it does report the
		// input that made the process crash.
		timer := time.AfterFunc(10*time.Second, func() { panic("the limits didn't stop this input") })
		defer timer.Stop()
		ctx, err := r.MainThread().CallContext(limits, func() error {
			_, err := rt.Call1(r.MainThread(), rt.FunctionValue(calls),
				rt.StringValue(s1), rt.StringValue(s2), rt.IntValue(n), rt.FloatValue(x))
			return err
		})
		// Reaching a limit is fine
		if err != nil && ctx.Status() != rt.StatusKilled {
			t.Fatal(err)
		}
	})
}
