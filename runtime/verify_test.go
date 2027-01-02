package runtime

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/arnodel/golua/code"
)

// A frame with 2 registers, no upvalues, and 2 constants.
func testCode(ops ...code.Opcode) *Code {
	return &Code{code: ops, lines: make([]int32, len(ops)), RegCount: 2, consts: []Value{IntValue(1), StringValue("x")}}
}

var r0, r1, r2 = code.ValueReg(0), code.ValueReg(1), code.ValueReg(2)

func TestVerifyCounts(t *testing.T) {
	for _, c := range []struct {
		name string
		code *Code
		want string
	}{
		{"no register for the continuation", &Code{RegCount: 0}, "register count"},
		{"too many registers", &Code{RegCount: 257}, "register count"},
		{"too many upvalues", &Code{RegCount: 1, UpvalueCount: 257, UpNames: make([]string, 257)}, "upvalue count"},
		{"negative upvalues", &Code{RegCount: 1, UpvalueCount: -1}, "upvalue count"},
		{"names and upvalues disagree", &Code{RegCount: 1, UpvalueCount: 1}, "upvalue names"},
		{"an opcode without a line", &Code{RegCount: 1, code: make([]code.Opcode, 2), lines: make([]int32, 1)}, "lines for"},
	} {
		err := c.code.verify()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error about the %s", c.name, err, c.want)
		}
	}
	ok := &Code{code: []code.Opcode{code.Call(r0)}, lines: []int32{1}, RegCount: 256, UpvalueCount: 256, UpNames: make([]string, 256)}
	if err := ok.verify(); err != nil {
		t.Errorf("largest frame: %v", err)
	}
}

func TestVerifyEntryLoads(t *testing.T) {
	load := func(up, reg uint8) *Code {
		return &Code{code: []code.Opcode{code.Call(r0)}, lines: []int32{1}, RegCount: 2, UpvalueCount: 1, UpNames: []string{"x"}, entryLoads: []code.EntryLoad{{Up: up, Reg: reg}}}
	}
	if err := load(0, 1).verify(); err != nil {
		t.Errorf("valid entry load: %v", err)
	}

	for _, c := range []struct {
		name string
		code *Code
		want string
	}{
		{"from a missing upvalue", load(1, 1), "entry load from upvalue"},
		{"into the continuation's register", load(0, 0), "entry load into register"},
		{"into a register outside the frame", load(0, 2), "entry load into register"},
	} {
		err := c.code.verify()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error about the %s", c.name, err, c.want)
		}
	}
}

