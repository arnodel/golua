package code

import (
	"errors"
	"testing"
)

// A jump can go 32,767 opcodes forward and 32,768 back, and one more is an
// error.
func TestBuilderJumpTooLong(t *testing.T) {
	const lbl = Label(1)
	nop := LoadNil(ValueReg(0))
	for _, c := range []struct {
		name string
		jump int // location of the jump
		to   int // location of the label
		err  error
	}{
		{"furthest forward", 2, 32769, nil},
		{"too far forward", 2, 32770, ErrJumpTooLong},
		{"furthest back", 32770, 2, nil},
		{"too far back", 32771, 2, ErrJumpTooLong},
		{"too far forward, so that 16 bits would wrap to a short jump", 2, 65539, ErrJumpTooLong},
		{"too far back, so that 16 bits would wrap to a short jump", 65539, 2, ErrJumpTooLong},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := NewBuilder("test")
			var err error
			for i := 0; i <= max(c.jump, c.to) && err == nil; i++ {
				switch i {
				case c.jump:
					err = b.EmitJump(Jump(0), lbl, 1)
				case c.to:
					err = b.EmitLabel(lbl)
					b.Emit(nop, 1)
				default:
					b.Emit(nop, 1)
				}
			}
			if !errors.Is(err, c.err) {
				t.Fatalf("got error %v, want %v", err, c.err)
			}
			if err != nil {
				return
			}
			if got := int(b.GetUnit().Code[c.jump].GetOffset()); got != c.to-c.jump {
				t.Errorf("got offset %d, want %d", got, c.to-c.jump)
			}
		})
	}
}
