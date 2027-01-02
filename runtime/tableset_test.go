package runtime

import (
	"fmt"
	"testing"
)

// A loop over a table can give new values to the keys that are there.  It sees
// each key once, and the table doesn't grow.
func TestSetExistingKeysInLoop(t *testing.T) {
	for _, keys := range []struct {
		name string
		key  func(i, n int) Value // the i-th of n keys to be added
	}{
		{"strings", func(i, n int) Value { return StringValue(fmt.Sprintf("k%d", i)) }},
		{"integers up", func(i, n int) Value { return IntValue(int64(i + 1)) }},
		{"integers down", func(i, n int) Value { return IntValue(int64(n - i)) }},
		{"integers from 2", func(i, n int) Value { return IntValue(int64(i + 2)) }},
		{"floats equal to integers", func(i, n int) Value { return FloatValue(float64(n - i)) }},
		{"strings and integers", func(i, n int) Value {
			if i%2 == 0 {
				return StringValue(fmt.Sprintf("k%d", i))
			}
			return IntValue(int64(n - i))
		}},
	} {
		for n := 1; n <= 70; n++ {
			tbl := NewTable()
			for i := 0; i < n; i++ {
				tbl.Set(keys.key(i, n), IntValue(int64(i)))
			}
			visits := 0
			var k Value
			for {
				var v Value
				var ok bool
				if k, v, ok = tbl.Next(k); !ok {
					t.Fatalf("%s, %d keys: key lost after %d visits", keys.name, n, visits)
				}
				if k.IsNil() {
					break
				}
				visits++
				if grown := tbl.Set(k, IntValue(v.AsInt()+1000)); grown != 0 {
					t.Errorf("%s, %d keys: the table grew by %d bytes", keys.name, n, grown)
				}
			}
			if visits != n {
				t.Errorf("%s, %d keys: %d visits", keys.name, n, visits)
			}
			for i := 0; i < n; i++ {
				if got := tbl.Get(keys.key(i, n)); got != IntValue(int64(i+1000)) {
					t.Errorf("%s, %d keys: value %d is %v", keys.name, n, i, got)
				}
			}
		}
	}
}