func TestVerifyOpcodes(t *testing.T) {
	type tc struct {
		name string
		op   code.Opcode
		ok   bool
	}
	cases := []tc{
		// Type1: A, B, C are registers.
		{"type1 in range", code.Combine(code.OpAdd, r1, r0, r1), true},
		{"type1 bad A", code.Combine(code.OpAdd, r2, r0, r0), false},
		{"type1 bad B", code.Combine(code.OpAdd, r0, r2, r0), false},
		{"type1 bad C", code.Combine(code.OpAdd, r0, r0, r2), false},
		// Type2: A, B, C are registers.
		{"type2 in range", code.LoadLookup(r1, r0, r1), true},
		{"type2 bad C", code.SetIndex(r0, r0, r2), false},
		// Type3: only A is a register; N is a literal or a constant index.
		{"type3 in range", code.LoadInt16(r1, -1), true},
		{"type3 large literal is not a register", code.LoadInt16(r0, 0x7fff), true},
		{"type3 bad A", code.LoadInt16(r2, 0), false},
		{"type3 constant in range", code.LoadConst(r0, code.KIndex(1)), true},
		{"type3 constant out of range", code.LoadConst(r0, code.KIndex(2)), false},
		{"type3 closure constant that isn't code", code.LoadClosure(r0, code.KIndex(1)), false},
		{"type3 closure constant out of range", code.LoadClosure(r0, code.KIndex(0xffff)), false},
		// Type8: A and B are registers; K is a constant index.
		{"type8 in range", code.LoadLookupK(r1, r1, 1), true},
		{"type8 set in range", code.SetIndexK(r0, r1, 0), true},
		{"type8 bad A", code.LoadLookupK(r2, r0, 0), false},
		{"type8 bad B", code.SetIndexK(r0, r2, 0), false},
		{"type8 constant out of range", code.LoadLookupK(r0, r0, 2), false},
		// Type4a: A and B are registers.
		{"type4a in range", code.Transform(code.OpNeg, r1, r0), true},
		{"type4a bad B", code.Transform(code.OpNeg, r0, r2), false},
		{"type4a push", code.Push(r0, r1), true},
		{"upval in range", code.Upval(r0, r1), true},
		{"upval out of range", code.Upval(r0, r2), false},
		{"load in range", code.Load(r1, r0), true},
		{"store out of range", code.Store(r2, r0), false},
		{"newbox in range", code.NewBox(r1), true},
		// Type4b: only A is a register; L and Z are literals.
		{"type4b in range", code.LoadBool(r1, true), true},
		{"type4b literal is not a register", code.LoadStr1(r0, []byte{0xff}), true},
		{"type4b bad A", code.LoadNil(r2), false},
		// Type5: A is a register; D is an offset or a height.
		{"call in range", code.Call(r1), true},
		{"call bad A", code.TailCall(r2), false},
		{"jumpif in range", code.JumpIf(0, r1), true},
		{"jumpif bad A", code.JumpIf(0, r2), false},
		{"cltrunc height is not a register", code.ClTrunc(0xffff), true},
		{"clpush bad A", code.ClPush(r2), false},
		// Type6: A and B are registers; M is an index.
		{"type6 in range", code.LoadEtcLookup(r1, r0, 255), true},
		{"type6 bad B", code.FillTable(r0, r2, 0), false},
		{"type6 index in a register", code.FillTableFrom(r0, r0, r1), true},
		{"type6 bad C", code.FillTableFrom(r0, r0, r2), false},
		{"type6 etclookup with its index in a register", code.LoadEtcLookup(r0, r0, 0) | 1<<24, false},
		// Type0: only A is a register.
		{"type0 in range", code.Receive(r1), true},
		{"type0 bad A", code.ReceiveEtc(r2), false},
	}
	// A call's arguments live in the operand words after it.
	callCases := []struct {
		name string
		ops  []code.Opcode
		ok   bool
	}{
		{"call with arguments in range", append([]code.Opcode{code.CallArgs(r0, 4)}, code.ArgWords([]code.Reg{r1, r1, r0, r1}, nil)...), true},
		{"call with a bad argument", append([]code.Opcode{code.CallArgs(r0, 4)}, code.ArgWords([]code.Reg{r1, r1, r2, r1}, nil)...), false},
		{"jump into the arguments", append(append([]code.Opcode{code.Jump(2), code.CallArgs(r0, 1)}, code.ArgWords([]code.Reg{r1}, nil)...), code.Call(r0)), false},
		{"jump over the arguments", append(append([]code.Opcode{code.Jump(3), code.CallArgs(r0, 1)}, code.ArgWords([]code.Reg{r1}, nil)...), code.Call(r0)), true},
		{"argument words are not opcodes", append([]code.Opcode{code.CallArgs(r0, 3)}, code.ArgWords([]code.Reg{r1, r1, r1}, nil)...), true},
		// Type7: A, B, C are registers, and a jump must follow.
		{"type7 in range", []code.Opcode{code.PrepForLoop(r0, r1, r1), code.Jump(0)}, true},
		{"type7 bad C", []code.Opcode{code.AdvForLoop(r0, r0, r2), code.Jump(0)}, false},
		{"type7 without its jump", []code.Opcode{code.AdvForLoop(r0, r1, r1)}, false},
		{"type7 followed by something else", []code.Opcode{code.PrepForLoop(r0, r1, r1), code.JumpIf(0, r0)}, false},
		// A predicate (Type7 too): B and C are registers, A is 0 or 1, and a
		// jump must follow.
		{"predicate in range", []code.Opcode{code.CompareJump(code.OpLt, r1, r0, true), code.Jump(0)}, true},
		{"predicate bad C", []code.Opcode{code.CompareJump(code.OpEq, r1, r2, false), code.Jump(0)}, false},
		{"predicate without its jump", []code.Opcode{code.CompareJump(code.OpLeq, r1, r0, false)}, false},
		{"predicate with A beyond 1", []code.Opcode{code.CompareJump(code.OpLt, r1, r0, false) | 2<<16, code.Jump(0)}, false},
		{"type7 unknown operation", []code.Opcode{code.Type7Pfx | 9<<24, code.Jump(0)}, false},
	}
	for _, c := range callCases {
		err := testCode(append(c.ops, code.Call(r0))...).verify()
		if c.ok && err != nil {
			t.Errorf("%s: unexpected error %v", c.name, err)
		}
		if !c.ok && err == nil {
			t.Errorf("%s: expected an error", c.name)
		}
	}
	for _, c := range cases {
		err := testCode(c.op, code.Call(r0)).verify()
		if c.ok && err != nil {
			t.Errorf("%s: unexpected error %v", c.name, err)
		}
		if !c.ok && err == nil {
			t.Errorf("%s: expected an error", c.name)
		}
	}
}

