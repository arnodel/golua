package runtime

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"reflect"
	"runtime"
	"testing"
)

func TestMarshalConst(t *testing.T) {
	type args struct {
		c      Value
		budget uint64
	}
	tests := []struct {
		name     string
		args     args
		wantUsed uint64
		// wantW    string
		wantErr bool
	}{
		{
			name: "marshal the wrong type",
			args: args{
				c: FunctionValue(nil),
			},
			wantErr: true,
		},
		{
			name: "use the budget",
			args: args{
				c:      IntValue(123456),
				budget: 1,
			},
			wantUsed: 1,
		},
		{
			name: "within budget",
			args: args{
				c:      IntValue(1234566),
				budget: 10,
			},
			wantUsed: 9,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &bytes.Buffer{}
			gotUsed, err := MarshalConst(w, tt.args.c, tt.args.budget)
			if (err != nil) != tt.wantErr {
				t.Errorf("MarshalConst() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotUsed != tt.wantUsed {
				t.Errorf("MarshalConst() = %v, want %v", gotUsed, tt.wantUsed)
			}
			// if gotW := w.String(); gotW != tt.wantW {
			// 	t.Errorf("MarshalConst() = %v, want %v", gotW, tt.wantW)
			// }
		})
	}
}

func TestUnmarshalConst(t *testing.T) {
	type args struct {
		r      io.Reader
		budget uint64
	}
	tests := []struct {
		name     string
		args     args
		wantV    Value
		wantUsed uint64
		wantErr  bool
	}{
		{
			name: "consume the budget",
			args: args{
				r:      bytes.NewBuffer([]byte{6, 0, 4, marshalFormat, byte(StringType), 1, 1, 1, 1, 1, 1, 1, 1}), // would be very long
				budget: 1000,
			},
			wantUsed: 1000,
		},
		{
			name: "wrong prefix",
			args: args{
				r:      bytes.NewBuffer([]byte{6, 1, 4, byte(StringType), 1, 1, 1, 1, 1, 1, 1, 1}), // would be very long
				budget: 1000,
			},
			wantErr: true,
		},
		{
			name: "no format version",
			args: args{
				r: bytes.NewBuffer([]byte{6, 0, 4, byte(StringType), 0, 0, 0, 0, 0, 0, 0, 0}),
			},
			wantErr: true,
		},
		{
			name: "other format version",
			args: args{
				r: bytes.NewBuffer([]byte{6, 0, 4, marshalFormat + 1, byte(StringType), 0, 0, 0, 0, 0, 0, 0, 0}),
			},
			wantErr: true,
		},
		{
			name: "truncated header",
			args: args{
				r: bytes.NewBuffer([]byte{6, 0, 4}),
			},
			wantErr: true,
		},
		{
			name: "read wrong type",
			args: args{
				r: bytes.NewBuffer([]byte{6, 0, 4, marshalFormat, byte(FunctionType)}),
			},
			wantErr: true,
		},
		{
			name: "read a string",
			args: args{
				r: bytes.NewBuffer([]byte{6, 0, 4, marshalFormat, byte(StringType), 2, 0, 0, 0, 0, 0, 0, 0, 'h', 'i'}),
			},
			wantV: StringValue("hi"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotV, gotUsed, err := UnmarshalConst(tt.args.r, tt.args.budget)
			if (err != nil) != tt.wantErr {
				t.Errorf("UnmarshalConst() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(gotV, tt.wantV) {
				t.Errorf("UnmarshalConst() gotV = %v, want %v", gotV, tt.wantV)
			}
			if gotUsed != tt.wantUsed {
				t.Errorf("UnmarshalConst() gotUsed = %v, want %v", gotUsed, tt.wantUsed)
			}
		})
	}
}

// Lengths in a binary chunk come from the input.  Forged ones must not make
// UnmarshalConst panic, nor allocate much more than the input holds, even with
// no budget to stop it.
func TestUnmarshalForgedLengths(t *testing.T) {
	r := New(io.Discard)
	// A chunk where every kind of thing with a length has some items.
	clos, err := r.CompileAndLoadLuaChunk("test", []byte(`
		local x, y = "abcdefgh", 1.5
		return function() x = x .. "ijkl" return x, y end`), TableValue(r.GlobalEnv()))
	if err != nil {
		t.Fatal(err)
	}
	var w bytes.Buffer
	if _, err := MarshalConst(&w, CodeValue(r.MainThread().RefactorCodeConsts(clos.Code)), 0); err != nil {
		t.Fatal(err)
	}
	dump := w.Bytes()
	if _, _, err := UnmarshalConst(bytes.NewReader(dump), 0); err != nil {
		t.Fatalf("the dump itself doesn't load: %s", err)
	}
	// We do not look for the lengths: a number is forged at every position.
	for i := len(marshalPrefix) + 1; i+8 <= len(dump); i++ {
		for _, n := range []int64{-5, 1 << 32, 1 << 40, math.MaxInt64} {
			forged := bytes.Clone(dump)
			binary.LittleEndian.PutUint64(forged[i:], uint64(n))
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			UnmarshalConst(bytes.NewReader(forged), 0)
			runtime.ReadMemStats(&after)
			if alloc := after.TotalAlloc - before.TotalAlloc; alloc > 1<<20 {
				t.Errorf("%d at byte %d: allocated %d bytes", n, i, alloc)
			}
		}
	}
	// The name of the source comes first in the code, with its length.
	i := bytes.Index(dump, []byte("test")) - 8
	for _, n := range []int64{-5, 1 << 40} {
		forged := bytes.Clone(dump)
		binary.LittleEndian.PutUint64(forged[i:], uint64(n))
		if _, _, err := UnmarshalConst(bytes.NewReader(forged), 0); err == nil {
			t.Errorf("no error for length %d", n)
		}
	}
}
