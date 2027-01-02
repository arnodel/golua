package runtime

import (
	"iter"
	"unsafe"

	"github.com/arnodel/golua/runtime/internal/luagc"
)

// Table implements a Lua table.
type Table struct {
	// This is where the implementation details are.
	*mixedTable

	meta *Table
}

// NewTable returns a new Table without memory accounting. Use the method
// (*Runtime).NewTable for tables created within a quota context.
func NewTable() *Table {
	return &Table{mixedTable: &mixedTable{}}
}

// NewTable returns an empty table, charging its header to the current context.
func (r *Runtime) NewTable() *Table {
	r.RequireMem(TableHeaderSize)
	return NewTable()
}

// NewTableWithCapacity returns an empty table with room for nvalues values
// in its array part and nfields fields in its hash part, charging the table
// and that room to the current context.  A table about to be given a known
// number of values or fields is best made this way: it does not grow as it
// gets them.  A table constructor's is: the compiler counts what the
// constructor lists.
func (r *Runtime) NewTableWithCapacity(nvalues, nfields int) *Table {
	t := NewTableWithCapacity(nvalues, nfields)
	r.RequireMem(TableHeaderSize + t.storage().allocatedSince(tableStorage{}))
	return t
}

// NewTableFromSlice creates a table whose array part references the given slice.
// The slice is NOT copied - modifications to the table affect the underlying slice.
func NewTableFromSlice(values []Value) *Table {
	// The length of the array part is the index of its last value that isn't
	// nil.
	n := len(values)
	for n > 0 && values[n-1].IsNil() {
		n--
	}
	return &Table{
		mixedTable: &mixedTable{
			array: &array{
				values: values,
				len:    uintptr(n),
			},
		},
	}
}

// NewTableWithCapacity creates a table with preallocated capacity.
// This is used for table.create (Lua 5.5) to avoid repeated reallocations.
// nseq: capacity hint for array part (sequence elements)
// nrec: capacity hint for hash part (record/key-value pairs)
func NewTableWithCapacity(nseq, nrec int) *Table {
	return &Table{
		mixedTable: newMixedTableWithCapacity(nseq, nrec),
	}
}

// Metatable returns the table's metatable.
func (t *Table) Metatable() *Table {
	return t.meta
}

// SetMetatable sets the table's metatable.
func (t *Table) SetMetatable(m *Table) {
	t.meta = m
}

// metaField returns t's metamethod id, nil if absent.  t is a metatable, and
// most metamethods are absent from most metatables (every store of a new
// key into a table with a metatable asks for __newindex), so t remembers
// the ones it lacks, in a word of its hash part that any new key clears.
func (t *Table) metaField(id metaID) Value {
	h := t.hashTable
	if h == nil || h.metaAbsent&(1<<id) != 0 {
		return NilValue
	}
	v := h.findString(metaNames[id])
	if v.IsNil() {
		h.metaAbsent |= 1 << id
	}
	return v
}

var _ luagc.Value = (*Table)(nil)

func (t *Table) Key() luagc.Key {
	return unsafe.Pointer(t.mixedTable)
}

func (t *Table) Clone() luagc.Value {
	clone := new(Table)
	*clone = *t
	return clone
}

// Get returns t[k].
func (t *Table) Get(k Value) Value {
	return t.get(k)
}

// arraySlot is the fast path of the index and setindex opcodes: when coll
// is a table and k an integer within its array part, it returns a pointer to
// the slot for coll[k], else nil.  It is small enough to inline into the run
// loop, which falls back to Index or SetIndex when it returns nil.
func arraySlot(coll, k Value) *Value {
	tbl, ok := coll.TryTable()
	if !ok || tbl.array == nil {
		return nil
	}
	i, ok := k.TryInt()
	if !ok || uint64(i-1) >= uint64(len(tbl.array.values)) {
		return nil
	}
	return &tbl.array.values[i-1]
}

// getString returns t[k] for a key known to be a string: a string is never
// in the array part, and the key comparison needs no call.
func (t *Table) getString(k Value) Value {
	return t.hashTable.findString(k)
}

