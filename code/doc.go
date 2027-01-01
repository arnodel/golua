/*
Package code defines the bytecode that the golua runtime executes: the
instruction encoding, the constants a compiled function refers to, and the
code units that hold both.

# The machine

A Lua function compiles to a sequence of 32-bit opcodes operating on a frame
of registers.  There are two kinds of registers:

  - registers (r0, r1, ...) hold a Value each;
  - a local that a closure captures lives in a box, a value of its own that
    the closure and the function share.  A register holds the box, and only
    load, store and newbox touch its contents; upval gives a closure the box
    as an upvalue.  When a frame is made it is given the upvalues the
    function uses (Code.EntryLoads: the box, or the contents of one that
    cannot change while the function runs) and a new box for each captured
    local of its own (Code.NewBoxes).

A function declares how many registers it needs (Code.RegCount).  Register
operands are 8 bits wide, so a frame has at most 256.

Register r0 always holds the continuation to return values to.  Calls are
made by building a continuation for the callee (cont / tailcont), pushing the
arguments into it one by one (push / pushetc) and jumping to it (call /
tailcall).  The callee starts with recv / recvetc opcodes that put the pushed
values into its registers.  A return is a call of r0; a tail call reuses the
caller's continuation as the callee's r0 and frees the caller's frame.

A variable number of values (the arguments of a vararg function, the results
of a call) travels as an "etc": a value holding a vector, built by recvetc,
pushed by pushetc, read by etclookup and fill.

# The encoding

Every opcode is one 32-bit word.  The top four bits select the type, and the
bit after them (F) is a flag whose meaning depends on the type.  Register
operands occupy the three low bytes (A, B, C).  Types that do not use B or C
put a literal or an operator there instead.  Bits 26 to 24, once the
registers' kind bits, are reserved where the type does not use them, and
left zero.

	bit:  31 30 29 28 | 27 | 26 25 24 | 23 .. 16 | 15 .. 8 | 7 .. 0
	      type        | F  | reserved |    A     |    B    |   C

Type 1 is the exception: it uses only bit 31 as its prefix and takes bits
30-27 for the operator.  Type 7 makes one field, P, of F and the three
reserved bits.

The field names below (A, B, C, F, X, Y, Z, J, L, M, N, D) are the ones used
in this package's accessor methods (GetA, GetF, GetX ...).

# Type 1: binary operations

	1 XXXX . . . | A | B | C          rA <- rB op rC

X selects the operator (BinOp): the arithmetic operators, the bitwise
operators, the comparisons ==, < and <= (which produce a boolean), and
concatenation.  Metamethods apply as in the language.  A comparison used as
a condition is not computed as a value but is a predicate (Type 7).

# Type 2: table access

	0111 F a b c | A | B | C

	F = Off    rA <- rB[rC]            (__index applies)
	F = On     rB[rC] <- rA            (__newindex applies)

# Type 8: table access by constant key

	0001 F a b 0 | A | B | K (8 bits)

	F = Off    rA <- rB[K]             (__index applies)
	F = On     rB[K] <- rA             (__newindex applies)

K is the index of the key in the constant table.  This is Type 2 for a
constant key, saving the opcode that would load the key into a register; the
compiler emits it for field access (obj.name, obj:method(), globals) when the
constant's index fits in 8 bits, and falls back to Type 2 otherwise.

# Type 3: load a 16-bit literal or a constant

	0110 F a Y Y | A | N (16 bits)

Y selects how N is read (UnOpK16):

	OpInt16     the integer int16(N)
	OpStr2      the 2-byte string whose bytes are N (little-endian)
	OpK         constant number N of the function's constant table
	OpClosureK  a new closure of the function constant number N; its
	            upvalues are then added with upval (Type 4a)

With F = Off the value goes to rA.  With F = On it is pushed into the
continuation held in rA instead.

# Type 4a: unary operations and continuations

	0101 F a b 1 | A | B | Z (8 bits)

Z selects the operation (UnOp) applied to rB, and the result goes to rA
(F = Off) or is pushed into the continuation in rA (F = On):

	OpNeg       -rB
	OpBitNot    ~rB
	OpLen       #rB
	OpTruth     rB as a boolean
	OpNot       not rB
	OpLoad      the contents of the box rB (\"rA <- [rB]\")
	OpId        rB itself; with F = On this is "push rA, rB"
	OpCont      a new continuation for the closure rB, returning to the
	            current frame (its r0 is the current continuation)
	OpTailCont  a new continuation for the closure rB, returning where the
	            current frame returns to (its r0 is the current r0)

Three operations under this type do not follow the "result to rA" pattern:

	OpEtcId      push all the values of the etc rB into the continuation
	             rA ("pushetc rA, rB"; F is On)
	OpStore      put rB into the box rA ("[rA] <- rB")
	OpUpvalue    add the box rB to the upvalues of the closure rA ("upval")
	OpCheckNotDefined  raise an error if rA[rB] is not nil (the Lua 5.5
	             "global x = v" redefinition check)

and OpMkVarargTable makes a table sharing the vector of the etc rB (the Lua
5.5 vararg table), stores it in rA and replaces rB with it.

# Type 4b: load a small constant

	0101 F a 0 0 | A | L (8 bits) | Z (8 bits)

Z selects the constant (UnOpK), L is its payload where there is one; the
value goes to rA (F = Off) or is pushed into the continuation in rA (F = On):

	OpNil       nil
	OpBool      the boolean L != 0
	OpStr0      ""
	OpStr1      the 1-byte string L
	OpTable     a new empty table, with capacity for the number of values in
	            the high four bits of L and of fields in the low four
	            (what the constructor is about to give it)
	OpCC        the current continuation (the frame itself)
	OpNewBox    a new box holding nil, which is how a loop gives each
	            iteration its own variable for closures to capture

# Type 5: jumps, calls and the close stack

	0100 F a J J | A | D (16 bits)

J selects the operation (JumpOp):

	OpJump      pc <- pc + D (D is a signed offset from the jump itself)
	OpJumpIf    jump if rA is truthy (F = On) or falsy (F = Off)
	OpCall      rA holds a continuation (r0, the caller's, or one made by
	            OpCont) or the value to call, whose frame the call makes;
	            push the D registers listed in the operand words that
	            follow (see below) into it, then transfer control to it;
	            F = On makes it a tail call, which releases the current
	            frame.  "call r0" is a return.
	OpClStack   F = On: "clpush rA", push rA onto the close stack (a value
	            with a __close metamethod, or nil/false); F = Off: "cltrunc
	            D", truncate the close stack to height D, calling __close
	            on the values removed.  These implement to-be-closed
	            variables.

For OpJump the register is unused.

A call with D > 0 arguments is followed by ceil(D/3) operand words.  They
are not opcodes: each lists up to three registers in the positions of A, B
and C, with their kind bits, and zero in the top two bits:

	00 x y z a b c | A | B | C

The call pushes the D registers in order and execution resumes after the
operand words.  Arguments that were pushed one by one before the call (an
etc, for instance) come first.  The flags x, y and z mark a register as a
temporary that nothing reads after the call: the call sets it to nil once it
is pushed, so that the value can be collected as soon as the callee lets go
of it.  No jump may land inside an operand word; the verifier checks it.

# Type 6: etc vectors

	0011 F a b 0 | A | B | M (8 bits)
	0011 F a b 1 | A | B | C          M is the integer in rC

	F = Off    rA <- etclookup(rB, M)   the M-th value (from 0) of the etc
	                                    rB, nil if there is none
	F = On     fill rA, M, rB           rA[M+i] <- i-th value of the etc rB,
	                                    for every i

The compiler uses rC for a table constructor with so many items before the
last that M doesn't fit in 8 bits.  Only fill can use it.

# Type 7: opcodes that decide a jump

	0010 P P P P | A | B | C

P selects the operation (JumpDecider).  Each is followed by a jump opcode
(Type 5, OpJump), which it executes itself or steps over:

	OpPrepFor   prepfor A, B, C: prepare a numeric for loop over the
	            variable A with limit B and step C: check the three values
	            are numbers, give A and C the same numeric type and, for an
	            integer loop, make B an integer too.  The jump is taken
	            when the loop has no iteration.
	OpAdvFor    advfor A, B, C: A <- A + C, unless the new value has passed
	            B or the addition wrapped around.  The jump is taken when
	            the loop has another iteration.
	OpIfEq      if rB == rC
	OpIfLt      if rB < rC        the predicates: the jump is taken when the
	OpIfLeq     if rB <= rC       comparison holds, or with A = 1 when it
	            doesn't ("if not rB < rC").  No register receives a value.

A loop is laid out as

	prepfor A, B, C
	jump END
	BODY: ...
	advfor A, B, C
	jump BODY
	END: ...

so that the end of an iteration costs one dispatch, not two.  The compiler
emits a predicate for a comparison used as a condition, so that "if a < b
then" costs one dispatch and no register for the boolean; a comparison
whose value is needed is a Type 1 operation.  The jump is an ordinary
opcode and the verifier requires it; landing on it from elsewhere would
simply run it, but nothing does.

The five operations are one field rather than a flag and a code, so that
the run loop dispatches them with one switch and the comparisons that
produce a value (Type 1) carry nothing for the predicates.

# Type 0: receiving arguments

	0000 F a 0 0 | A | 0 | 0

	F = Off    recv rA        the next value pushed goes to rA
	F = On     recvetc rA     all the remaining pushed values go to rA as an
	                          etc

These are the first opcodes of a function.  Pushing into a continuation
writes directly into the register named by the recv opcode at its program
counter; when the continuation is called, any recv opcodes that have not
received a value set their register to nil (or to an empty etc).

# Constants and code units

A Unit is a compiled chunk: one vector of opcodes, one of source lines, one
of constants.  A function is a Code constant giving its range of opcodes in
the unit and its register counts; its constant table is the unit's.  The
other constants are the Int, Float, String, Bool and NilType values that
Type 3 OpK refers to.

# Unused encodings

UnOpK declares OpInt, OpFloat and OpStrN, meant to carry a larger constant in
the following words; nothing emits or executes them.  OpCC is executed but
not emitted.  The compiler can emit OpStr0, OpStr1 and OpStr2 but currently
does not (see LoadShortString), as constant strings loaded through the
constant table proved faster.
*/
package code
