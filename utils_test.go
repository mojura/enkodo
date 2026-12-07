package enkodo

import (
	"bytes"
	"errors"
	"io"
	"math"
	"testing"
)

func Test_expandSlice(t *testing.T) {
	var (
		bs     []byte
		target = &bs
	)

	type testcase struct {
		expandTo int

		expectedLen int
		expectedCap int
	}

	tcs := []testcase{
		{
			expandTo:    8,
			expectedLen: 8,
			expectedCap: 8,
		},
		{
			expandTo:    2,
			expectedLen: 2,
			expectedCap: 8,
		},
		{
			expandTo:    4,
			expectedLen: 4,
			expectedCap: 8,
		},
	}

	for i, tc := range tcs {
		expandSlice(target, tc.expandTo)

		if len(*target) != tc.expectedLen {
			t.Fatalf("invalid length, expected %d and received %d (test case #%d)", tc.expectedLen, len(*target), i+1)
		}

		if cap(*target) != tc.expectedCap {
			t.Fatalf("invalid capacity, expected %d and received %d (test case #%d)", tc.expectedCap, cap(*target), i+1)
		}
	}
}

func Test_decodeInt64(t *testing.T) {
	readErr := errors.New("read failed")

	type testcase struct {
		name string
		r    reader
		want int64
		err  error
	}

	var tests = []testcase{
		{
			name: "zero",
			r:    bytes.NewReader(encodeInt64(nil, 0)),
			want: 0,
		},
		{
			name: "positive",
			r:    bytes.NewReader(encodeInt64(nil, 42)),
			want: 42,
		},
		{
			name: "negative",
			r:    bytes.NewReader(encodeInt64(nil, -1)),
			want: -1,
		},
		{
			name: "max int64",
			r:    bytes.NewReader(encodeInt64(nil, math.MaxInt64)),
			want: math.MaxInt64,
		},
		{
			name: "min int64",
			r:    bytes.NewReader(encodeInt64(nil, math.MinInt64)),
			want: math.MinInt64,
		},
		{
			name: "empty eof",
			r:    bytes.NewReader(nil),
			err:  io.EOF,
		},
		{
			name: "truncated varint",
			r:    bytes.NewReader([]byte{0x80}),
			err:  io.ErrUnexpectedEOF,
		},
		{
			name: "reader error",
			r:    wrapReader(&errReader{err: readErr}),
			err:  readErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				got int64
				err error
			)

			got, err = decodeInt64(tt.r)
			if !errors.Is(err, tt.err) {
				t.Fatalf("got error %v, want %v", err, tt.err)
			}

			if got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}
