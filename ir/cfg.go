package ir

import (
	"fmt"
	"iter"
	"math/bits"
	"slices"
)

// Graph is the control-flow graph of a function's instructions: which code
// can run after which.  See notes/control-flow-graph.md.
//
// The instructions are cut into blocks, runs entered only at their first
// instruction and left only after their last.  A block starts at a label
// (consecutive labels share a block) or after an instruction that ends one,
// and ends after a Jump, a JumpIf, a JumpIfCmp, a for loop instruction or a
// tail Call, or just before a label.
// The blocks are the nodes of a directed graph whose edges are the jumps and
// the fall-throughs from one block to the next; a loop is a cycle in it.
//
// A non-tail Call is not an edge: with continuations, the code resumes at
// the next instruction.  Neither is an error, which leaves the whole
// function, nor TruncateCloseStack, whose __close handlers come back.  A
// tail Call leaves the function, and so does falling off the end.
//
// Two examples.  First a while loop as the compiler lays it out, with the
// test after the body and the loop entered by jumping to the test:
//
//	b0: jump L2             b0 → b2
//	b1: L1: body            b1 → b2
//	b2: L2: if c jump L1    b2 → b1, b3
//	b3: after
//
// Order is b0 b2 b3 b1: execution reaches the test before the body.  Every
// edge goes forward in it except b1 → b2, the jump back that closes the
// loop.  b2 dominates b1, since the body is only entered from the test, but
// b1 does not dominate b2 although it comes first in the code: the first
// time round, b0 jumped straight to b2.  The one loop is {b1, b2}, entered
// at b2 and exiting to b3.  Code meant to run once before the loop belongs
// in b0, which dominates both.
//
// Then a loop that goto enters at two places, schematically:
//
//	if c then goto b end
//	::a:: x = x + 1
//	::b:: x = x + 10
//	if x < 50 then goto a end
//
//	b0: if c jump L1                     b0 → b1, b2
//	b1: L0: x = x + 1                    b1 → b2
//	b2: L1: x = x + 10; if x < 50 jump L0    b2 → b1, b3
//	b3: after
//
// Order is b0 b1 b2 b3, with b2 → b1 the edge that closes the cycle.  The
// loop is {b1, b2}, entered at both b1 (falling in) and b2 (the goto), so
// neither dominates the other: b0 is the immediate dominator of both.  No
// single block of the loop runs before all the others, which is why loops
// are found as strongly connected components rather than from a header.
type Graph struct {
	// Blocks holds the blocks in the order of the code.  Block 0 is the
	// entry.
	Blocks []Block

	// Order is a linearisation of the blocks that can run: every edge goes
	// from an earlier block to a later one, except the edges that close
	// cycles.  It is the reverse postorder of a depth-first walk from the
	// entry: a block is written down once everything it leads to has been
	// visited, and the list is reversed.  An edge met on the way to a block
	// the walk is still inside is one that closes a cycle; those are the
	// only ones that go backwards.  Blocks that cannot run are absent.  A
	// block's dominators all come before it.
	Order []int

	// Idom holds, once FindDominators has run, each block's immediate
	// dominator: the last block that every path from the entry to it goes
	// through.  The entry is its own; an unreachable block has -1.
	// Following Idom from any reachable block leads to the entry, so the
	// immediate dominators form a tree, which Dominates walks.
	Idom []int

	// Loops holds the loops, once FindLoops has run, each before the loops
	// nested in it.
	Loops []Loop

	// rank is the inverse of Order: rank[b] is the position of block b in
	// Order, or -1 if the block cannot run.  It answers "which of these two
	// blocks comes first" without searching Order.
	rank []int

	labels map[Label]int // the block each label starts
}

// Block is a run of instructions, Instructions[Start:End].
type Block struct {
	Start, End   int
	Succs, Preds []int // block indices, increasing, without repeats
	Loop         int   // innermost loop containing the block, or -1 (see FindLoops)
}

