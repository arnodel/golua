package ir

import (
	"fmt"
	"strings"

	"github.com/arnodel/golua/ops"
)

// Instruction is the interface that all ir instruction types must implement.
type Instruction interface {
	fmt.Stringer
	Operands
	ProcessInstr(InstrProcessor)
}

// Operands describes which registers an instruction reads and which it
// writes, and lets a pass substitute one read register for another.  Every
// instruction implements it; a register that an instruction both reads and
// writes (a for loop's control registers, say) appears in both lists.
//
// A table being stored into or filled counts as read: the instruction reads
// the register to find the table.  Upvalues captured by a closure count as
// read too, although they are cells shared by reference; passes do not
// substitute cells.
type Operands interface {
	// AppendReads appends the registers the instruction reads to rs, and
	// AppendWrites those it writes.  Passes ask this of every instruction,
	// some several times, so they give the same slice again each time:
	//
	//	reads = instr.AppendReads(reads[:0])
	AppendReads(rs []Register) []Register
	AppendWrites(rs []Register) []Register
	// ReplaceRead returns the instruction with every read of from reading to
	// instead.  Writes are not affected.
	ReplaceRead(from, to Register) Instruction
}

func sub(r, from, to Register) Register {
	if r == from {
		return to
	}
	return r
}

// SetRegInstruction is the interface that instructions that set the value of a
// register must implement.
type SetRegInstruction interface {
	DestReg() Register
	WithDestReg(Register) Instruction
}

// An InstrProcessor can process any instruction.
type InstrProcessor interface {

	// Real instructions
	ProcessCombineInstr(Combine)
	ProcessTransformInstr(Transform)
	ProcessLoadConstInstr(LoadConst)
	ProcessPushInstr(Push)
	ProcessJumpInstr(Jump)
	ProcessJumpIfInstr(JumpIf)
	ProcessJumpIfCmpInstr(JumpIfCmp)
	ProcessCallInstr(Call)
	ProcessMkClosureInstr(MkClosure)
	ProcessMkContInstr(MkCont)
	ProcessClearRegInstr(ClearReg)
	ProcessMkTableInstr(MkTable)
	ProcessMkVarargTableInstr(MkVarargTable)
	ProcessLookupInstr(Lookup)
	ProcessLookupKInstr(LookupK)
	ProcessSetIndexInstr(SetIndex)
	ProcessSetIndexKInstr(SetIndexK)
	ProcessReceiveInstr(Receive)
	ProcessReceiveEtcInstr(ReceiveEtc)
	ProcessEtcLookupInstr(EtcLookup)
	ProcessFillTableInstr(FillTable)
	ProcessTruncateCloseStackInstr(TruncateCloseStack)
	ProcessPushCloseStackInstr(PushCloseStack)
	ProcessPrepForLoopInstr(PrepForLoop)
	ProcessAdvForLoopInstr(AdvForLoop)
	ProcessLoadInstr(Load)
	ProcessStoreInstr(Store)
	ProcessNewBoxInstr(NewBox)

	// These are hints that a register is needed or no longer needed.
	ProcessTakeRegisterInstr(TakeRegister)
	ProcessReleaseRegisterInstr(ReleaseRegister)

	// A label (for jumping to)
	ProcessDeclareLabelInstr(DeclareLabel)
}

// A Register is an IR register.  The number of IR registers is not bounded
// (other than the bounds of the underling type).
type Register uint

func (r Register) String() string {
	return fmt.Sprintf("r%d", r)
}

// A Label is a location in the IR code.
type Label uint

func (l Label) String() string {
	return fmt.Sprintf("L%d", l)
}

// Combine applies the binary operator Op to Lsrc and Rsrc and stores the result
// in Dst.
type Combine struct {
	Op   ops.Op   // Operator to apply to Lsrc and Rsrc
	Dst  Register // Destination register
	Lsrc Register // Left operand register
	Rsrc Register // Right operand register
}

// DestReg returns the destination register of this instruction.
func (c Combine) DestReg() Register {
	return c.Dst
}

