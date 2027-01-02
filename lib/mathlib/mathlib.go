package mathlib

import (
	crypto "crypto/rand"
	"encoding/binary"
	"errors"
	"math"
	"math/rand"

	"github.com/arnodel/golua/lib/packagelib"
	rt "github.com/arnodel/golua/runtime"
)

type mathKeyType struct{}

var mathKey = rt.AsValue(mathKeyType{})

// mathData holds per-runtime state for the math library.
type mathData struct {
	rng *rand.Rand
}

var LibLoader = packagelib.Loader{
	Load: load,
	Name: "math",
}

func load(r *rt.Runtime) (rt.Value, func()) {
	pkg := rt.NewTable()
	r.SetEnv(pkg, "huge", rt.FloatValue(math.Inf(1)))
	r.SetEnv(pkg, "maxinteger", rt.IntValue(math.MaxInt64))
	r.SetEnv(pkg, "mininteger", rt.IntValue(math.MinInt64))
	r.SetEnv(pkg, "pi", rt.FloatValue(math.Pi))

	rt.SolemnlyDeclareCompliance(
		rt.ComplyCpuSafe|rt.ComplyMemSafe|rt.ComplyTimeSafe|rt.ComplyIoSafe,

		r.SetEnvGoFunc(pkg, "abs", abs, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "acos", acos, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "asin", asin, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "atan", atan, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "ceil", ceil, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "cos", cos, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "deg", deg, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "exp", exp, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "floor", floor, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "fmod", fmod, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "frexp", frexp, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "ldexp", ldexp, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "log", log, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "max", max, 1, true, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "min", min, 1, true, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "modf", modf, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "rad", rad, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "random", random, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "randomseed", randomseed, 2, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "sin", sin, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "sqrt", sqrt, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "tan", tan, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "tointeger", tointeger, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "type", typef, 1, false, rt.NoYieldAcross),
		r.SetEnvGoFunc(pkg, "ult", ult, 2, false, rt.NoYieldAcross),
	)

	// Store per-runtime math state in the registry with a random initial seed.
	r.SetRegistry(mathKey, rt.AsValue(&mathData{}))
	setRandSeed(r, cryptoRandSeed())

	return rt.TableValue(pkg), nil
}

func abs(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	next := c.Next()
	n, f, tp := t.ToNumber(c.Arg(0))
	switch tp {
	case rt.IsInt:
		if n < 0 {
			n = -n
		}
		t.Push1(next, rt.IntValue(n))
	case rt.IsFloat:
		t.Push1(next, rt.FloatValue(math.Abs(f)))
	default:
		return nil, errors.New("#1 must be a number")
	}
	return next, nil
}

func acos(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	x, err := c.FloatArg(0)
	if err != nil {
		return nil, err
	}
	y := rt.FloatValue(math.Acos(x))
	return c.PushingNext1(t.Runtime, y), nil
}

func asin(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	x, err := c.FloatArg(0)
	if err != nil {
		return nil, err
	}
	y := rt.FloatValue(math.Asin(x))
	return c.PushingNext1(t.Runtime, y), nil
}

func atan(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	y, err := c.FloatArg(0)
	if err != nil {
		return nil, err
	}
	var x float64 = 1
	if c.HasNonNilArg(1) {
		x, err = c.FloatArg(1)
		if err != nil {
			return nil, err
		}
	}
	z := rt.FloatValue(math.Atan2(y, x))
	return c.PushingNext1(t.Runtime, z), nil
}

func ceil(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	next := c.Next()
	n, f, tp := t.ToNumber(c.Arg(0))
	switch tp {
	case rt.IsInt:
		t.Push1(next, rt.IntValue(n))
	case rt.IsFloat:
		f = math.Ceil(f)
		n = int64(f)
		if float64(n) == f {
			t.Push1(next, rt.IntValue(n))
		} else {
			t.Push1(next, rt.FloatValue(f))
		}
	default:
		return nil, errors.New("#1 must be a number")
	}
	return next, nil
}

func cos(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	x, err := c.FloatArg(0)
	if err != nil {
		return nil, err
	}
	y := rt.FloatValue(math.Cos(x))
	return c.PushingNext1(t.Runtime, y), nil
}

func deg(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	x, err := c.FloatArg(0)
	if err != nil {
		return nil, err
	}
	y := rt.FloatValue(x * 180 / math.Pi)
	return c.PushingNext1(t.Runtime, y), nil
}

