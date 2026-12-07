package enkodo

import (
	"bytes"
	"errors"
	"io"
	"math"
	"strconv"
	"testing"
)

func Test_Decoder_Decode(t *testing.T) {
	type testcase struct {
		val int
		err error
	}

	tcs := []testcase{
		{val: 1},
		{val: 2},
		{val: 3},
		{val: 4},
		{err: io.EOF},
	}

	buf := bytes.NewBuffer(nil)
	enc := newEncoder(buf)

	var err error
	for _, tc := range tcs {
		if tc.err != nil {
			continue
		}

		if err = enc.Int(tc.val); err != nil {
			t.Fatal(err)
		}
	}

	dec := newDecoder(buf)
	for _, tc := range tcs {
		var val int
		if val, err = dec.Int(); err != tc.err {
			t.Fatalf("invalid error, expected <%v> and received <%v>", tc.err, err)
		}

		if val != tc.val {
			t.Fatalf("invalid value, expected %d and received %d", tc.val, val)
		}
	}
}

func Test_Decoder_Int16(t *testing.T) {
	type testcase struct {
		name string
		raw  uint64
		want int16
		err  error
	}

	var tests = []testcase{
		{
			name: "zero",
			raw:  0,
			want: 0,
		},
		{
			name: "one",
			raw:  1,
			want: 1,
		},
		{
			name: "minus one",
			raw:  math.MaxUint64,
			want: -1,
		},
		{
			name: "max int16",
			raw:  math.MaxInt16,
			want: math.MaxInt16,
		},
		{
			name: "min int16",
			raw:  math.MaxUint64 - (1 << 15) + 1,
			want: math.MinInt16,
		},
		{
			name: "max int16 plus one",
			raw:  math.MaxInt16 + 1,
			err:  ErrOverflow,
		},
		{
			name: "min int16 minus one",
			raw:  math.MaxUint64 - (1 << 15),
			err:  ErrOverflow,
		},
		{
			name: "max uint16",
			raw:  math.MaxUint16,
			err:  ErrOverflow,
		},
		{
			name: "max int32",
			raw:  math.MaxInt32,
			err:  ErrOverflow,
		},
		{
			name: "min int32",
			raw:  ^uint64(math.MaxInt32),
			err:  ErrOverflow,
		},
		{
			name: "high bit min int64",
			raw:  1 << 63,
			err:  ErrOverflow,
		},
		{
			name: "high bit wraparound boundary",
			raw:  math.MaxUint64 - (1 << 16),
			err:  ErrOverflow,
		},
		{
			name: "high bit just below min int16",
			raw:  math.MaxUint64 - (1 << 15) - 1,
			err:  ErrOverflow,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wire := encodeUint64(nil, tt.raw)
			for _, dc := range allDecoderCases(wire) {
				got, err := dc.dec.Int16()
				if !errors.Is(err, tt.err) {
					t.Fatalf("%s: got err %v, want %v", dc.name, err, tt.err)
				}
				if err == nil && got != tt.want {
					t.Fatalf("%s: got %d, want %d", dc.name, got, tt.want)
				}
			}
		})
	}
}