// Loop is a set of blocks where each can reach all the others: a strongly
// connected component of the graph, or of a loop with the jumps back to its
// entries removed for a nested loop.  Unlike the "natural loops" of a single
// header, this handles a loop that goto enters at two places.
type Loop struct {
	Blocks  []int // in increasing order
	Entries []int // blocks of the loop entered from outside it (or the function's entry)
	Exits   []int // blocks outside the loop with a predecessor in it
	Parent  int   // the loop this one is nested in, or -1
}

// NewGraph builds the control-flow graph of instrs: its blocks and their
// order.  Dominators and loops take longer to work out and most passes don't
// need them, so they have to be asked for.
func NewGraph(instrs []Instruction) *Graph {
	g := &Graph{}
	g.cutBlocks(instrs)
	g.orderBlocks()
	return g
}

// Reachable reports whether block b can run.
func (g *Graph) Reachable(b int) bool {
	return g.rank[b] >= 0
}

// LabelBlock returns the block that starts at lbl, or -1 if no block does.
func (g *Graph) LabelBlock(lbl Label) int {
	if b, ok := g.labels[lbl]; ok {
		return b
	}
	return -1
}

// Dominates reports whether every path from the entry to block b goes
// through block a.  A block dominates itself.  Nothing dominates an
// unreachable block.  FindDominators must have run.
func (g *Graph) Dominates(a, b int) bool {
	if !g.Reachable(a) || !g.Reachable(b) {
		return false
	}
	for b != a && b != 0 {
		b = g.Idom[b]
	}
	return b == a
}

func (g *Graph) cutBlocks(instrs []Instruction) {
	// At most one block starts at each label, and one after each jump.
	labels, cuts := 0, 1
	for _, instr := range instrs {
		if isLabel(instr) {
			labels++
		} else if _, jumps, next := controlFlow(instr); jumps || !next {
			cuts++
		}
	}
	g.labels = make(map[Label]int, labels)
	g.Blocks = make([]Block, 0, labels+cuts)
	start := 0
	cut := func(end int) {
		if end > start {
			g.Blocks = append(g.Blocks, Block{Start: start, End: end, Loop: -1})
			start = end
		}
	}
	for i, instr := range instrs {
		switch x := instr.(type) {
		case DeclareLabel:
			if i > 0 && !isLabel(instrs[i-1]) {
				cut(i)
			}
			g.labels[x.Label] = len(g.Blocks)
		default:
			if _, jumps, next := controlFlow(instr); jumps || !next {
				cut(i + 1)
			}
		}
	}
	cut(len(instrs))
	if len(g.Blocks) == 0 {
		g.Blocks = []Block{{Loop: -1}}
	}

	target := func(lbl Label) int {
		b := g.LabelBlock(lbl)
		if b < 0 {
			panic(fmt.Sprintf("jump to undeclared label %s", lbl))
		}
		return b
	}
	// A block has at most two successors, so all of them fit in one slice, and
	// so do all the predecessors.
	edges := make([]int, 0, 4*len(g.Blocks))
	npreds := make([]int, len(g.Blocks))
	for b := range g.Blocks {
		blk := &g.Blocks[b]
		first := len(edges)
		fallsThrough := true
		if blk.End > blk.Start {
			lbl, jumps, next := controlFlow(instrs[blk.End-1])
			if jumps {
				edges = append(edges, target(lbl))
			}
			fallsThrough = next
		}
		if fallsThrough && b+1 < len(g.Blocks) && !slices.Contains(edges[first:], b+1) {
			edges = append(edges, b+1)
		}
		blk.Succs = edges[first:len(edges):len(edges)]
		slices.Sort(blk.Succs)
		for _, s := range blk.Succs {
			npreds[s]++
		}
	}
	for b, n := range npreds {
		first := len(edges)
		edges = edges[:first+n]
		g.Blocks[b].Preds = edges[first:first:len(edges)]
	}
	for b, blk := range g.Blocks {
		for _, s := range blk.Succs {
			g.Blocks[s].Preds = append(g.Blocks[s].Preds, b)
		}
	}
}