func exp(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	x, err := c.FloatArg(0)
	if err != nil {
		return nil, err
	}
	y := rt.FloatValue(math.Exp(x))
	return c.PushingNext1(t.Runtime, y), nil
}

func floor(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	next := c.Next()
	n, f, tp := t.ToNumber(c.Arg(0))
	switch tp {
	case rt.IsInt:
		t.Push1(next, rt.IntValue(n))
	case rt.IsFloat:
		f = math.Floor(f)
		n = int64(f)
		if float64(n) == f {
			t.Push1(next, rt.IntValue(n))
		} else {
			t.Push1(next, rt.FloatValue(f))
		}
	default:
		return nil, errors.New("#1 must be a number")
	}
	return next, nil
}

func fmod(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.CheckNArgs(2); err != nil {
		return nil, err
	}
	x, tx := t.ToNumberValue(c.Arg(0))
	y, ty := t.ToNumberValue(c.Arg(1))
	if tx == rt.NaN || ty == rt.NaN {
		return nil, errors.New("expected numeric arguments")
	}
	// The result has the sign of x, as in Go and in C, so this is not rt.Mod.
	if tx == rt.IsInt && ty == rt.IsInt {
		if y.AsInt() == 0 {
			return nil, errors.New("attempt to perform 'n%0'")
		}
		return c.PushingNext1(t.Runtime, rt.IntValue(x.AsInt()%y.AsInt())), nil
	}
	fx, _ := rt.ToFloat(x)
	fy, _ := rt.ToFloat(y)
	return c.PushingNext1(t.Runtime, rt.FloatValue(math.Mod(fx, fy))), nil
}

func log(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	x, err := c.FloatArg(0)
	if err != nil {
		return nil, err
	}
	y := math.Log(x)
	if c.HasNonNilArg(1) {
		b, err := c.FloatArg(1)
		if err != nil {
			return nil, err
		}
		y = y / math.Log(b)
	}
	return c.PushingNext1(t.Runtime, rt.FloatValue(y)), nil
}

func max(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	x := c.Arg(0)
	for _, y := range c.Etc() {
		lt, err := rt.Lt(t, x, y)
		if err != nil {
			return nil, err
		}
		if lt {
			x = y
		}
	}
	return c.PushingNext1(t.Runtime, x), nil
}

func min(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	x := c.Arg(0)
	for _, y := range c.Etc() {
		lt, err := rt.Lt(t, y, x)
		if err != nil {
			return nil, err
		}
		if lt {
			x = y
		}
	}
	return c.PushingNext1(t.Runtime, x), nil
}

func modf(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	next := c.Next()
	arg := c.Arg(0)
	if _, ok := arg.TryInt(); ok {
		t.Push1(next, arg)
		t.Push1(next, rt.FloatValue(0))
		return next, nil
	}

	x, ok := arg.TryFloat()
	if !ok {
		return nil, errors.New("#1 must be numeric")
	}
	var i, f float64
	if math.IsInf(x, 0) {
		i, f = x, 0
	} else {
		i, f = math.Modf(x)
	}
	t.Push1(next, rt.FloatValue(i))
	t.Push1(next, rt.FloatValue(f))
	return next, nil
}

func rad(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	x, err := c.FloatArg(0)
	if err != nil {
		return nil, err
	}
	y := rt.FloatValue(x * math.Pi / 180)
	return c.PushingNext1(t.Runtime, y), nil
}

func random(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	rng := getRand(t.Runtime)
	var (
		err error
		m   int64 = 1
		n   int64
	)
	switch c.NArgs() {
	case 0:
		return c.PushingNext1(t.Runtime, rt.FloatValue(rng.Float64())), nil
	case 1:
		n, err = c.IntArg(0)
		// Special case, new in Lua 5.4: math.random(0) returns a uniform integer.
		if err == nil && n == 0 {
			return c.PushingNext1(t.Runtime, rt.IntValue(int64(rng.Uint64()))), nil
		}
	case 2:
		m, err = c.IntArg(0)
		if err == nil {
			n, err = c.IntArg(1)
		}
	}
	if err != nil {
		return nil, err
	}
	if m > n {
		return nil, errors.New("#2 must be >= #1")
	}
	var r int64
	if m <= 0 && m+math.MaxInt64 < n {
		// There's >= 50% chance the loop stops at each iteration so we're OK!
		for {
			r = int64(rng.Uint64())
			if r >= m && r <= n {
				break
			}
		}
	} else if m+math.MaxInt64 == n {
		r = rng.Int63()
	} else {
		r = rng.Int63n(n - m + 1)
	}
	return c.PushingNext1(t.Runtime, rt.IntValue(m+r)), nil
}

