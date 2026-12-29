package stringlib

import (
	"errors"
	"fmt"
	"strings"

	"github.com/arnodel/golua/lib/packagelib"
	"github.com/arnodel/golua/luastrings"
	rt "github.com/arnodel/golua/runtime"
)

// LibLoader specifies how to load the string lib
var LibLoader = packagelib.Loader{
	Load: load,
	Name: "string",
}

func load(r *rt.Runtime) (rt.Value, func()) {
	pkg := rt.NewTable()
	pkgVal := rt.TableValue(pkg)

	rt.SolemnlyDeclareCompliance(
		rt.ComplyCpuSafe|rt.ComplyMemSafe|rt.ComplyTimeSafe|rt.ComplyIoSafe,

		r.SetEnvGoFunc(pkg, "byte", bytef, 3, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "char", char, 0, true, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "dump", dump, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "find", find, 4, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "gmatch", gmatch, 3, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "gsub", gsub, 4, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "len", lenf, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "lower", lower, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "match", match, 3, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "upper", upper, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "rep", rep, 3, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "reverse", reverse, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "sub", sub, 3, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "format", format, 1, true, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "pack", pack, 1, true, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "packsize", packsize, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "unpack", unpack, 3, false, rt.NoYieldAcross),
	)

	stringMeta := rt.NewTable()
	r.SetEnv(stringMeta, "__index", pkgVal)

	rt.SolemnlyDeclareCompliance(
		rt.ComplyCpuSafe|rt.ComplyMemSafe|rt.ComplyTimeSafe|rt.ComplyIoSafe,

		r.SetEnvGoFunc(stringMeta, "__add", string__add, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(stringMeta, "__sub", string__sub, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(stringMeta, "__mul", string__mul, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(stringMeta, "__div", string__div, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(stringMeta, "__idiv", string__idiv, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(stringMeta, "__mod", string__mod, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(stringMeta, "__pow", string__pow, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(stringMeta, "__unm", string__unm, 1, false, rt.NoYieldAcross),
	)
	r.SetStringMeta(stringMeta)

	return pkgVal, nil
}

func maxpos(i, j int) int {
	if i > j {
		return i
	}
	return j
}

func minpos(i, j int) int {
	if i < j {
		return i
	}
	return j
}

func bytef(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	s, err := c.StringArg(0)
	if err != nil {
		return nil, err
	}
	i, j := 1, 1
	if c.HasNonNilArg(1) {
		ii, err := c.IntArg(1)
		if err != nil {
			return nil, err
		}
		i = luastrings.StringNormPos(s, rt.ClampToInt(ii))
		j = i
	}
	if c.HasNonNilArg(2) {
		jj, err := c.IntArg(2)
		if err != nil {
			return nil, err
		}
		j = luastrings.StringNormPos(s, rt.ClampToInt(jj))
	}
	next := c.Next()
	i = maxpos(1, i)
	j = minpos(len(s), j)
	for i <= j {
		t.Push1(next, rt.IntValue(int64(s[i-1])))
		i++
	}
	return next, nil
}

func char(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	vals := c.Etc()
	buf := make([]byte, len(vals))
	for i, v := range vals {
		x, ok := t.ToInt(v)
		if !ok {
			return nil, errors.New("arguments must be integers")
		}
		if x < 0 || x > 255 {
			return nil, fmt.Errorf("#%d out of range", i+1)
		}
		buf[i] = byte(x)
	}
	t.RequireBytes(len(buf))
	return c.PushingNext1(t.Runtime, rt.StringValue(string(buf))), nil
}

func lenf(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	s, err := c.StringArg(0)
	if err != nil {
		return nil, err
	}
	return c.PushingNext1(t.Runtime, rt.IntValue(int64(len(s)))), nil
}

func lower(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	s, err := c.StringArg(0)
	if err != nil {
		return nil, err
	}
	t.RequireBytes(len(s))
	s = strings.ToLower(string(s))
	return c.PushingNext1(t.Runtime, rt.StringValue(s)), nil
}

func upper(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	s, err := c.StringArg(0)
	if err != nil {
		return nil, err
	}
	t.RequireBytes(len(s))
	s = strings.ToUpper(string(s))
	return c.PushingNext1(t.Runtime, rt.StringValue(s)), nil
}

func rep(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.CheckNArgs(2); err != nil {
		return nil, err
	}
	ls, err := c.StringArg(0)
	if err != nil {
		return nil, err
	}
	ln, err := c.IntArg(1)
	if err != nil {
		return nil, err
	}
	n := rt.ClampToInt(ln)
	if n < 0 {
		return nil, errors.New("#2 out of range")
	}
	var sep string
	if c.HasNonNilArg(2) {
		sep, err = c.StringArg(2)
		if err != nil {
			return nil, err
		}
	}
	if n == 0 {
		return c.PushingNext1(t.Runtime, rt.StringValue("")), nil
	}
	if n == 1 {
		return c.PushingNext1(t.Runtime, rt.StringValue(ls)), nil
	}
	sz1 := n * len(ls)
	sz2 := (n - 1) * len(sep)
	sz := sz1 + sz2
	if sz1/n != len(ls) || sz2/(n-1) != len(sep) || sz < 0 {
		return nil, errors.New("rep causes overflow")
	}
	if sz == 0 {
		return c.PushingNext1(t.Runtime, rt.StringValue("")), nil
	}
	t.RequireBytes(sz)
	var builder strings.Builder
	if err := tryGrow(&builder, sz); err != nil {
		return nil, err
	}
	// Write the string and its separator once, then copy what is already
	// written to the end of itself until the result is complete.  The last copy
	// is cut short, which leaves out the final separator.
	builder.WriteString(ls)
	builder.WriteString(sep)
	unit := builder.Len()
	maxChunk := max(unit, repChunkSize/unit*unit)
	for builder.Len() < sz {
		chunk := min(sz-builder.Len(), builder.Len(), maxChunk)
		builder.WriteString(builder.String()[:chunk])
	}
	return c.PushingNext1(t.Runtime, rt.StringValue(builder.String())), nil
}

// repChunkSize is the most that rep copies at a time (unless the repeated
// string is itself longer).  Copying from a larger chunk is slower, as it
// doesn't stay in the CPU's fastest cache.
const repChunkSize = 8 * 1024

// tryGrow makes room for n more bytes in b, and returns an error if Go panics
// because that is larger than any allocation can be. Running out of memory
// isn't a panic, so a smaller size can still end the program.
func tryGrow(b *strings.Builder, n int) (err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("resulting string too large")
		}
	}()
	b.Grow(n)
	return nil
}

func reverse(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	s, err := c.StringArg(0)
	if err != nil {
		return nil, err
	}
	t.RequireBytes(len(s))
	sb := []byte(s)
	l := len(s) - 1
	for i := 0; 2*i <= l; i++ {
		sb[i], sb[l-i] = sb[l-i], sb[i]
	}
	return c.PushingNext1(t.Runtime, rt.StringValue(string(sb))), nil
}

func sub(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.CheckNArgs(2); err != nil {
		return nil, err
	}
	s, err := c.StringArg(0)
	if err != nil {
		return nil, err
	}
	ii, err := c.IntArg(1)
	if err != nil {
		return nil, err
	}
	i := luastrings.StringNormPos(s, rt.ClampToInt(ii))
	j := len(s)
	if c.HasNonNilArg(2) {
		jj, err := c.IntArg(2)
		if err != nil {
			return nil, err
		}
		j = luastrings.StringNormPos(s, rt.ClampToInt(jj))
	}
	var slice string
	i = maxpos(1, i)
	j = minpos(len(s), j)
	if i <= len(s) && i <= j {
		t.RequireBytes(j - i + 1)
		slice = s[i-1 : j]
	}
	return c.PushingNext1(t.Runtime, rt.StringValue(slice)), nil
}