func Test_Decoder_Int32(t *testing.T) {
	type testcase struct {
		name string
		raw  uint64
		want int32
		err  error
	}

	var tests = []testcase{
		{
			name: "zero",
			raw:  0,
			want: 0,
		},
		{
			name: "one",
			raw:  1,
			want: 1,
		},
		{
			name: "minus one",
			raw:  math.MaxUint64,
			want: -1,
		},
		{
			name: "max int32",
			raw:  math.MaxInt32,
			want: math.MaxInt32,
		},
		{
			name: "min int32",
			raw:  math.MaxUint64 - (1 << 31) + 1,
			want: math.MinInt32,
		},
		{
			name: "max int32 plus one",
			raw:  math.MaxInt32 + 1,
			err:  ErrOverflow,
		},
		{
			name: "min int32 minus one",
			raw:  math.MaxUint64 - (1 << 31),
			err:  ErrOverflow,
		},
		{
			name: "max uint32",
			raw:  math.MaxUint32,
			err:  ErrOverflow,
		},
		{
			name: "max int64",
			raw:  math.MaxInt64,
			err:  ErrOverflow,
		},
		{
			name: "high bit min int64",
			raw:  1 << 63,
			err:  ErrOverflow,
		},
		{
			name: "high bit wraparound boundary",
			raw:  math.MaxUint64 - (1 << 32),
			err:  ErrOverflow,
		},
		{
			name: "high bit just below min int32",
			raw:  math.MaxUint64 - (1 << 31) - 1,
			err:  ErrOverflow,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wire := encodeUint64(nil, tt.raw)
			for _, dc := range allDecoderCases(wire) {
				got, err := dc.dec.Int32()
				if !errors.Is(err, tt.err) {
					t.Fatalf("%s: got err %v, want %v", dc.name, err, tt.err)
				}
				if err == nil && got != tt.want {
					t.Fatalf("%s: got %d, want %d", dc.name, got, tt.want)
				}
			}
		})
	}
}

func Test_Decoder_Int(t *testing.T) {
	type testcase struct {
		name string
		raw  uint64
		want int
		err  error
	}

	var tests = []testcase{
		{
			name: "zero",
			raw:  0,
			want: 0,
		},
		{
			name: "one",
			raw:  1,
			want: 1,
		},
		{
			name: "minus one",
			raw:  math.MaxUint64,
			want: -1,
		},
		{
			name: "max int",
			raw:  math.MaxInt,
			want: math.MaxInt,
		},
		{
			name: "min int",
			raw:  ^uint64(math.MaxInt),
			want: math.MinInt,
		},
	}

	if strconv.IntSize == 32 {
		tests = append(tests,
			testcase{
				name: "32-bit max int32 plus one",
				raw:  math.MaxInt32 + 1,
				err:  ErrOverflow,
			},
			testcase{
				name: "32-bit min int32 minus one",
				raw:  math.MaxUint64 - (1 << 31),
				err:  ErrOverflow,
			},
			testcase{
				name: "32-bit max int64",
				raw:  math.MaxInt64,
				err:  ErrOverflow,
			},
			testcase{
				name: "32-bit min int64",
				raw:  1 << 63,
				err:  ErrOverflow,
			},
		)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wire := encodeUint64(nil, tt.raw)
			for _, dc := range allDecoderCases(wire) {
				got, err := dc.dec.Int()
				if !errors.Is(err, tt.err) {
					t.Fatalf("%s: got err %v, want %v", dc.name, err, tt.err)
				}
				if err == nil && got != tt.want {
					t.Fatalf("%s: got %d, want %d", dc.name, got, tt.want)
				}
			}
		})
	}
}

func Test_Decoder_Uint(t *testing.T) {
	type testcase struct {
		name string
		raw  uint64
		want uint
		err  error
	}

	var tests = []testcase{
		{
			name: "zero",
			raw:  0,
			want: 0,
		},
		{
			name: "one",
			raw:  1,
			want: 1,
		},
		{
			name: "max uint",
			raw:  math.MaxUint,
			want: math.MaxUint,
		},
	}

	if strconv.IntSize == 32 {
		tests = append(tests,
			testcase{
				name: "32-bit max uint32 plus one",
				raw:  uint64(math.MaxUint32) + 1,
				err:  ErrOverflow,
			},
			testcase{
				name: "32-bit max uint64",
				raw:  math.MaxUint64,
				err:  ErrOverflow,
			},
		)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wire := encodeUint64(nil, tt.raw)
			for _, dc := range allDecoderCases(wire) {
				got, err := dc.dec.Uint()
				if !errors.Is(err, tt.err) {
					t.Fatalf("%s: got err %v, want %v", dc.name, err, tt.err)
				}
				if err == nil && got != tt.want {
					t.Fatalf("%s: got %d, want %d", dc.name, got, tt.want)
				}
			}
		})
	}
}