// WithDestReg returns the same isntruction with a new destination register.
func (c Combine) WithDestReg(r Register) Instruction {
	c.Dst = r
	return c
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (c Combine) ProcessInstr(p InstrProcessor) {
	p.ProcessCombineInstr(c)
}

func (c Combine) AppendReads(rs []Register) []Register  { return append(rs, c.Lsrc, c.Rsrc) }
func (c Combine) AppendWrites(rs []Register) []Register { return append(rs, c.Dst) }
func (c Combine) ReplaceRead(from, to Register) Instruction {
	c.Lsrc, c.Rsrc = sub(c.Lsrc, from, to), sub(c.Rsrc, from, to)
	return c
}

func (c Combine) String() string {
	return fmt.Sprintf("%s := %s(%s, %s)", c.Dst, c.Op, c.Lsrc, c.Rsrc)
}

// Transform applies a unary operator Op to Src and stores the result in Dst.
type Transform struct {
	Op  ops.Op   // Operator to apply to Src
	Dst Register // Destination register
	Src Register // Operand register
}

// DestReg returns the destination register of this instruction.
func (t Transform) DestReg() Register {
	return t.Dst
}

// WithDestReg returns the same isntruction with a new destination register.
func (t Transform) WithDestReg(r Register) Instruction {
	t.Dst = r
	return t
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (t Transform) ProcessInstr(p InstrProcessor) {
	p.ProcessTransformInstr(t)
}

func (t Transform) AppendReads(rs []Register) []Register  { return append(rs, t.Src) }
func (t Transform) AppendWrites(rs []Register) []Register { return append(rs, t.Dst) }
func (t Transform) ReplaceRead(from, to Register) Instruction {
	t.Src = sub(t.Src, from, to)
	return t
}

func (t Transform) String() string {
	return fmt.Sprintf("%s := %s(%s)", t.Dst, t.Op, t.Src)
}

// LoadConst loads a constant into a register.
type LoadConst struct {
	Dst  Register // Destination register
	Kidx uint     // Index of the constant to load
}

// DestReg returns the destination register of this instruction.
func (l LoadConst) DestReg() Register {
	return l.Dst
}

// WithDestReg returns the same isntruction with a new destination register.
func (l LoadConst) WithDestReg(r Register) Instruction {
	l.Dst = r
	return l
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (l LoadConst) ProcessInstr(p InstrProcessor) {
	p.ProcessLoadConstInstr(l)
}

func (l LoadConst) AppendReads(rs []Register) []Register      { return rs }
func (l LoadConst) AppendWrites(rs []Register) []Register     { return append(rs, l.Dst) }
func (l LoadConst) ReplaceRead(from, to Register) Instruction { return l }

func (l LoadConst) String() string {
	return fmt.Sprintf("%s := k%d", l.Dst, l.Kidx)
}

// Push pushes the contents of a register into a continuation.
type Push struct {
	Cont Register // Destination register (should contain a continuation)
	Item Register // Register containing item to push
	Etc  bool     // True if the Item is an etc value.
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (p Push) ProcessInstr(ip InstrProcessor) {
	ip.ProcessPushInstr(p)
}

func (p Push) AppendReads(rs []Register) []Register  { return append(rs, p.Cont, p.Item) }
func (p Push) AppendWrites(rs []Register) []Register { return rs }
func (p Push) ReplaceRead(from, to Register) Instruction {
	p.Cont, p.Item = sub(p.Cont, from, to), sub(p.Item, from, to)
	return p
}

func (p Push) String() string {
	return fmt.Sprintf("push %s to %s", p.Item, p.Cont)
}

// Jump jumps to the givel label.
type Jump struct {
	Label Label
}

func (j Jump) String() string {
	return fmt.Sprintf("jump %s", j.Label)
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (j Jump) ProcessInstr(p InstrProcessor) {
	p.ProcessJumpInstr(j)
}

func (j Jump) AppendReads(rs []Register) []Register      { return rs }
func (j Jump) AppendWrites(rs []Register) []Register     { return rs }
func (j Jump) ReplaceRead(from, to Register) Instruction { return j }

// JumpIf jumps to the given label if the boolean value in Cond is different from Not.
type JumpIf struct {
	Cond  Register
	Label Label
	Not   bool
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (j JumpIf) ProcessInstr(p InstrProcessor) {
	p.ProcessJumpIfInstr(j)
}

func (j JumpIf) AppendReads(rs []Register) []Register  { return append(rs, j.Cond) }
func (j JumpIf) AppendWrites(rs []Register) []Register { return rs }
func (j JumpIf) ReplaceRead(from, to Register) Instruction {
	j.Cond = sub(j.Cond, from, to)
	return j
}

func (j JumpIf) String() string {
	return fmt.Sprintf("jump %s if %s is not %t", j.Label, j.Cond, j.Not)
}

// Call pushes the values of Args into Cont, in order, and moves execution to
// it.  Cont holds a continuation, or the value to call, whose continuation
// the call makes.  Values pushed earlier (an etc, say) come first.
type Call struct {
	Cont Register
	Args []Register
	Tail bool
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (c Call) ProcessInstr(p InstrProcessor) {
	p.ProcessCallInstr(c)
}

func (c Call) AppendReads(rs []Register) []Register  { return append(append(rs, c.Cont), c.Args...) }
func (c Call) AppendWrites(rs []Register) []Register { return rs }
func (c Call) ReplaceRead(from, to Register) Instruction {
	c.Cont = sub(c.Cont, from, to)
	args := make([]Register, len(c.Args))
	for i, r := range c.Args {
		args[i] = sub(r, from, to)
	}
	c.Args = args
	return c
}

func (c Call) String() string {
	return fmt.Sprintf("call %s%v, tail=%t", c.Cont, c.Args, c.Tail)
}

// MkClosure creates a new closure with the given code and upvalues and puts it in Dst.
type MkClosure struct {
	Dst      Register
	Code     uint
	Upvalues []Register
}

// DestReg returns the destination register of this instruction.
func (m MkClosure) DestReg() Register {
	return m.Dst
}

// WithDestReg returns the same isntruction with a new destination register.
func (m MkClosure) WithDestReg(r Register) Instruction {
	m.Dst = r
	return m
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (m MkClosure) ProcessInstr(p InstrProcessor) {
	p.ProcessMkClosureInstr(m)
}

func (m MkClosure) AppendReads(rs []Register) []Register  { return append(rs, m.Upvalues...) }
func (m MkClosure) AppendWrites(rs []Register) []Register { return append(rs, m.Dst) }
func (m MkClosure) ReplaceRead(from, to Register) Instruction {
	ups := make([]Register, len(m.Upvalues))
	for j, r := range m.Upvalues {
		ups[j] = sub(r, from, to)
	}
	m.Upvalues = ups
	return m
}

func (m MkClosure) String() string {
	return fmt.Sprintf("%s := mkclos(k%d; %s)", m.Dst, m.Code, joinRegisters(m.Upvalues, ", "))
}

func joinRegisters(regs []Register, sep string) string {
	us := []string{}
	for _, r := range regs {
		us = append(us, r.String())
	}
	return strings.Join(us, sep)
}

// MkCont creates a new continuation for the given closure and puts it in Dst.
type MkCont struct {
	Dst     Register
	Closure Register
	Tail    bool
}

// DestReg returns the destination register of this instruction.
func (m MkCont) DestReg() Register {
	return m.Dst
}

// WithDestReg returns the same isntruction with a new destination register.
func (m MkCont) WithDestReg(r Register) Instruction {
	m.Dst = r
	return m
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (m MkCont) ProcessInstr(p InstrProcessor) {
	p.ProcessMkContInstr(m)
}

func (m MkCont) AppendReads(rs []Register) []Register  { return append(rs, m.Closure) }
func (m MkCont) AppendWrites(rs []Register) []Register { return append(rs, m.Dst) }
func (m MkCont) ReplaceRead(from, to Register) Instruction {
	m.Closure = sub(m.Closure, from, to)
	return m
}

func (m MkCont) String() string {
	return fmt.Sprintf("%s := mkcont(%s, tail=%t)", m.Dst, m.Closure, m.Tail)
}

// ClearReg resets the given register to nil (if it contained a cell, this cell
// is removed).
type ClearReg struct {
	Dst Register
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (i ClearReg) ProcessInstr(p InstrProcessor) {
	p.ProcessClearRegInstr(i)
}

func (i ClearReg) AppendReads(rs []Register) []Register      { return rs }
func (i ClearReg) AppendWrites(rs []Register) []Register     { return append(rs, i.Dst) }
func (i ClearReg) ReplaceRead(from, to Register) Instruction { return i }

func (i ClearReg) String() string {
	return fmt.Sprintf("clrreg(%s)", i.Dst)
}

// Load reads the contents of the box held in Box into Dst.  A box is a
// value that a captured local lives in, shared with the closures that
// capture it (notes/cells.md); the lowering of cells (LowerCells) emits
// loads, stores and new boxes, and only they touch a box's contents.
type Load struct {
	Dst, Box Register
}

// DestReg returns the destination register of this instruction.
func (l Load) DestReg() Register {
	return l.Dst
}

// WithDestReg returns the same instruction with a new destination register.
func (l Load) WithDestReg(r Register) Instruction {
	l.Dst = r
	return l
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (l Load) ProcessInstr(p InstrProcessor) {
	p.ProcessLoadInstr(l)
}

func (l Load) AppendReads(rs []Register) []Register  { return append(rs, l.Box) }
func (l Load) AppendWrites(rs []Register) []Register { return append(rs, l.Dst) }
func (l Load) ReplaceRead(from, to Register) Instruction {
	l.Box = sub(l.Box, from, to)
	return l
}

func (l Load) String() string {
	return fmt.Sprintf("%s := [%s]", l.Dst, l.Box)
}

// Store writes Src into the box held in Box (see Load).  It writes no
// register: the box is read to be found, like a table being stored into.
type Store struct {
	Box, Src Register
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (s Store) ProcessInstr(p InstrProcessor) {
	p.ProcessStoreInstr(s)
}

func (s Store) AppendReads(rs []Register) []Register  { return append(rs, s.Box, s.Src) }
func (s Store) AppendWrites(rs []Register) []Register { return rs }
func (s Store) ReplaceRead(from, to Register) Instruction {
	s.Box, s.Src = sub(s.Box, from, to), sub(s.Src, from, to)
	return s
}

func (s Store) String() string {
	return fmt.Sprintf("[%s] := %s", s.Box, s.Src)
}

// NewBox puts a new box, holding nil, in Dst (see Load).  A local declared
// in a loop gets one each time round.
type NewBox struct {
	Dst Register
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (n NewBox) ProcessInstr(p InstrProcessor) {
	p.ProcessNewBoxInstr(n)
}

func (n NewBox) AppendReads(rs []Register) []Register      { return rs }
func (n NewBox) AppendWrites(rs []Register) []Register     { return append(rs, n.Dst) }
func (n NewBox) ReplaceRead(from, to Register) Instruction { return n }

func (n NewBox) String() string {
	return fmt.Sprintf("%s := newbox()", n.Dst)
}

// MkTable creates a new empty table and puts it in Dst.  NValues and NFields
// are how many values and fields the table is about to be given, when the
// compiler knows: the table is made with capacity for them.
type MkTable struct {
	Dst              Register
	NValues, NFields int
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (m MkTable) ProcessInstr(p InstrProcessor) {
	p.ProcessMkTableInstr(m)
}

func (m MkTable) AppendReads(rs []Register) []Register      { return rs }
func (m MkTable) AppendWrites(rs []Register) []Register     { return append(rs, m.Dst) }
func (m MkTable) ReplaceRead(from, to Register) Instruction { return m }

func (m MkTable) String() string {
	if m.NValues == 0 && m.NFields == 0 {
		return fmt.Sprintf("%s := mktable()", m.Dst)
	}
	return fmt.Sprintf("%s := mktable(%d, %d)", m.Dst, m.NValues, m.NFields)
}

// MkVarargTable creates a table whose array part points to the vararg data in Etc.
// This allows modifications to the table to affect what ... expands to (Lua 5.5 semantics).
type MkVarargTable struct {
	Dst Register
	Etc Register
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (m MkVarargTable) ProcessInstr(p InstrProcessor) {
	p.ProcessMkVarargTableInstr(m)
}

func (m MkVarargTable) AppendReads(rs []Register) []Register  { return append(rs, m.Etc) }
func (m MkVarargTable) AppendWrites(rs []Register) []Register { return append(rs, m.Dst, m.Etc) }
func (m MkVarargTable) ReplaceRead(from, to Register) Instruction {
	m.Etc = sub(m.Etc, from, to)
	return m
}

func (m MkVarargTable) String() string {
	return fmt.Sprintf("%s := mkvargtable(%s)", m.Dst, m.Etc)
}

// DestReg returns the destination register of this instruction.
func (m MkVarargTable) DestReg() Register {
	return m.Dst
}

// WithDestReg returns the same instruction with a new destination register.
func (m MkVarargTable) WithDestReg(dst Register) Instruction {
	m.Dst = dst
	return m
}

// Lookup finds the value associated with the key Index in Table and puts it in
// Dst.
type Lookup struct {
	Dst   Register
	Table Register
	Index Register
}

// DestReg returns the destination register of this instruction.
func (s Lookup) DestReg() Register {
	return s.Dst
}

// WithDestReg returns the same isntruction with a new destination register.
func (s Lookup) WithDestReg(r Register) Instruction {
	s.Dst = r
	return s
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (s Lookup) ProcessInstr(p InstrProcessor) {
	p.ProcessLookupInstr(s)
}

func (s Lookup) AppendReads(rs []Register) []Register  { return append(rs, s.Table, s.Index) }
func (s Lookup) AppendWrites(rs []Register) []Register { return append(rs, s.Dst) }
func (s Lookup) ReplaceRead(from, to Register) Instruction {
	s.Table, s.Index = sub(s.Table, from, to), sub(s.Index, from, to)
	return s
}

func (s Lookup) String() string {
	return fmt.Sprintf("%s := %s[%s]", s.Dst, s.Table, s.Index)
}

// LookupK finds the value associated with the constant key Kidx in Table and
// puts it in Dst.  It is Lookup for a key known at compile time, saving the
// instruction that would load the key into a register.
type LookupK struct {
	Dst   Register
	Table Register
	Kidx  uint // Index of the key in the constant table
}

// DestReg returns the destination register of this instruction.
func (s LookupK) DestReg() Register {
	return s.Dst
}

// WithDestReg returns the same isntruction with a new destination register.
func (s LookupK) WithDestReg(r Register) Instruction {
	s.Dst = r
	return s
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (s LookupK) ProcessInstr(p InstrProcessor) {
	p.ProcessLookupKInstr(s)
}

func (s LookupK) AppendReads(rs []Register) []Register  { return append(rs, s.Table) }
func (s LookupK) AppendWrites(rs []Register) []Register { return append(rs, s.Dst) }
func (s LookupK) ReplaceRead(from, to Register) Instruction {
	s.Table = sub(s.Table, from, to)
	return s
}

func (s LookupK) String() string {
	return fmt.Sprintf("%s := %s[K%d]", s.Dst, s.Table, s.Kidx)
}

// SetIndex associates Index with Src in the table Table.
// If CheckNotDefined is true, a runtime check is performed first: if
// Table[Index] is already non-nil, a "global 'name' already defined" error
// is raised.  This implements Lua 5.5's global redefinition check.
type SetIndex struct {
	Table           Register
	Index           Register
	Src             Register
	CheckNotDefined bool
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (s SetIndex) ProcessInstr(p InstrProcessor) {
	p.ProcessSetIndexInstr(s)
}

func (s SetIndex) AppendReads(rs []Register) []Register  { return append(rs, s.Table, s.Index, s.Src) }
func (s SetIndex) AppendWrites(rs []Register) []Register { return rs }
func (s SetIndex) ReplaceRead(from, to Register) Instruction {
	s.Table, s.Index, s.Src = sub(s.Table, from, to), sub(s.Index, from, to), sub(s.Src, from, to)
	return s
}

func (s SetIndex) String() string {
	return fmt.Sprintf("%s[%s] := %s", s.Table, s.Index, s.Src)
}

// SetIndexK associates the constant key Kidx with Src in the table Table.  It
// is SetIndex for a key known at compile time.
type SetIndexK struct {
	Table Register
	Kidx  uint // Index of the key in the constant table
	Src   Register
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (s SetIndexK) ProcessInstr(p InstrProcessor) {
	p.ProcessSetIndexKInstr(s)
}

func (s SetIndexK) AppendReads(rs []Register) []Register  { return append(rs, s.Table, s.Src) }
func (s SetIndexK) AppendWrites(rs []Register) []Register { return rs }
func (s SetIndexK) ReplaceRead(from, to Register) Instruction {
	s.Table, s.Src = sub(s.Table, from, to), sub(s.Src, from, to)
	return s
}

func (s SetIndexK) String() string {
	return fmt.Sprintf("%s[K%d] := %s", s.Table, s.Kidx, s.Src)
}

// Receive will put the result of pushes in the given registers.
type Receive struct {
	Dst []Register
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (r Receive) ProcessInstr(p InstrProcessor) {
	p.ProcessReceiveInstr(r)
}

func (r Receive) AppendReads(rs []Register) []Register      { return rs }
func (r Receive) AppendWrites(rs []Register) []Register     { return append(rs, r.Dst...) }
func (r Receive) ReplaceRead(from, to Register) Instruction { return r }

func (r Receive) String() string {
	return fmt.Sprintf("recv(%s)", joinRegisters(r.Dst, ", "))
}

// ReceiveEtc will put the result of pushes into the given registers.  Extra
// pushes will be accumulated into the Etc register.
type ReceiveEtc struct {
	Dst []Register
	Etc Register
}

func (r ReceiveEtc) String() string {
	return fmt.Sprintf("recv(%s, ...%s)", joinRegisters(r.Dst, ", "), r.Etc)
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (r ReceiveEtc) ProcessInstr(p InstrProcessor) {
	p.ProcessReceiveEtcInstr(r)
}

func (r ReceiveEtc) AppendReads(rs []Register) []Register { return rs }
func (r ReceiveEtc) AppendWrites(rs []Register) []Register {
	return append(append(rs, r.Dst...), r.Etc)
}
func (r ReceiveEtc) ReplaceRead(from, to Register) Instruction { return r }

// EtcLookup finds the value at index Idx in the Etc register and puts it in
// Dst.
type EtcLookup struct {
	Etc Register
	Dst Register
	Idx int
}

// DestReg returns the destination register of this instruction.
func (l EtcLookup) DestReg() Register {
	return l.Dst
}

// WithDestReg returns the same isntruction with a new destination register.
func (l EtcLookup) WithDestReg(r Register) Instruction {
	l.Dst = r
	return l
}

func (l EtcLookup) String() string {
	return fmt.Sprintf("%s := %s[%d]", l.Dst, l.Etc, l.Idx)
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (l EtcLookup) ProcessInstr(p InstrProcessor) {
	p.ProcessEtcLookupInstr(l)
}

func (l EtcLookup) AppendReads(rs []Register) []Register  { return append(rs, l.Etc) }
func (l EtcLookup) AppendWrites(rs []Register) []Register { return append(rs, l.Dst) }
func (l EtcLookup) ReplaceRead(from, to Register) Instruction {
	l.Etc = sub(l.Etc, from, to)
	return l
}

// FillTable fills Dst (which must contain a table) with the contents of Etc
// (which must be an etc value) starting from the given index.
type FillTable struct {
	Etc Register
	Dst Register
	Idx int
}

func (f FillTable) String() string {
	return fmt.Sprintf("fill %s with %s from %d", f.Dst, f.Etc, f.Idx)
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (f FillTable) ProcessInstr(p InstrProcessor) {
	p.ProcessFillTableInstr(f)
}

func (f FillTable) AppendReads(rs []Register) []Register  { return append(rs, f.Etc, f.Dst) }
func (f FillTable) AppendWrites(rs []Register) []Register { return rs }
func (f FillTable) ReplaceRead(from, to Register) Instruction {
	f.Etc, f.Dst = sub(f.Etc, from, to), sub(f.Dst, from, to)
	return f
}

// TruncateCloseStack truncates the close stack to Height (which should be >=
// 0).  This instruction was introduced to support to-be-closed variables which
// are part of Lua 5.4
type TruncateCloseStack struct {
	Height int
}

func (t TruncateCloseStack) String() string {
	return fmt.Sprintf("trunc close stack to %d", t.Height)
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (t TruncateCloseStack) ProcessInstr(p InstrProcessor) {
	p.ProcessTruncateCloseStackInstr(t)
}

func (t TruncateCloseStack) AppendReads(rs []Register) []Register      { return rs }
func (t TruncateCloseStack) AppendWrites(rs []Register) []Register     { return rs }
func (t TruncateCloseStack) ReplaceRead(from, to Register) Instruction { return t }

// PushCloseStack truncates pushes the value Src to the close stack.  This
// instruction was introduced to support to-be-closed variables which are part
// of Lua 5.4
type PushCloseStack struct {
	Src Register
}

func (i PushCloseStack) String() string {
	return fmt.Sprintf("push %s to close stack", i.Src)
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (i PushCloseStack) ProcessInstr(p InstrProcessor) {
	p.ProcessPushCloseStackInstr(i)
}

func (i PushCloseStack) AppendReads(rs []Register) []Register  { return append(rs, i.Src) }
func (i PushCloseStack) AppendWrites(rs []Register) []Register { return rs }
func (i PushCloseStack) ReplaceRead(from, to Register) Instruction {
	i.Src = sub(i.Src, from, to)
	return i
}

// TakeRegister is not a real instruction.  It is a hint to the next stage that
// the value in this register will need to be used, so not to overwrite it.  A
// ReleaseRegister for the same register should be emitted some time later.
type TakeRegister struct {
	Reg Register
}

func (t TakeRegister) String() string {
	return fmt.Sprintf("take %s", t.Reg)
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (t TakeRegister) ProcessInstr(p InstrProcessor) {
	p.ProcessTakeRegisterInstr(t)
}

func (t TakeRegister) AppendReads(rs []Register) []Register      { return rs }
func (t TakeRegister) AppendWrites(rs []Register) []Register     { return rs }
func (t TakeRegister) ReplaceRead(from, to Register) Instruction { return t }

// ReleaseRegister is not a real instruction.  It is a hint to the next stage
// that the value in this register no longer needs to be used, so can be
// overwritten.  It should be preceded by a TakeRegister for the same register.
type ReleaseRegister struct {
	Reg Register
}

func (r ReleaseRegister) String() string {
	return fmt.Sprintf("release %s", r.Reg)
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (r ReleaseRegister) ProcessInstr(p InstrProcessor) {
	p.ProcessReleaseRegisterInstr(r)
}

func (r ReleaseRegister) AppendReads(rs []Register) []Register      { return rs }
func (r ReleaseRegister) AppendWrites(rs []Register) []Register     { return rs }
func (r ReleaseRegister) ReplaceRead(from, to Register) Instruction { return r }

// DeclareLabel is not a real IR instruction.  It is a placeholder for the
// destination location of a jump label.  Being an instruction makes it easier
// to perform IR code transformations and keep the labels in correct locations.
type DeclareLabel struct {
	Label Label
}

func (l DeclareLabel) String() string {
	return fmt.Sprintf("L%d:", l.Label)
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (l DeclareLabel) ProcessInstr(p InstrProcessor) {
	p.ProcessDeclareLabelInstr(l)
}

func (l DeclareLabel) AppendReads(rs []Register) []Register      { return rs }
func (l DeclareLabel) AppendWrites(rs []Register) []Register     { return rs }
func (l DeclareLabel) ReplaceRead(from, to Register) Instruction { return l }

// JumpIfCmp compares Lsrc and Rsrc with Op (OpEq, OpLt or OpLeq) and jumps
// to Label if the result is true, or false if Not is set.  It is a Combine
// and a JumpIf in one, with no register for the boolean: the AST compiler
// emits it for a comparison used as a condition.
type JumpIfCmp struct {
	Op         ops.Op
	Lsrc, Rsrc Register
	Label      Label
	Not        bool
}

func (j JumpIfCmp) String() string {
	not := ""
	if j.Not {
		not = "not "
	}
	return fmt.Sprintf("if %s%s(%s, %s) jump %s", not, j.Op, j.Lsrc, j.Rsrc, j.Label)
}

// ProcessInstr makes the InstrProcessor process this instruction.
func (j JumpIfCmp) ProcessInstr(p InstrProcessor) {
	p.ProcessJumpIfCmpInstr(j)
}

func (j JumpIfCmp) AppendReads(rs []Register) []Register  { return append(rs, j.Lsrc, j.Rsrc) }
func (j JumpIfCmp) AppendWrites(rs []Register) []Register { return rs }
func (j JumpIfCmp) ReplaceRead(from, to Register) Instruction {
	j.Lsrc, j.Rsrc = sub(j.Lsrc, from, to), sub(j.Rsrc, from, to)
	return j
}

// PrepForLoop prepares a numeric for loop: it checks that Start, Stop and
// Step are numbers, gives them the loop's numeric type, and jumps to Label if
// the loop has no iteration.
type PrepForLoop struct {
	Start, Stop, Step Register
	Label             Label
}

func (i PrepForLoop) String() string {
	return fmt.Sprintf("prepfor %s, %s, %s jump %s", i.Start, i.Stop, i.Step, i.Label)
}

func (i PrepForLoop) ProcessInstr(p InstrProcessor) {
	p.ProcessPrepForLoopInstr(i)
}

func (i PrepForLoop) AppendReads(rs []Register) []Register {
	return append(rs, i.Start, i.Stop, i.Step)
}
func (i PrepForLoop) AppendWrites(rs []Register) []Register {
	return append(rs, i.Start, i.Stop, i.Step)
}
func (i PrepForLoop) ReplaceRead(from, to Register) Instruction {
	i.Start, i.Stop, i.Step = sub(i.Start, from, to), sub(i.Stop, from, to), sub(i.Step, from, to)
	return i
}

// AdvForLoop advances a numeric for loop: Start <- Start + Step, and if the
// loop has another iteration it jumps to Label.
type AdvForLoop struct {
	Start, Stop, Step Register
	Label             Label
}

func (i AdvForLoop) String() string {
	return fmt.Sprintf("advfor %s, %s, %s jump %s", i.Start, i.Stop, i.Step, i.Label)
}

func (i AdvForLoop) ProcessInstr(p InstrProcessor) {
	p.ProcessAdvForLoopInstr(i)
}

func (i AdvForLoop) AppendReads(rs []Register) []Register { return append(rs, i.Start, i.Stop, i.Step) }
func (i AdvForLoop) AppendWrites(rs []Register) []Register {
	return append(rs, i.Start, i.Stop, i.Step)
}
func (i AdvForLoop) ReplaceRead(from, to Register) Instruction {
	i.Start, i.Stop, i.Step = sub(i.Start, from, to), sub(i.Stop, from, to), sub(i.Step, from, to)
	return i
}
