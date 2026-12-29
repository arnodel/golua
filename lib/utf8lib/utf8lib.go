package utf8lib

import (
	"errors"
	"fmt"
	"math"
	"unicode/utf8"

	"github.com/arnodel/golua/lib/packagelib"
	"github.com/arnodel/golua/luastrings"
	rt "github.com/arnodel/golua/runtime"
)

// LibLoader can load the utf8 lib.
var LibLoader = packagelib.Loader{
	Load: load,
	Name: "utf8",
}

func load(r *rt.Runtime) (rt.Value, func()) {
	pkg := rt.NewTable()
	r.SetEnv(pkg, "charpattern", rt.StringValue("[\x00-\x7F\xC2-\xFD][\x80-\xBF]*"))

	rt.SolemnlyDeclareCompliance(
		rt.ComplyCpuSafe|rt.ComplyMemSafe|rt.ComplyTimeSafe|rt.ComplyIoSafe,

		r.SetEnvGoFunc(pkg, "char", char, 0, true, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "codes", codes, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "codepoint", codepoint, 4, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "len", lenf, 4, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "offset", offset, 3, false, rt.NoYieldAcross),
	)

	return rt.TableValue(pkg), nil
}

func char(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	runes := c.Etc()
	maxLen := len(runes) * luastrings.UTFMax
	t.RequireBytes(maxLen)
	buf := make([]byte, maxLen)
	cur := buf
	bufLen := 0
	t.RequireCPU(uint64(len(runes)))
	for i, r := range runes {
		n, ok := t.ToInt(r)
		if !ok {
			return nil, fmt.Errorf("#%d should be an integer", i+1)
		}
		if n < 0 || n > math.MaxInt32 {
			return nil, fmt.Errorf("#%d value out of range", i+1)
		}
		sz := luastrings.UTF8EncodeInt32(cur, int32(n))
		cur = cur[sz:]
		bufLen += sz
	}
	t.ReleaseBytes(maxLen - bufLen)
	return c.PushingNext1(t.Runtime, rt.StringValue(string(buf[:bufLen]))), nil
}

func codes(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	var (
		s   string
		lax bool
		err error
	)
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	s, err = c.StringArg(0)
	if err != nil {
		return nil, err
	}
	if c.HasNonNilArg(1) {
		lax, err = c.BoolArg(1)
		if err != nil {
			return nil, err
		}
	}
	decode := luastrings.GetDecodeRuneInString(lax)
	var p int64
	var iterF = func(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
		t.RequireCPU(1)
		next := c.Next()
		r, n := decode(s[p:])
		if r == utf8.RuneError {
			switch n {
			case 0:
				return next, nil
			case 1:
				return nil, errInvalidCode
			}
			// If n > 1, then it is a successful decode in lax mode.
		}
		t.Push1(next, rt.IntValue(p+1))
		t.Push1(next, rt.IntValue(int64(r)))
		p += int64(n)
		return next, nil
	}
	var iter = t.NewGoFunction(iterF, "codesiterator", 0, false, rt.NoYieldAcross)
	iter.SolemnlyDeclareCompliance(rt.ComplyCpuSafe | rt.ComplyMemSafe | rt.ComplyTimeSafe | rt.ComplyIoSafe)
	return c.PushingNext1(t.Runtime, rt.FunctionValue(iter)), nil
}

func codepoint(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	var ii int64 = 1
	s, err := c.StringArg(0)
	if err == nil && c.HasNonNilArg(1) {
		ii, err = c.IntArg(1)
	}
	jj := ii
	if err == nil && c.HasNonNilArg(2) {
		jj, err = c.IntArg(2)
	}
	lax := false
	if err == nil && c.HasNonNilArg(3) {
		lax, err = c.BoolArg(3)
	}
	if err != nil {
		return nil, err
	}
	decode := luastrings.GetDecodeRuneInString(lax)
	next := c.Next()
	i := luastrings.StringNormPos(s, rt.ClampToInt(ii))
	if i < 1 {
		return nil, errPosOutOfRange
	}
	j := luastrings.StringNormPos(s, rt.ClampToInt(jj))
	if j > len(s) {
		return nil, errPosOutOfRange
	}
	for k := i - 1; k < j; {
		t.RequireCPU(1)
		r, sz := decode(s[k:])
		if r == utf8.RuneError && sz <= 1 {
			return nil, errInvalidCode
		}
		t.Push1(next, rt.IntValue(int64(r)))
		k += sz
	}
	return next, nil
}

