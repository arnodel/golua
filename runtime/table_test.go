package runtime

import (
	"fmt"
	"math"
	"testing"
)

func TestTable_Remove(t *testing.T) {
	tbl := NewTable()
	for i := 1; i <= 5; i++ {
		tbl.Set(v(i), v(i))
	}
	tbl.Set(v(5), NilValue)
	tbl.Set(v(4), NilValue)
	tlen := tbl.Len()
	if tlen != 3 {
		t.Errorf("Expected table length to be 3, got %d", tlen)
	}
}

func TestNewTableFromSlice_Len(t *testing.T) {
	for _, test := range []struct {
		values []Value
		want   int64
	}{
		{nil, 0},
		{[]Value{v(1), v(2)}, 2},
		{[]Value{v(1), NilValue}, 1},
		{[]Value{NilValue, NilValue}, 0},
		{[]Value{v(1), NilValue, v(3), NilValue, NilValue}, 3},
	} {
		if got := NewTableFromSlice(test.values).Len(); got != test.want {
			t.Errorf("%v: got length %d, want %d", test.values, got, test.want)
		}
	}
}

func TestTable_FloatKey(t *testing.T) {
	tbl := NewTable()
	for i := 1; i <= 5; i++ {
		tbl.Set(v(i), v(i))
	}
	tbl.Set(v(float64(500)), v("hi"))
	val := tbl.Get(v(500))
	if val != v("hi") {
		t.Errorf(`Expected "hi", got %v`, val)
	}
}

func TestTable_Next(t *testing.T) {
	tbl := NewTable()
	tbl.Set(v(1), v("x"))
	tbl.Set(v(2), v("y"))
	k1, v1, ok1 := tbl.Next(NilValue)
	if !ok1 {
		t.Fatal("Next failed at first step")
	}
	k2, v2, ok2 := tbl.Next(k1)
	if !ok2 {
		t.Fatal("Next failed at second step")
	}
	k3, _, ok3 := tbl.Next(k2)
	if !ok3 {
		t.Error("Expected ok3 to be true")
	}
	if k3 != NilValue {
		t.Errorf("Expected k3 to be nil, got %v", k3)
	}
	if k1 != v(1) {
		k1, v1, k2, v2 = k2, v2, k1, v1
	}
	if !(k1 == v(1) && v1 == v("x") && k2 == v(2) && v2 == v("y")) {
		t.Errorf("Expected (1, x) and (2, y) to be the items, got (%v, %v) and (%v, %v)", k1, v1, k2, v2)
	}
}

// tableWithKeys returns a table with the given keys, each its own value.
func tableWithKeys(keys ...Value) *Table {
	tbl := NewTable()
	for _, k := range keys {
		tbl.Set(k, k)
	}
	return tbl
}

func TestTable_All(t *testing.T) {
	var many []Value
	for i := 1; i <= 100; i++ {
		many = append(many, v(i), v(float64(i)+0.5))
	}
	removed := tableWithKeys(v(1), v(2), v(3), v("a"), v("b"))
	for _, k := range []Value{v(2), v(3), v("a")} {
		removed.Set(k, NilValue)
	}
	tests := []struct {
		name  string
		tbl   *Table
		count int
	}{
		{"empty", NewTable(), 0},
		{"array", tableWithKeys(v(1), v(2), v(3)), 3},
		{"from slice with a hole", NewTableFromSlice([]Value{v(1), NilValue, v(3)}), 2},
		{"hash", tableWithKeys(v("a"), v(1.5), BoolValue(true), v(-5), v(1000000)), 5},
		{"both", tableWithKeys(many...), 200},
		{"with room", NewTableWithCapacity(10, 10), 0},
		{"with removed keys", removed, 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			count := 0
			var prev Value
			for k, val := range test.tbl.All() {
				count++
				wantK, wantV, _ := test.tbl.Next(prev)
				if !k.Equals(wantK) || !val.Equals(wantV) {
					t.Errorf("got (%v, %v) after %v, Next gives (%v, %v)", k, val, prev, wantK, wantV)
				}
				prev = k
			}
			if count != test.count {
				t.Errorf("got %d pairs, want %d", count, test.count)
			}
		})
	}
}

func TestTable_AllStops(t *testing.T) {
	// Leaving the loop in the array part, then in the hash part.
	for stop := 1; stop <= 4; stop++ {
		count := 0
		for range tableWithKeys(v(1), v(2), v("a"), v("b")).All() {
			count++
			if count == stop {
				break
			}
		}
		if count != stop {
			t.Errorf("got %d pairs, want %d", count, stop)
		}
	}
}

func TestTable_AllRemoving(t *testing.T) {
	tbl := tableWithKeys(v(1), v(2), v(3), v(4), v("a"), v("b"), v("c"))
	count := 0
	for k := range tbl.All() {
		tbl.Set(k, NilValue)
		count++
	}
	if count != 7 {
		t.Errorf("got %d pairs, want 7", count)
	}
	if k, _, _ := tbl.Next(NilValue); !k.IsNil() {
		t.Errorf("key %v was not removed", k)
	}
}

func TestTable_AllChangingValues(t *testing.T) {
	// The hash part is full with 2, 4, 8... string keys.
	for n := 1; n <= 32; n++ {
		tbl := NewTable()
		for i := 1; i <= n; i++ {
			tbl.Set(v(fmt.Sprint("k", i)), v(i))
		}
		count := 0
		for k, x := range tbl.All() {
			tbl.Set(k, v(x.AsInt()+100))
			count++
		}
		if count != n {
			t.Errorf("got %d pairs, want %d", count, n)
		}
		for i := 1; i <= n; i++ {
			if got := tbl.Get(v(fmt.Sprint("k", i))); got != v(i+100) {
				t.Errorf("%d keys: got %v for k%d, want %d", n, got, i, i+100)
			}
		}
	}
}

func TestTable_IsSequence(t *testing.T) {
	backwards := NewTable()
	for i := 100; i >= 1; i-- {
		backwards.Set(v(i), v(i))
	}
	shortened := tableWithKeys(v(1), v(2), v(3))
	shortened.Set(v(3), NilValue)
	tests := []struct {
		name string
		tbl  *Table
		want bool
	}{
		{"empty", NewTable(), true},
		{"1 to 3", tableWithKeys(v(1), v(2), v(3)), true},
		{"float keys equal to integers", tableWithKeys(v(1.0), v(2.0)), true},
		{"filled backwards", backwards, true},
		{"last value removed", shortened, true},
		{"hole", tableWithKeys(v(1), v(2), v(4)), false},
		{"hole in a slice", NewTableFromSlice([]Value{v(1), NilValue, v(3)}), false},
		{"from 0", tableWithKeys(v(0), v(1)), false},
		{"from 0, as many keys as the greatest", tableWithKeys(v(0), v(2)), false},
		{"negative", tableWithKeys(v(-1), v(1)), false},
		{"far apart", tableWithKeys(v(-5), v(1000000)), false},
		{"greatest integer", tableWithKeys(v(int64(math.MaxInt64))), false},
		{"string key", tableWithKeys(v(1), v("a")), false},
		{"string key that looks like an integer", tableWithKeys(v("1")), false},
		{"float key", tableWithKeys(v(1), v(1.5)), false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.tbl.IsSequence(); got != test.want {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}