func randomseed(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	var (
		seed int64
		err  error
	)
	if c.NArgs() == 0 {
		seed = cryptoRandSeed()
	} else {
		seed, err = c.IntArg(0)
		if err != nil {
			return nil, err
		}
	}
	if c.HasNonNilArg(1) {
		seed2, err := c.IntArg(1)
		if err != nil {
			return nil, err
		}
		// In Go the seed is only 64 bits so we mangle the seeds
		seed ^= seed2
	}
	setRandSeed(t.Runtime, seed)
	return c.PushingNext(t.Runtime, rt.IntValue(seed), rt.IntValue(0)), nil
}

func sin(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	x, err := c.FloatArg(0)
	if err != nil {
		return nil, err
	}
	y := rt.FloatValue(math.Sin(x))
	return c.PushingNext1(t.Runtime, y), nil
}

func sqrt(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	x, err := c.FloatArg(0)
	if err != nil {
		return nil, err
	}
	y := rt.FloatValue(math.Sqrt(x))
	return c.PushingNext1(t.Runtime, y), nil
}

func tan(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	x, err := c.FloatArg(0)
	if err != nil {
		return nil, err
	}
	y := rt.FloatValue(math.Tan(x))
	return c.PushingNext1(t.Runtime, y), nil
}

func tointeger(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	n, err := c.IntArg(0)
	if err != nil {
		return c.PushingNext1(t.Runtime, rt.NilValue), nil
	}
	return c.PushingNext1(t.Runtime, rt.IntValue(n)), nil
}

func typef(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	var tp rt.Value
	switch c.Arg(0).NumberType() {
	case rt.IntType:
		tp = rt.StringValue("integer")
	case rt.FloatType:
		tp = rt.StringValue("float")
	}
	return c.PushingNext1(t.Runtime, tp), nil
}

func ult(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.CheckNArgs(2); err != nil {
		return nil, err
	}
	x, err := c.IntArg(0)
	var y int64
	if err == nil {
		y, err = c.IntArg(1)
	}
	if err != nil {
		return nil, err
	}
	lt := rt.BoolValue(uint64(x) < uint64(y))
	return c.PushingNext1(t.Runtime, lt), nil
}

func frexp(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.Check1Arg(); err != nil {
		return nil, err
	}
	x, err := c.FloatArg(0)
	if err != nil {
		return nil, err
	}
	m, e := math.Frexp(x)
	return c.PushingNext(t.Runtime, rt.FloatValue(m), rt.IntValue(int64(e))), nil
}

func ldexp(t *rt.Thread, c *rt.GoCont) (rt.Cont, error) {
	if err := c.CheckNArgs(2); err != nil {
		return nil, err
	}
	x, err := c.FloatArg(0)
	if err != nil {
		return nil, err
	}
	e, err := c.IntArg(1)
	if err != nil {
		return nil, err
	}
	return c.PushingNext1(t.Runtime, rt.FloatValue(ldexpSaturating(x, e))), nil
}

// maxLdexpExp bounds the exponent passed to math.Ldexp. It is far beyond the
// 2098 binary orders of magnitude between the smallest subnormal and the
// largest float64, so any larger exponent gives the same 0 or Inf result.
const maxLdexpExp = 1 << 16

// ldexpSaturating is math.Ldexp for a Lua integer exponent. The exponent is
// bounded first because math.Ldexp's own exponent arithmetic overflows near
// math.MaxInt and math.MinInt (math.Ldexp(2, math.MaxInt) returns 0, not
// +Inf), and because int(e) would wrap where int is 32 bits.
func ldexpSaturating(x float64, e int64) float64 {
	if e > maxLdexpExp {
		return math.Ldexp(x, maxLdexpExp)
	}
	if e < -maxLdexpExp {
		return math.Ldexp(x, -maxLdexpExp)
	}
	return math.Ldexp(x, int(e))
}

//
// Helper functions for manipulating mathData and managing randomness
//

func getMathData(r *rt.Runtime) *mathData {
	return r.Registry(mathKey).Interface().(*mathData)
}

func getRand(r *rt.Runtime) *rand.Rand {
	return getMathData(r).rng
}

func setRandSeed(r *rt.Runtime, seed int64) {
	d := getMathData(r)
	d.rng = rand.New(rand.NewSource(seed))
}

func cryptoRandSeed() int64 {
	var seed int64
	binary.Read(crypto.Reader, binary.LittleEndian, &seed)
	return seed
}