func lenf(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	var ii int64 = 1
	s, err := c.StringArg(0)
	if err == nil && c.HasNonNilArg(1) {
		ii, err = c.IntArg(1)
	}
	var jj int64 = -1
	if err == nil && c.HasNonNilArg(2) {
		jj, err = c.IntArg(2)
	}
	var lax = false
	if err == nil && c.HasNonNilArg(3) {
		lax, err = c.BoolArg(3)
	}
	if err != nil {
		return nil, err
	}
	var (
		decode = luastrings.GetDecodeRuneInString(lax)
		next   = c.Next()
		i      = luastrings.StringNormPos(s, rt.ClampToInt(ii))
		j      = luastrings.StringNormPos(s, rt.ClampToInt(jj))
		slen   int64
	)
	if i <= 0 || i > len(s)+1 || j > len(s) {
		return nil, errPosOutOfRange
	}
	for k := i - 1; k < j; {
		t.RequireCPU(1)
		r, sz := decode(s[k:])
		if r == utf8.RuneError && sz <= 1 {
			t.Push1(next, rt.NilValue)
			t.Push1(next, rt.IntValue(int64(k+1)))
			return next, nil
		}
		k += sz
		slen++
	}
	t.Push1(next, rt.IntValue(slen))
	return next, nil
}

func offset(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.CheckNArgs(2); err != nil {
		return nil, err
	}
	var nn int64
	ss, err := c.StringArg(0)
	if err == nil {
		nn, err = c.IntArg(1)
	}
	var ii int64 = 1
	if nn < 0 {
		ii = int64(len(ss) + 1)
	}
	if err == nil && c.HasNonNilArg(2) {
		ii, err = c.IntArg(2)
	}
	if err != nil {
		return nil, err
	}
	i := luastrings.StringNormPos(ss, rt.ClampToInt(ii)) - 1
	s := string(ss)
	if i < 0 || i > len(s) {
		return nil, errPosOutOfRange
	}
	if nn == 0 {
		// Special case: locate the starting position of the current
		// code point.
		for i >= 0 && i < len(s) && !utf8.RuneStart(s[i]) {
			t.RequireCPU(1)
			i--
		}
	} else {
		if i < len(s) && !utf8.RuneStart(s[i]) {
			return nil, errors.New("initial position is a continuation byte")
		}
		if nn > 0 {
			nn--
			// Go forward
			for nn > 0 {
				t.RequireCPU(1)
				i++
				if i >= len(s) {
					nn--
					break
				}
				if utf8.RuneStart(s[i]) {
					nn--
				}
			}
		} else {
			// Go backward
			for nn < 0 && i > 0 {
				t.RequireCPU(1)
				i--
				if utf8.RuneStart(s[i]) {
					nn++
				}
			}
		}
	}
	if nn == 0 {
		// Calculate start and end positions
		startPos := int64(i + 1)
		var endPos int64
		if i < len(s) {
			_, sz := utf8.DecodeRuneInString(s[i:])
			endPos = int64(i + sz)
		} else {
			// Past the end of string
			endPos = int64(len(s) + 1)
		}
		return c.PushingNext(t.Runtime, rt.IntValue(startPos), rt.IntValue(endPos)), nil
	}
	// Failed to find the character
	return c.PushingNext(t.Runtime, rt.NilValue, rt.NilValue), nil
}

var errInvalidCode = errors.New("invalid UTF-8 code")
var errPosOutOfRange = errors.New("position out of range")
