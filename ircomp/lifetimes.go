package ircomp

import (
	"math"
	"slices"

	"github.com/arnodel/golua/ir"
)

// computeLifetimes gives the code generator the lifetime of every register of
// a function, as TakeRegister and ReleaseRegister instructions placed from
// liveness: the generator gives a register a slot in the frame only between
// its take and its release.  Lifetimes are the generator's business, so any
// markers already in the code are discarded.  Passes over the IR can
// therefore read a register later than before, or make a value live longer,
// without caring for them.
//
// A register's lifetime is a range of instructions, in the order of the
// code: from the first instruction that mentions it to the last, widened to
// every block it is live into or out of.  A value that is live where a loop
// jumps back is live over the whole loop, so its register stays taken from
// before the loop's first block to after its last, whatever the order of the
// jumps.  A register that is written but never read still needs its slot at
// the write.  A register read on some path before any write is live from the
// entry.
//
// An instruction reads its operands before it writes its destination, so a
// register read for the last time by an instruction is released before it,
// and the destination can take its slot: "r2 <- r1 == r2".  A register that
// is live when a block starts holds a value already, so it is taken before
// the block's first instruction releases anything.  In terms of positions, a
// read at instruction i is at 2i, a write at 2i+1, and a register is taken
// over the positions from its first to its last.
//
// Register 0 holds the caller's continuation: the frame puts it there before
// the function starts, and a tail call or tail continuation (Call or MkCont
// with Tail) reads it from the frame without naming it, so it is taken over
// the whole function,
// and first, which gives it slot 0.  Registers that receive upvalues are
// taken by ProcessCode before anything else and left alone here.
//
// It also returns how many times it looked at a register, which must grow in
// step with the code: a long table constructor has several registers for each
// entry (see TestLifetimesWork).
func computeLifetimes(c ir.Code) (_ ir.Code, looks int) {
	instrs, lines := c.Instructions, c.Lines
	if slices.ContainsFunc(instrs, isLifetimeMarker) {
		instrs, lines = nil, nil
		for i, instr := range c.Instructions {
			if !isLifetimeMarker(instr) {
				instrs = append(instrs, instr)
				lines = append(lines, c.Lines[i])
			}
		}
	}

	// first and last are positions: 2i for a read by instruction i, 2i+1
	// for a write, 2·Start for a value live into a block, 2·End-1 for one
	// live out of it.
	n := len(c.Registers)
	first := make([]int, n)
	last := make([]int, n)
	for r := range first {
		first[r], last[r] = math.MaxInt, -1
	}
	at := func(r ir.Register, pos int) {
		looks++
		first[r] = min(first[r], pos)
		last[r] = max(last[r], pos)
	}
	var reads, writes []ir.Register
	for i, instr := range instrs {
		reads, writes = instr.AppendReads(reads[:0]), instr.AppendWrites(writes[:0])
		for _, r := range reads {
			at(r, 2*i)
		}
		if m, ok := instr.(ir.MkClosure); ok {
			// The closure is made, then given its upvalues: the boxes are
			// read after the destination is written, so they are live at
			// the write too and cannot share its slot.
			for _, r := range m.Upvalues {
				at(r, 2*i+1)
			}
		}
		for _, r := range writes {
			at(r, 2*i+1)
		}
	}
	g := ir.NewGraph(instrs)
	live := g.Liveness(instrs, c.Registers)
	for b, blk := range g.Blocks {
		for r := range live.In(b) {
			at(r, 2*blk.Start)
		}
		for r := range live.Out(b) {
			at(r, 2*blk.End-1)
		}
	}
	first[0], last[0] = 0, 2*len(instrs)-1
	for _, r := range c.UpvalueDests {
		last[r] = -1
	}

	// The positions are gone through in order below, so the registers are put
	// in the order they are taken and released, rather than all looked at for
	// each instruction.
	used := make([]ir.Register, 0, n)
	for r := range first {
		if first[r] <= last[r] {
			used = append(used, ir.Register(r))
		}
	}
	toTake := sortByPos(used, first, 2*len(instrs))
	toRelease := sortByPos(used, last, 2*len(instrs))

	size := len(instrs) + len(toTake) + len(toRelease)
	out := make([]ir.Instruction, 0, size)
	outLines := make([]int, 0, size)
	emit := func(instr ir.Instruction, line int) {
		out = append(out, instr)
		outLines = append(outLines, line)
	}
	takes := func(pos int) {
		for ; len(toTake) > 0 && first[toTake[0]] == pos; toTake = toTake[1:] {
			looks++
			emit(ir.TakeRegister{Reg: toTake[0]}, 0)
		}
	}
	releases := func(pos int) {
		for ; len(toRelease) > 0 && last[toRelease[0]] == pos; toRelease = toRelease[1:] {
			looks++
			emit(ir.ReleaseRegister{Reg: toRelease[0]}, 0)
		}
	}
	for i, instr := range instrs {
		takes(2 * i)    // live into the block, or read first
		releases(2 * i) // read for the last time
		takes(2*i + 1)  // written first
		emit(instr, lines[i])
		releases(2*i + 1) // written for the last time, or live out
	}
	c.Instructions = out
	c.Lines = outLines
	return c, looks
}

func isLifetimeMarker(instr ir.Instruction) bool {
	switch instr.(type) {
	case ir.TakeRegister, ir.ReleaseRegister:
		return true
	}
	return false
}

// sortByPos returns regs in the order of their positions pos, which are below
// end.  Registers at the same position stay in the order they are in.
func sortByPos(regs []ir.Register, pos []int, end int) []ir.Register {
	next := make([]int32, end+1) // where the next register at each position goes
	for _, r := range regs {
		next[pos[r]+1]++
	}
	for p := range end {
		next[p+1] += next[p]
	}
	sorted := make([]ir.Register, len(regs))
	for _, r := range regs {
		sorted[next[pos[r]]] = r
		next[pos[r]]++
	}
	return sorted
}