// resetString implements t[k] = v only if t[k] was already non-nil, for a key
// known to be a string.
func (t *Table) resetString(k, v Value) (wasSet bool) {
	if v.IsNil() {
		return t.mixedTable.remove(k)
	}
	return t.hashTable.resetString(k, v)
}

// setInArrayRoom implements t[k] = v for a key that has no value in t, when
// that needs nothing but a store: v is not nil, k is an integer that the
// array part has room for, and t has no "__newindex" metamethod to be asked
// first.  It reports whether it did.  This is what most appends are, the
// array part growing by doubling.
func (t *Table) setInArrayRoom(k, v Value) bool {
	if v.IsNil() || t.meta != nil && !t.meta.metaField(metaNewindex).IsNil() {
		return false
	}
	i, ok := ToIntNoString(k)
	return ok && t.array.setValue(i, v)
}

// Set implements t[k] = v (doesn't check if k is nil). It returns the number
// of bytes the table allocated to store v: zero when v fits in storage the
// table already has, the size of the new storage when the table had to grow.
func (t *Table) Set(k, v Value) uint64 {
	if v.IsNil() {
		t.mixedTable.remove(k)
		return 0
	}
	before := t.mixedTable.storage()
	t.mixedTable.insert(k, v)
	return t.mixedTable.storage().allocatedSince(before)
}

// TableHeaderSize is the memory a new empty table takes.
const TableHeaderSize = uint64(unsafe.Sizeof(Table{}) + unsafe.Sizeof(mixedTable{}))

// Reset implements t[k] = v only if t[k] was already non-nil.
func (t *Table) Reset(k, v Value) (wasSet bool) {
	if v.IsNil() {
		return t.mixedTable.remove(k)
	}
	return t.mixedTable.reset(k, v)
}

// Len returns a length for t (see lua docs for details).
func (t *Table) Len() int64 {
	return int64(t.mixedTable.len())
}

// Next returns the key-value pair that comes after k in the table t.
//   - If k is NilValue, the first key-value pair in the table t is returned.
//   - If k is the last key in the table t, a pair of NilValues is returned.
//   - If the table t is empty, the returned key-value pair is always a pair of NilValues, regardless of k.
//   - In all cases, ok is true if and only if k is either NilValue or a key present in the table t.
func (t *Table) Next(k Value) (next Value, val Value, ok bool) {
	return t.mixedTable.next(k)
}

// All returns an iterator over the key-value pairs of t, in the same order as
// Next.  It is faster than calling Next repeatedly, and like Next it ignores
// metamethods:
//
//	for k, v := range t.All() {
//		...
//	}
//
// As with Next, the loop may change or remove the values of existing keys, but
// if it adds a key, which pairs come after that is undefined.
func (t *Table) All() iter.Seq2[Value, Value] {
	return func(yield func(k, v Value) bool) {
		if a := t.array; a != nil {
			for i, v := range a.values[:a.len] {
				if !v.IsNil() && !yield(IntValue(int64(i+1)), v) {
					return
				}
			}
		}
		if h := t.hashTable; h != nil {
			for i := range h.slots {
				// A removed key keeps its slot, with a nil value.
				slot := &h.slots[i]
				if !slot.value.IsNil() && !yield(slot.key, slot.value) {
					return
				}
			}
		}
	}
}

// IsSequence reports whether the keys of t are exactly the integers from 1 to
// n for some n, which is then t.Len().  An empty table is a sequence, with n =
// 0.  Metamethods are ignored.
//
// It looks at every key of a sequence, so it takes time proportional to n.
func (t *Table) IsSequence() bool {
	// Keys are all different, so n positive integers of which the greatest is
	// n are the integers from 1 to n.
	var count, greatest int64
	for k := range t.All() {
		i, ok := k.TryInt()
		if !ok || i <= 0 {
			return false
		}
		count++
		greatest = max(greatest, i)
	}
	return count == greatest
}