// controlFlow says where execution can go after instr: to lbl if jumps is
// true, and to the next instruction if next is true.  A Jump only jumps; a
// JumpIf, a JumpIfCmp and the for loop instructions do both; a tail Call does
// neither: it leaves the function.  Every other instruction goes to the next
// one.
func controlFlow(instr Instruction) (lbl Label, jumps, next bool) {
	switch x := instr.(type) {
	case Jump:
		return x.Label, true, false
	case JumpIf:
		return x.Label, true, true
	case JumpIfCmp:
		return x.Label, true, true
	case PrepForLoop:
		return x.Label, true, true
	case AdvForLoop:
		return x.Label, true, true
	case Call:
		return 0, false, !x.Tail
	}
	return 0, false, true
}

func isLabel(instr Instruction) bool {
	_, ok := instr.(DeclareLabel)
	return ok
}

func (g *Graph) orderBlocks() {
	g.rank = make([]int, len(g.Blocks))
	for i := range g.rank {
		g.rank[i] = -1
	}
	visited := make([]bool, len(g.Blocks))
	var post []int
	var visit func(b int)
	visit = func(b int) {
		visited[b] = true
		for _, s := range g.Blocks[b].Succs {
			if !visited[s] {
				visit(s)
			}
		}
		post = append(post, b)
	}
	visit(0)
	for i := len(post) - 1; i >= 0; i-- {
		g.rank[post[i]] = len(g.Order)
		g.Order = append(g.Order, post[i])
	}
}

// FindDominators works out Idom.
//
// No pass uses dominators for the moment.  They would be useful to one that
// reuses work already done: what a block computes has been computed whenever a
// block it dominates runs, so the second block need not compute it again, as
// long as no register involved is written in between.  In the same way,
// something that several blocks compute can be computed once, in the nearest
// block that dominates them all.
//
// It uses the iterative algorithm of Cooper, Harvey and Kennedy ("A Simple,
// Fast Dominance Algorithm"): a block's immediate dominator is where the
// dominator chains of its predecessors meet, repeated in reverse postorder
// until nothing changes.
func (g *Graph) FindDominators() {
	g.Idom = make([]int, len(g.Blocks))
	for i := range g.Idom {
		g.Idom[i] = -1
	}
	g.Idom[0] = 0
	meet := func(a, b int) int {
		for a != b {
			for g.rank[a] > g.rank[b] {
				a = g.Idom[a]
			}
			for g.rank[b] > g.rank[a] {
				b = g.Idom[b]
			}
		}
		return a
	}
	for changed := true; changed; {
		changed = false
		for _, b := range g.Order[1:] {
			idom := -1
			for _, p := range g.Blocks[b].Preds {
				switch {
				case g.Idom[p] < 0:
				case idom < 0:
					idom = p
				default:
					idom = meet(p, idom)
				}
			}
			if idom != g.Idom[b] {
				g.Idom[b] = idom
				changed = true
			}
		}
	}
}

// FindLoops works out Loops, and which one each block is in.
func (g *Graph) FindLoops() {
	if !g.hasCycle() {
		return
	}
	g.findLoops(slices.Sorted(slices.Values(g.Order)), -1, map[[2]int]bool{}, newComponentFinder(len(g.Blocks)))
}

// hasCycle reports whether some edge doesn't go forward in Order.  Without one
// there are no loops.
func (g *Graph) hasCycle() bool {
	for _, b := range g.Order {
		for _, s := range g.Blocks[b].Succs {
			if g.rank[s] <= g.rank[b] {
				return true
			}
		}
	}
	return false
}