// Execution must not be able to run past the end of the code: the run loop
// fetches opcodes without checking where.
func TestVerifyEnd(t *testing.T) {
	for _, c := range []struct {
		name string
		ops  []code.Opcode
		ok   bool
	}{
		{"no code", nil, false},
		{"ends with a return", []code.Opcode{code.LoadNil(r1), code.Call(r0)}, true},
		{"ends with a tail call", []code.Opcode{code.TailCall(r1)}, true},
		{"ends with a jump", []code.Opcode{code.LoadNil(r1), code.Jump(-1)}, true},
		{"ends with a load", []code.Opcode{code.LoadNil(r1)}, false},
		{"ends with a load nothing reaches", []code.Opcode{code.Call(r0), code.LoadNil(r1)}, true},
		{"ends with a load a jump reaches", []code.Opcode{code.Jump(2), code.Call(r0), code.LoadNil(r1)}, false},
		{"ends with a conditional jump", []code.Opcode{code.JumpIf(0, r1)}, false},
		{"ends with a call that returns here", []code.Opcode{code.Call(r1)}, false},
		{"ends with the arguments of a return", append([]code.Opcode{code.CallArgs(r0, 1)}, code.ArgWords([]code.Reg{r1}, nil)...), true},
		{"ends with the arguments of a call that returns here", append([]code.Opcode{code.CallArgs(r1, 1)}, code.ArgWords([]code.Reg{r1}, nil)...), false},
		{"call whose arguments run past the end", []code.Opcode{code.CallArgs(r0, 1)}, false},
		{"predicate whose jump is the last word", []code.Opcode{code.CompareJump(code.OpLt, r1, r0, false), code.Jump(0)}, false},
		{"predicate with an opcode to step to", []code.Opcode{code.CompareJump(code.OpLt, r1, r0, false), code.Jump(0), code.Call(r0)}, true},
		{"for loop whose jump is the last word", []code.Opcode{code.AdvForLoop(r0, r1, r1), code.Jump(0)}, false},
	} {
		err := testCode(c.ops...).verify()
		if c.ok && err != nil {
			t.Errorf("%s: unexpected error %v", c.name, err)
		}
		if !c.ok && err == nil {
			t.Errorf("%s: expected an error", c.name)
		}
	}
}

func TestVerifyJumps(t *testing.T) {
	// Three opcodes; jumps are relative to the jump itself.
	for _, c := range []struct {
		name   string
		offset code.Offset
		ok     bool
	}{
		{"to the first opcode", -1, true},
		{"to itself", 0, true},
		{"to the last opcode", 1, true},
		{"past the end", 2, false},
		{"before the start", -2, false},
	} {
		c1 := testCode(code.LoadNil(r1), code.Jump(c.offset), code.Call(r0))
		err := c1.verify()
		if c.ok && err != nil {
			t.Errorf("jump %s: unexpected error %v", c.name, err)
		}
		if !c.ok && err == nil {
			t.Errorf("jump %s: expected an error", c.name)
		}
	}
}

// Compiled code passes, all the way down to nested functions.
func TestVerifyCompiledCode(t *testing.T) {
	r := New(io.Discard)
	clos, err := r.CompileAndLoadLuaChunk("test", []byte(`
		local x, y = 1, 2
		local function f(...)
			local t = {...}
			for i = 1, #t do x = x + t[i] end
			return function() return x, y end
		end
		return f(3, 4)()
	`), TableValue(r.GlobalEnv()))
	if err != nil {
		t.Fatal(err)
	}
	// All the functions of a chunk share its constant table, and are in it.
	n := 0
	for _, k := range clos.consts {
		if c, ok := k.TryCode(); ok {
			n++
			if err := c.verify(); err != nil {
				t.Errorf("%s: %v", c.name, err)
			}
		}
	}
	if n != 3 {
		t.Errorf("found %d functions, want 3", n)
	}
}

// A binary chunk that names a register outside its frame is rejected when it
// is loaded, rather than when it runs.
func TestVerifyBinaryChunk(t *testing.T) {
	bad := &Code{
		source:   "test",
		name:     "bad",
		code:     []code.Opcode{code.Receive(r0), code.LoadNil(r2), code.Call(r0)},
		lines:    []int32{1, 1, 1},
		RegCount: 2,
	}
	var buf bytes.Buffer
	if _, err := MarshalConst(&buf, CodeValue(bad), 1<<20); err != nil {
		t.Fatal(err)
	}
	_, _, err := UnmarshalConst(&buf, 1<<20)
	if err == nil || !strings.Contains(err.Error(), "r2") {
		t.Errorf("got %v, want an error about register r2", err)
	}
}