// findLoops finds the loops among blocks (in increasing order), which are those
// of loop parent, ignoring the edges in removed.  Each loop is a strongly
// connected component; the loops nested in it are the components of its
// blocks once the edges back to its entries are removed.
func (g *Graph) findLoops(blocks []int, parent int, removed map[[2]int]bool, cf *componentFinder) {
	// None of the blocks has been found to be in a nested loop yet, so Loop says
	// which blocks are among them.
	succs := func(b int, yield func(int)) {
		for _, s := range g.Blocks[b].Succs {
			if g.Blocks[s].Loop == parent && !removed[[2]int{b, s}] {
				yield(s)
			}
		}
	}
	for _, scc := range cf.components(blocks, succs) {
		if b := scc[0]; len(scc) == 1 && (!slices.Contains(g.Blocks[b].Succs, b) || removed[[2]int{b, b}]) {
			continue
		}
		slices.Sort(scc)
		idx := len(g.Loops)
		l := Loop{Blocks: scc, Parent: parent}
		for _, b := range scc {
			g.Blocks[b].Loop = idx
		}
		for _, b := range scc {
			outside := b == 0
			for _, p := range g.Blocks[b].Preds {
				outside = outside || g.Reachable(p) && g.Blocks[p].Loop != idx
			}
			if outside {
				l.Entries = append(l.Entries, b)
			}
			for _, s := range g.Blocks[b].Succs {
				if g.Blocks[s].Loop != idx {
					l.Exits = append(l.Exits, s)
				}
			}
		}
		slices.Sort(l.Exits)
		l.Exits = slices.Compact(l.Exits)
		g.Loops = append(g.Loops, l)
		for _, b := range scc {
			for _, e := range l.Entries {
				if slices.Contains(g.Blocks[b].Succs, e) {
					removed[[2]int{b, e}] = true
				}
			}
		}
		g.findLoops(scc, idx, removed, cf)
	}
}

// A componentFinder finds strongly connected components, using Tarjan's
// algorithm.  It keeps its working storage from one search to the next: the
// loops of a function are many searches, each of a few of its blocks.
type componentFinder struct {
	index   []int // order in which each node was visited, or -1
	low     []int
	onStack []bool
}

// newComponentFinder returns a componentFinder for nodes below n.
func newComponentFinder(n int) *componentFinder {
	return &componentFinder{index: make([]int, n), low: make([]int, n), onStack: make([]bool, n)}
}

// components returns the strongly connected components of the graph on nodes,
// where succs calls yield with each node that follows b, all of them in nodes.
func (cf *componentFinder) components(nodes []int, succs func(b int, yield func(int))) [][]int {
	index, low, onStack := cf.index, cf.low, cf.onStack
	for _, v := range nodes {
		index[v] = -1
	}
	visited := 0
	var stack []int
	var sccs [][]int
	var visit func(v int)
	visit = func(v int) {
		index[v] = visited
		low[v] = visited
		visited++
		stack = append(stack, v)
		onStack[v] = true
		succs(v, func(w int) {
			if index[w] < 0 {
				visit(w)
				low[v] = min(low[v], low[w])
			} else if onStack[w] {
				low[v] = min(low[v], index[w])
			}
		})
		if low[v] == index[v] {
			i := len(stack) - 1
			for stack[i] != v {
				i--
			}
			for _, w := range stack[i:] {
				onStack[w] = false
			}
			sccs = append(sccs, slices.Clone(stack[i:]))
			stack = stack[:i]
		}
	}
	for _, v := range nodes {
		if index[v] < 0 {
			visit(v)
		}
	}
	return sccs
}

// RegSet is a set of registers.
type RegSet []uint64

// NewRegSet returns an empty set for registers below n.
func NewRegSet(n int) RegSet {
	return make(RegSet, (n+63)/64)
}

// newRegSets returns count empty sets for registers below n.
func newRegSets(count, n int) []RegSet {
	size := (n + 63) / 64
	words := make([]uint64, count*size)
	sets := make([]RegSet, count)
	for i := range sets {
		sets[i] = words[i*size : (i+1)*size : (i+1)*size]
	}
	return sets
}

// Has reports whether r is in the set.
func (s RegSet) Has(r Register) bool {
	return s[r/64]&(1<<(r%64)) != 0
}

// Add puts r in the set.
func (s RegSet) Add(r Register) {
	s[r/64] |= 1 << (r % 64)
}

// Remove takes r out of the set.
func (s RegSet) Remove(r Register) {
	s[r/64] &^= 1 << (r % 64)
}

// Len returns the number of registers in the set.
func (s RegSet) Len() int {
	n := 0
	for _, w := range s {
		n += bits.OnesCount64(w)
	}
	return n
}

// All goes through the registers in the set, in increasing order.
func (s RegSet) All() iter.Seq[Register] {
	return func(yield func(Register) bool) {
		for i, w := range s {
			for ; w != 0; w &= w - 1 {
				if !yield(Register(i*64 + bits.TrailingZeros64(w))) {
					return
				}
			}
		}
	}
}

// Liveness says which registers are live when each block of a graph starts and
// when it ends: their value may still be read.
type Liveness struct {
	// regs are the registers live at the start of some block.  Most registers
	// are temporaries, written and read in one block and never live between
	// blocks, so sets of all the registers would be mostly empty: a function
	// with thousands of blocks has thousands of registers too.
	regs    []Register
	in, out []RegSet // by block; the elements are positions in regs
}

// In goes through the registers that are live when block b starts.
func (l *Liveness) In(b int) iter.Seq[Register] { return l.all(l.in[b]) }

// Out goes through the registers that are live when block b ends.
func (l *Liveness) Out(b int) iter.Seq[Register] { return l.all(l.out[b]) }

func (l *Liveness) all(s RegSet) iter.Seq[Register] {
	return func(yield func(Register) bool) {
		for k := range s.All() {
			if !yield(l.regs[k]) {
				return
			}
		}
	}
}

// Liveness works out the liveness of regs in g, the graph of instrs.
//
// A cell register holds a reference to its cell, and writing it stores into
// the cell, so for a cell a write needs the register as a read does.  Only
// ClearReg or NewBox, which puts a fresh cell in the register, ends what it
// held.
func (g *Graph) Liveness(instrs []Instruction, regs []RegData) *Liveness {
	// scan calls needs with each register that block b needs from before it,
	// maybe more than once, and sets with each register it sets.
	var reads, writes []Register
	setIn := make([]int, len(regs)) // 1 + the last block found to set the register
	scan := func(b int, needs, sets func(Register)) {
		need := func(r Register) {
			if setIn[r] != b+1 {
				needs(r)
			}
		}
		for _, instr := range instrs[g.Blocks[b].Start:g.Blocks[b].End] {
			reads, writes = instr.AppendReads(reads[:0]), instr.AppendWrites(writes[:0])
			for _, r := range reads {
				need(r)
			}
			_, clear := instr.(ClearReg)
			_, newBox := instr.(NewBox)
			for _, r := range writes {
				if regs[r].IsCell && !clear && !newBox {
					need(r)
				} else {
					setIn[r] = b + 1
					sets(r)
				}
			}
		}
	}

	// A register that no block needs from before it is not live between blocks.
	l := &Liveness{}
	number := make([]int, len(regs)) // 1 + the position of the register in l.regs, or 0
	for b := range g.Blocks {
		scan(b, func(r Register) {
			if number[r] == 0 {
				l.regs = append(l.regs, r)
				number[r] = len(l.regs)
			}
		}, func(Register) {})
	}
	clear(setIn)

	use, def := newRegSets(len(g.Blocks), len(l.regs)), newRegSets(len(g.Blocks), len(l.regs))
	for b := range g.Blocks {
		scan(b, func(r Register) {
			use[b].Add(Register(number[r] - 1))
		}, func(r Register) {
			if number[r] > 0 {
				def[b].Add(Register(number[r] - 1))
			}
		})
	}
	l.in, l.out = newRegSets(len(g.Blocks), len(l.regs)), newRegSets(len(g.Blocks), len(l.regs))
	// Backwards: a block's live-out is what its successors need, its live-in
	// what it reads before writing, plus its live-out less what it writes.
	for changed := true; changed; {
		changed = false
		for b := len(g.Blocks) - 1; b >= 0; b-- {
			out := l.out[b]
			for _, s := range g.Blocks[b].Succs {
				for i, w := range l.in[s] {
					out[i] |= w
				}
			}
			for i := range l.in[b] {
				w := use[b][i] | out[i]&^def[b][i]
				if w != l.in[b][i] {
					l.in[b][i] = w
					changed = true
				}
			}
		}
	}
	return l
}
