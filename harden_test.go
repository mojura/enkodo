package enkodo

import (
	"bytes"
	"errors"
	"io"
	"math"
	"strconv"
	"strings"
	"testing"
)

type trickleReader struct {
	r io.Reader
}

func (r *trickleReader) Read(p []byte) (n int, err error) {
	if len(p) > 1 {
		p = p[:1]
	}

	return r.r.Read(p)
}

type errReader struct {
	data []byte
	pos  int
	err  error
}

func (r *errReader) Read(p []byte) (n int, err error) {
	if r.pos >= len(r.data) {
		return 0, r.err
	}

	n = copy(p, r.data[r.pos:])
	r.pos += n
	if r.pos >= len(r.data) {
		return n, r.err
	}

	return n, nil
}

type shortWriter struct {
	limit int
	buf   bytes.Buffer
}

func (w *shortWriter) Write(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}

	n = len(p)
	if n > w.limit {
		n = w.limit
	}

	w.buf.Write(p[:n])
	return n, nil
}

type errWriter struct {
	written int
	err     error
}

func (w *errWriter) Write(p []byte) (n int, err error) {
	n = w.written
	if n > len(p) {
		n = len(p)
	}

	return n, w.err
}

type decoderCase struct {
	name string
	dec  *Decoder
}

func allDecoderCases(data []byte) []decoderCase {
	return []decoderCase{
		{name: "slice", dec: &Decoder{buf: data}},
		{name: "bytes.Reader", dec: newDecoder(bytes.NewReader(data))},
		{name: "bytes.Buffer", dec: newDecoder(bytes.NewBuffer(data))},
		{name: "io.Reader", dec: newDecoder(plainReader{bytes.NewReader(data)})},
	}
}

func allStreamingDecoderCases(data []byte) []decoderCase {
	cases := allDecoderCases(data)
	cases = append(cases, decoderCase{
		name: "trickle",
		dec:  newDecoder(&trickleReader{r: bytes.NewReader(data)}),
	})
	return cases
}

type fullRecord struct {
	U     uint
	U8    uint8
	U16   uint16
	U32   uint32
	U64   uint64
	I     int
	I8    int8
	I16   int16
	I32   int32
	I64   int64
	F32   float32
	F64   float64
	Bool  bool
	Str   string
	Bytes []byte
}

func (r *fullRecord) MarshalEnkodo(enc *Encoder) error {
	if err := enc.Uint(r.U); err != nil {
		return err
	}
	if err := enc.Uint8(r.U8); err != nil {
		return err
	}
	if err := enc.Uint16(r.U16); err != nil {
		return err
	}
	if err := enc.Uint32(r.U32); err != nil {
		return err
	}
	if err := enc.Uint64(r.U64); err != nil {
		return err
	}
	if err := enc.Int(r.I); err != nil {
		return err
	}
	if err := enc.Int8(r.I8); err != nil {
		return err
	}
	if err := enc.Int16(r.I16); err != nil {
		return err
	}
	if err := enc.Int32(r.I32); err != nil {
		return err
	}
	if err := enc.Int64(r.I64); err != nil {
		return err
	}
	if err := enc.Float32(r.F32); err != nil {
		return err
	}
	if err := enc.Float64(r.F64); err != nil {
		return err
	}
	if err := enc.Bool(r.Bool); err != nil {
		return err
	}
	if err := enc.String(r.Str); err != nil {
		return err
	}
	return enc.Bytes(r.Bytes)
}

func (r *fullRecord) UnmarshalEnkodo(dec *Decoder) (err error) {
	if r.U, err = dec.Uint(); err != nil {
		return err
	}
	if r.U8, err = dec.Uint8(); err != nil {
		return err
	}
	if r.U16, err = dec.Uint16(); err != nil {
		return err
	}
	if r.U32, err = dec.Uint32(); err != nil {
		return err
	}
	if r.U64, err = dec.Uint64(); err != nil {
		return err
	}
	if r.I, err = dec.Int(); err != nil {
		return err
	}
	if r.I8, err = dec.Int8(); err != nil {
		return err
	}
	if r.I16, err = dec.Int16(); err != nil {
		return err
	}
	if r.I32, err = dec.Int32(); err != nil {
		return err
	}
	if r.I64, err = dec.Int64(); err != nil {
		return err
	}
	if r.F32, err = dec.Float32(); err != nil {
		return err
	}
	if r.F64, err = dec.Float64(); err != nil {
		return err
	}
	if r.Bool, err = dec.Bool(); err != nil {
		return err
	}
	if r.Str, err = dec.String(); err != nil {
		return err
	}

	return dec.Bytes(&r.Bytes)
}

func (r *fullRecord) equal(o *fullRecord) bool {
	return r.U == o.U &&
		r.U8 == o.U8 &&
		r.U16 == o.U16 &&
		r.U32 == o.U32 &&
		r.U64 == o.U64 &&
		r.I == o.I &&
		r.I8 == o.I8 &&
		r.I16 == o.I16 &&
		r.I32 == o.I32 &&
		r.I64 == o.I64 &&
		math.Float32bits(r.F32) == math.Float32bits(o.F32) &&
		math.Float64bits(r.F64) == math.Float64bits(o.F64) &&
		r.Bool == o.Bool &&
		r.Str == o.Str &&
		bytes.Equal(r.Bytes, o.Bytes)
}

type bytesOnlyDecodee struct {
	b []byte
}

func (d *bytesOnlyDecodee) UnmarshalEnkodo(dec *Decoder) error {
	return dec.Bytes(&d.b)
}

type stringOnlyDecodee struct {
	s string
}

func (d *stringOnlyDecodee) UnmarshalEnkodo(dec *Decoder) error {
	var err error
	d.s, err = dec.String()
	return err
}

func makePattern(n int) (bs []byte) {
	bs = make([]byte, n)
	for i := range bs {
		bs[i] = byte(i*31 + i>>8 + 1)
	}

	return bs
}

func TestHugeLengthPrefixDoS(t *testing.T) {
	cases := []struct {
		name    string
		wire    []byte
		wantErr error
	}{
		{name: "1<<30_empty", wire: encodeInt(nil, 1<<30), wantErr: io.ErrUnexpectedEOF},
		{name: "1<<30_short_tail", wire: append(encodeInt(nil, 1<<30), "abcd"...), wantErr: io.ErrUnexpectedEOF},
		{name: "MaxInt_empty", wire: encodeInt(nil, math.MaxInt), wantErr: io.ErrUnexpectedEOF},
		{name: "MaxInt_short_tail", wire: append(encodeInt(nil, math.MaxInt), "abcd"...), wantErr: io.ErrUnexpectedEOF},
		{name: "neg_1", wire: encodeInt(nil, -1), wantErr: ErrInvalidLength},
		{name: "neg_1024", wire: encodeInt(nil, -1024), wantErr: ErrInvalidLength},
		{name: "MinInt", wire: encodeInt(nil, math.MinInt), wantErr: ErrInvalidLength},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var bd bytesOnlyDecodee
			if err := Unmarshal(tc.wire, &bd); !errors.Is(err, tc.wantErr) {
				t.Fatalf("Unmarshal(Bytes) got %v, want %v", err, tc.wantErr)
			}
			var sd stringOnlyDecodee
			if err := Unmarshal(tc.wire, &sd); !errors.Is(err, tc.wantErr) {
				t.Fatalf("Unmarshal(String) got %v, want %v", err, tc.wantErr)
			}

			for _, dc := range allDecoderCases(tc.wire) {
				var out []byte
				if err := dc.dec.Bytes(&out); !errors.Is(err, tc.wantErr) {
					t.Fatalf("%s Bytes() got %v, want %v", dc.name, err, tc.wantErr)
				}
			}

			for _, dc := range allDecoderCases(tc.wire) {
				if _, err := dc.dec.String(); !errors.Is(err, tc.wantErr) {
					t.Fatalf("%s String() got %v, want %v", dc.name, err, tc.wantErr)
				}
			}
		})
	}

	if strconv.IntSize == 32 {
		over32 := encodeUint64(nil, uint64(math.MaxUint32)+1)
		for _, dc := range allDecoderCases(over32) {
			var out []byte
			if err := dc.dec.Bytes(&out); !errors.Is(err, ErrOverflow) {
				t.Fatalf("32-bit %s Bytes() got %v, want ErrOverflow", dc.name, err)
			}
		}

		for _, dc := range allDecoderCases(over32) {
			if _, err := dc.dec.String(); !errors.Is(err, ErrOverflow) {
				t.Fatalf("32-bit %s String() got %v, want ErrOverflow", dc.name, err)
			}
		}
	}
}

func TestChunkedAndTrickleStreamingReads(t *testing.T) {
	sizes := []int{0, 1, 4095, maxByteChunk, maxByteChunk + 1, 8192, 16384, 65536}

	for _, sz := range sizes {
		payload := makePattern(sz)
		strPayload := string(payload)

		wireBytes := encodeBytes(nil, payload)
		for _, dc := range allStreamingDecoderCases(wireBytes) {
			var got []byte
			if err := dc.dec.Bytes(&got); err != nil {
				t.Fatalf("size=%d %s Bytes() error: %v", sz, dc.name, err)
			}
			if !bytes.Equal(got, payload) {
				t.Fatalf("size=%d %s Bytes() mismatch: len %d vs %d", sz, dc.name, len(got), len(payload))
			}
			if extra, err := dc.dec.Uint8(); err != io.EOF {
				t.Fatalf("size=%d %s Bytes() trailing byte %d err=%v, want io.EOF", sz, dc.name, extra, err)
			}
		}

		// Also verify pre-allocated target capacity reuse with >4096 bytes on trickle reader.
		if sz > maxByteChunk {
			prealloc := make([]byte, 0, sz+16)
			td := newDecoder(&trickleReader{r: bytes.NewReader(wireBytes)})
			if err := td.Bytes(&prealloc); err != nil {
				t.Fatalf("size=%d prealloc trickle Bytes() error: %v", sz, err)
			}
			if !bytes.Equal(prealloc, payload) {
				t.Fatalf("size=%d prealloc trickle Bytes() mismatch", sz)
			}
		}

		wireStr := encodeString(nil, strPayload)
		for _, dc := range allStreamingDecoderCases(wireStr) {
			got, err := dc.dec.String()
			if err != nil {
				t.Fatalf("size=%d %s String() error: %v", sz, dc.name, err)
			}
			if got != strPayload {
				t.Fatalf("size=%d %s String() mismatch: len %d vs %d", sz, dc.name, len(got), len(strPayload))
			}
			if _, err := dc.dec.Uint8(); err != io.EOF {
				t.Fatalf("size=%d %s String() trailing err=%v, want io.EOF", sz, dc.name, err)
			}
		}
	}
}

func TestTruncationAndErrorPropagation(t *testing.T) {
	t.Run("zero_byte_EOF", func(t *testing.T) {
		calls := []struct {
			name string
			fn   func(*Decoder) error
		}{
			{"Uint", func(d *Decoder) error { _, err := d.Uint(); return err }},
			{"Uint8", func(d *Decoder) error { _, err := d.Uint8(); return err }},
			{"Uint16", func(d *Decoder) error { _, err := d.Uint16(); return err }},
			{"Uint32", func(d *Decoder) error { _, err := d.Uint32(); return err }},
			{"Uint64", func(d *Decoder) error { _, err := d.Uint64(); return err }},
			{"Int", func(d *Decoder) error { _, err := d.Int(); return err }},
			{"Int8", func(d *Decoder) error { _, err := d.Int8(); return err }},
			{"Int16", func(d *Decoder) error { _, err := d.Int16(); return err }},
			{"Int32", func(d *Decoder) error { _, err := d.Int32(); return err }},
			{"Int64", func(d *Decoder) error { _, err := d.Int64(); return err }},
			{"Float32", func(d *Decoder) error { _, err := d.Float32(); return err }},
			{"Float64", func(d *Decoder) error { _, err := d.Float64(); return err }},
			{"Bool", func(d *Decoder) error { _, err := d.Bool(); return err }},
			{"Bytes", func(d *Decoder) error { var b []byte; return d.Bytes(&b) }},
			{"String", func(d *Decoder) error { _, err := d.String(); return err }},
		}
		for _, c := range calls {
			for _, dc := range allStreamingDecoderCases(nil) {
				if err := c.fn(dc.dec); err != io.EOF {
					t.Fatalf("%s on empty %s: got %v, want io.EOF", c.name, dc.name, err)
				}
			}
		}
	})

	t.Run("mid_varint_truncation", func(t *testing.T) {
		full := encodeUint64(nil, math.MaxUint64) // 9 bytes, first 8 have 0x80 bit set
		varintCalls := []struct {
			name string
			fn   func(*Decoder) error
		}{
			{"Uint", func(d *Decoder) error { _, err := d.Uint(); return err }},
			{"Uint16", func(d *Decoder) error { _, err := d.Uint16(); return err }},
			{"Uint32", func(d *Decoder) error { _, err := d.Uint32(); return err }},
			{"Uint64", func(d *Decoder) error { _, err := d.Uint64(); return err }},
			{"Int", func(d *Decoder) error { _, err := d.Int(); return err }},
			{"Int16", func(d *Decoder) error { _, err := d.Int16(); return err }},
			{"Int32", func(d *Decoder) error { _, err := d.Int32(); return err }},
			{"Int64", func(d *Decoder) error { _, err := d.Int64(); return err }},
			{"Float32", func(d *Decoder) error { _, err := d.Float32(); return err }},
			{"Float64", func(d *Decoder) error { _, err := d.Float64(); return err }},
			{"Bytes", func(d *Decoder) error { var b []byte; return d.Bytes(&b) }},
			{"String", func(d *Decoder) error { _, err := d.String(); return err }},
		}
		for n := 1; n <= 8; n++ {
			trunc := full[:n]
			for _, c := range varintCalls {
				for _, dc := range allStreamingDecoderCases(trunc) {
					if err := c.fn(dc.dec); !errors.Is(err, io.ErrUnexpectedEOF) {
						t.Fatalf("%s mid-varint len=%d (%s): got %v, want io.ErrUnexpectedEOF", c.name, n, dc.name, err)
					}
				}
			}
		}
	})

	t.Run("payload_truncation", func(t *testing.T) {
		cases := []struct {
			name string
			wire []byte
		}{
			{"len_1_zero_payload", encodeInt(nil, 1)},
			{"len_10_zero_payload", encodeInt(nil, 10)},
			{"len_4096_zero_payload", encodeInt(nil, 4096)},
			{"len_4097_zero_payload", encodeInt(nil, 4097)},
			{"len_16384_zero_payload", encodeInt(nil, 16384)},
			{"len_10_mid_payload_3", append(encodeInt(nil, 10), "abc"...)},
			{"len_4097_mid_payload_4096", append(encodeInt(nil, 4097), makePattern(4096)...)},
			{"len_16384_mid_payload_5000", append(encodeInt(nil, 16384), makePattern(5000)...)},
		}
		for _, tc := range cases {
			for _, dc := range allStreamingDecoderCases(tc.wire) {
				var out []byte
				if err := dc.dec.Bytes(&out); !errors.Is(err, io.ErrUnexpectedEOF) {
					t.Fatalf("%s Bytes (%s): got %v, want io.ErrUnexpectedEOF", tc.name, dc.name, err)
				}
			}

			for _, dc := range allStreamingDecoderCases(tc.wire) {
				if _, err := dc.dec.String(); !errors.Is(err, io.ErrUnexpectedEOF) {
					t.Fatalf("%s String (%s): got %v, want io.ErrUnexpectedEOF", tc.name, dc.name, err)
				}
			}
		}
	})

	t.Run("custom_error_preserved", func(t *testing.T) {
		errBoom := errors.New("custom underlying read error")

		checkErr := func(label string, err error) {
			t.Helper()
			if !errors.Is(err, errBoom) {
				t.Fatalf("%s: got %v, want %v", label, err, errBoom)
			}
		}

		// Immediate error on 0 bytes
		for _, fn := range []struct {
			name string
			call func(*Decoder) error
		}{
			{"Uint8", func(d *Decoder) error { _, err := d.Uint8(); return err }},
			{"Uint64", func(d *Decoder) error { _, err := d.Uint64(); return err }},
			{"Int", func(d *Decoder) error { _, err := d.Int(); return err }},
			{"Bool", func(d *Decoder) error { _, err := d.Bool(); return err }},
			{"Bytes", func(d *Decoder) error { var b []byte; return d.Bytes(&b) }},
			{"String", func(d *Decoder) error { _, err := d.String(); return err }},
		} {
			d := newDecoder(&errReader{err: errBoom})
			checkErr("immediate "+fn.name, fn.call(d))
		}

		// Mid-varint error after 1..8 continuation bytes
		cont := bytes.Repeat([]byte{0x80}, 8)
		for n := 1; n <= 8; n++ {
			d1 := newDecoder(&errReader{data: cont[:n], err: errBoom})
			_, err := d1.Uint64()
			checkErr("mid-varint Uint64", err)

			d2 := newDecoder(&errReader{data: cont[:n], err: errBoom})
			var out []byte
			checkErr("mid-varint Bytes", d2.Bytes(&out))

			d3 := newDecoder(&errReader{data: cont[:n], err: errBoom})
			_, err = d3.String()
			checkErr("mid-varint String", err)
		}

		// Error after length prefix (0 payload bytes) and mid-payload (small & chunked)
		for _, tc := range []struct {
			name string
			data []byte
		}{
			{"len_16_zero_payload", encodeInt(nil, 16)},
			{"len_16_mid_payload", append(encodeInt(nil, 16), "hello"...)},
			{"len_16384_zero_payload", encodeInt(nil, 16384)},
			{"len_16384_mid_payload", append(encodeInt(nil, 16384), makePattern(5000)...)},
		} {
			var out []byte
			checkErr(tc.name+" Bytes", newDecoder(&errReader{data: tc.data, err: errBoom}).Bytes(&out))
			_, err := newDecoder(&errReader{data: tc.data, err: errBoom}).String()
			checkErr(tc.name+" String", err)
		}
	})
}

func TestVarintExtremesAndOverflow(t *testing.T) {
	// 9-byte non-canonical zero: [0x80 x 8, 0x00]
	zero9 := []byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x00}
	for _, dc := range allDecoderCases(zero9) {
		if v, err := dc.dec.Uint64(); err != nil || v != 0 {
			t.Fatalf("%s zero9 Uint64 = (%d, %v), want (0, nil)", dc.name, v, err)
		}
	}

	for _, dc := range allDecoderCases(zero9) {
		if v, err := dc.dec.Uint(); err != nil || v != 0 {
			t.Fatalf("%s zero9 Uint = (%d, %v), want (0, nil)", dc.name, v, err)
		}
	}

	for _, dc := range allDecoderCases(zero9) {
		if v, err := dc.dec.Uint32(); err != nil || v != 0 {
			t.Fatalf("%s zero9 Uint32 = (%d, %v), want (0, nil)", dc.name, v, err)
		}
	}

	for _, dc := range allDecoderCases(zero9) {
		if v, err := dc.dec.Uint16(); err != nil || v != 0 {
			t.Fatalf("%s zero9 Uint16 = (%d, %v), want (0, nil)", dc.name, v, err)
		}
	}

	for _, dc := range allDecoderCases(zero9) {
		if v, err := dc.dec.Int64(); err != nil || v != 0 {
			t.Fatalf("%s zero9 Int64 = (%d, %v), want (0, nil)", dc.name, v, err)
		}
	}

	for _, dc := range allDecoderCases(zero9) {
		if v, err := dc.dec.Int(); err != nil || v != 0 {
			t.Fatalf("%s zero9 Int = (%d, %v), want (0, nil)", dc.name, v, err)
		}
	}

	for _, dc := range allDecoderCases(zero9) {
		if v, err := dc.dec.Int32(); err != nil || v != 0 {
			t.Fatalf("%s zero9 Int32 = (%d, %v), want (0, nil)", dc.name, v, err)
		}
	}

	for _, dc := range allDecoderCases(zero9) {
		if v, err := dc.dec.Int16(); err != nil || v != 0 {
			t.Fatalf("%s zero9 Int16 = (%d, %v), want (0, nil)", dc.name, v, err)
		}
	}

	for _, dc := range allDecoderCases(zero9) {
		if v, err := dc.dec.Float64(); err != nil || math.Float64bits(v) != 0 {
			t.Fatalf("%s zero9 Float64 = (%v, %v), want (0, nil)", dc.name, v, err)
		}
	}

	for _, dc := range allDecoderCases(zero9) {
		if v, err := dc.dec.Float32(); err != nil || math.Float32bits(v) != 0 {
			t.Fatalf("%s zero9 Float32 = (%v, %v), want (0, nil)", dc.name, v, err)
		}
	}

	// 9-byte all-0xff: [0xff x 8, 0xff] == math.MaxUint64 / int64(-1)
	max9 := []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	for _, dc := range allDecoderCases(max9) {
		if v, err := dc.dec.Uint64(); err != nil || v != math.MaxUint64 {
			t.Fatalf("%s max9 Uint64 = (%x, %v), want (MaxUint64, nil)", dc.name, v, err)
		}
	}

	for _, dc := range allDecoderCases(max9) {
		if v, err := dc.dec.Int64(); err != nil || v != -1 {
			t.Fatalf("%s max9 Int64 = (%d, %v), want (-1, nil)", dc.name, v, err)
		}
	}

	for _, dc := range allDecoderCases(max9) {
		if v, err := dc.dec.Int(); err != nil || v != -1 {
			t.Fatalf("%s max9 Int = (%d, %v), want (-1, nil)", dc.name, v, err)
		}
	}

	for _, dc := range allDecoderCases(max9) {
		if v, err := dc.dec.Int32(); err != nil || v != -1 {
			t.Fatalf("%s max9 Int32 = (%d, %v), want (-1, nil)", dc.name, v, err)
		}
	}

	for _, dc := range allDecoderCases(max9) {
		if v, err := dc.dec.Int16(); err != nil || v != -1 {
			t.Fatalf("%s max9 Int16 = (%d, %v), want (-1, nil)", dc.name, v, err)
		}
	}

	for _, dc := range allDecoderCases(max9) {
		if v, err := dc.dec.Float64(); err != nil || math.Float64bits(v) != math.MaxUint64 {
			t.Fatalf("%s max9 Float64 = (%x, %v), want (MaxUint64 bits, nil)", dc.name, math.Float64bits(v), err)
		}
	}

	for _, dc := range allDecoderCases(max9) {
		if _, err := dc.dec.Uint16(); !errors.Is(err, ErrOverflow) {
			t.Fatalf("%s max9 Uint16 err = %v, want ErrOverflow", dc.name, err)
		}
	}

	for _, dc := range allDecoderCases(max9) {
		if _, err := dc.dec.Uint32(); !errors.Is(err, ErrOverflow) {
			t.Fatalf("%s max9 Uint32 err = %v, want ErrOverflow", dc.name, err)
		}
	}

	for _, dc := range allDecoderCases(max9) {
		if _, err := dc.dec.Float32(); !errors.Is(err, ErrOverflow) {
			t.Fatalf("%s max9 Float32 err = %v, want ErrOverflow", dc.name, err)
		}
	}

	// Exact boundary and overflow cases for Uint16, Uint32, Float32
	for _, raw := range []uint64{0, 1, math.MaxUint16} {
		wire := encodeUint64(nil, raw)
		for _, dc := range allDecoderCases(wire) {
			got, err := dc.dec.Uint16()
			if err != nil || got != uint16(raw) {
				t.Fatalf("%s Uint16(%d) = (%d, %v)", dc.name, raw, got, err)
			}
		}
	}

	for _, raw := range []uint64{math.MaxUint16 + 1, math.MaxUint32, math.MaxUint64} {
		wire := encodeUint64(nil, raw)
		for _, dc := range allDecoderCases(wire) {
			if _, err := dc.dec.Uint16(); !errors.Is(err, ErrOverflow) {
				t.Fatalf("%s Uint16(%d) err = %v, want ErrOverflow", dc.name, raw, err)
			}
		}
	}

	for _, raw := range []uint64{0, 1, math.MaxUint32} {
		wire := encodeUint64(nil, raw)
		for _, dc := range allDecoderCases(wire) {
			got, err := dc.dec.Uint32()
			if err != nil || got != uint32(raw) {
				t.Fatalf("%s Uint32(%d) = (%d, %v)", dc.name, raw, got, err)
			}
		}

		for _, dc := range allDecoderCases(wire) {
			got, err := dc.dec.Float32()
			if err != nil || math.Float32bits(got) != uint32(raw) {
				t.Fatalf("%s Float32(%#x) = (%#x, %v)", dc.name, raw, math.Float32bits(got), err)
			}
		}
	}

	for _, raw := range []uint64{uint64(math.MaxUint32) + 1, math.MaxUint64} {
		wire := encodeUint64(nil, raw)
		for _, dc := range allDecoderCases(wire) {
			if _, err := dc.dec.Uint32(); !errors.Is(err, ErrOverflow) {
				t.Fatalf("%s Uint32(%d) err = %v, want ErrOverflow", dc.name, raw, err)
			}
		}

		for _, dc := range allDecoderCases(wire) {
			if _, err := dc.dec.Float32(); !errors.Is(err, ErrOverflow) {
				t.Fatalf("%s Float32(%d) err = %v, want ErrOverflow", dc.name, raw, err)
			}
		}
	}

	// Exact boundary and overflow cases for Int16, Int32
	for _, raw := range []int64{math.MinInt16, -1, 0, 1, math.MaxInt16} {
		wire := encodeInt64(nil, raw)
		for _, dc := range allDecoderCases(wire) {
			got, err := dc.dec.Int16()
			if err != nil || got != int16(raw) {
				t.Fatalf("%s Int16(%d) = (%d, %v)", dc.name, raw, got, err)
			}
		}
	}

	for _, raw := range []int64{math.MinInt64, math.MinInt32, math.MinInt16 - 1, math.MaxInt16 + 1, math.MaxInt32, math.MaxInt64} {
		wire := encodeInt64(nil, raw)
		for _, dc := range allDecoderCases(wire) {
			if _, err := dc.dec.Int16(); !errors.Is(err, ErrOverflow) {
				t.Fatalf("%s Int16(%d) err = %v, want ErrOverflow", dc.name, raw, err)
			}
		}
	}

	for _, raw := range []int64{math.MinInt32, -1, 0, 1, math.MaxInt32} {
		wire := encodeInt64(nil, raw)
		for _, dc := range allDecoderCases(wire) {
			got, err := dc.dec.Int32()
			if err != nil || got != int32(raw) {
				t.Fatalf("%s Int32(%d) = (%d, %v)", dc.name, raw, got, err)
			}
		}
	}

	for _, raw := range []int64{math.MinInt64, int64(math.MinInt32) - 1, int64(math.MaxInt32) + 1, math.MaxInt64} {
		wire := encodeInt64(nil, raw)
		for _, dc := range allDecoderCases(wire) {
			if _, err := dc.dec.Int32(); !errors.Is(err, ErrOverflow) {
				t.Fatalf("%s Int32(%d) err = %v, want ErrOverflow", dc.name, raw, err)
			}
		}
	}

	// Uint / Int platform boundary + 32-bit overflow verification
	for _, raw := range []uint{0, 1, math.MaxUint} {
		wire := encodeUint(nil, raw)
		for _, dc := range allDecoderCases(wire) {
			got, err := dc.dec.Uint()
			if err != nil || got != raw {
				t.Fatalf("%s Uint(%d) = (%d, %v)", dc.name, raw, got, err)
			}
		}
	}

	for _, raw := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
		wire := encodeInt(nil, raw)
		for _, dc := range allDecoderCases(wire) {
			got, err := dc.dec.Int()
			if err != nil || got != raw {
				t.Fatalf("%s Int(%d) = (%d, %v)", dc.name, raw, got, err)
			}
		}
	}

	if strconv.IntSize == 32 {
		for _, raw := range []uint64{uint64(math.MaxUint32) + 1, math.MaxUint64} {
			wire := encodeUint64(nil, raw)
			for _, dc := range allDecoderCases(wire) {
				if _, err := dc.dec.Uint(); !errors.Is(err, ErrOverflow) {
					t.Fatalf("32-bit %s Uint(%d) err = %v, want ErrOverflow", dc.name, raw, err)
				}
			}
		}

		for _, raw := range []int64{math.MinInt64, int64(math.MinInt32) - 1, int64(math.MaxInt32) + 1, math.MaxInt64} {
			wire := encodeInt64(nil, raw)
			for _, dc := range allDecoderCases(wire) {
				if _, err := dc.dec.Int(); !errors.Is(err, ErrOverflow) {
					t.Fatalf("32-bit %s Int(%d) err = %v, want ErrOverflow", dc.name, raw, err)
				}
			}
		}
	}
}

func TestNilClosedAndShortWriteLifecycle(t *testing.T) {
	var rec fullRecord

	// Decoder.Bytes(nil) across all paths
	for _, dc := range allDecoderCases(encodeBytes(nil, []byte("hello"))) {
		if err := dc.dec.Bytes(nil); !errors.Is(err, ErrNilTarget) {
			t.Fatalf("%s Bytes(nil) = %v, want ErrNilTarget", dc.name, err)
		}
	}

	// Decoder.Decode(nil) and nil *Decoder
	for _, dc := range allDecoderCases([]byte{1, 2, 3}) {
		if err := dc.dec.Decode(nil); !errors.Is(err, ErrNilTarget) {
			t.Fatalf("%s Decode(nil) = %v, want ErrNilTarget", dc.name, err)
		}
	}
	var nilDec *Decoder
	if err := nilDec.Decode(&rec); !errors.Is(err, ErrIsClosed) {
		t.Fatalf("(*Decoder)(nil).Decode(&rec) = %v, want ErrIsClosed", err)
	}
	if err := nilDec.Decode(nil); !errors.Is(err, ErrIsClosed) {
		t.Fatalf("(*Decoder)(nil).Decode(nil) = %v, want ErrIsClosed", err)
	}

	// Encoder.Encode(nil) and nil *Encoder
	if err := newEncoder(nil).Encode(nil); !errors.Is(err, ErrNilValue) {
		t.Fatalf("Encoder.Encode(nil) = %v, want ErrNilValue", err)
	}
	var nilEnc *Encoder
	if err := nilEnc.Encode(&rec); !errors.Is(err, ErrIsClosed) {
		t.Fatalf("(*Encoder)(nil).Encode(&rec) = %v, want ErrIsClosed", err)
	}
	if err := nilEnc.Encode(nil); !errors.Is(err, ErrIsClosed) {
		t.Fatalf("(*Encoder)(nil).Encode(nil) = %v, want ErrIsClosed", err)
	}

	// Marshal / MarshalAppend / Unmarshal nil handling
	if bs, err := Marshal(nil); !errors.Is(err, ErrNilValue) || bs != nil {
		t.Fatalf("Marshal(nil) = (%v, %v), want (nil, ErrNilValue)", bs, err)
	}
	if bs, err := MarshalAppend(nil, nil); !errors.Is(err, ErrNilValue) || bs != nil {
		t.Fatalf("MarshalAppend(nil, nil) = (%v, %v), want (nil, ErrNilValue)", bs, err)
	}
	if bs, err := MarshalAppend(nil, make([]byte, 0, 16)); !errors.Is(err, ErrNilValue) || bs != nil {
		t.Fatalf("MarshalAppend(nil, cap16) = (%v, %v), want (nil, ErrNilValue)", bs, err)
	}
	if err := Unmarshal(nil, nil); !errors.Is(err, ErrNilTarget) {
		t.Fatalf("Unmarshal(nil, nil) = %v, want ErrNilTarget", err)
	}
	if err := Unmarshal([]byte{1, 2, 3}, nil); !errors.Is(err, ErrNilTarget) {
		t.Fatalf("Unmarshal(data, nil) = %v, want ErrNilTarget", err)
	}

	// NewReader(nil), typed-nil (*bytes.Reader)(nil), nil *Reader, double Reader.Close()
	for _, nr := range []struct {
		name string
		r    *Reader
	}{
		{"NewReader(nil)", NewReader(nil)},
		{"NewReader((*bytes.Reader)(nil))", NewReader((*bytes.Reader)(nil))},
		{"(*Reader)(nil)", nil},
	} {
		if err := nr.r.Decode(&rec); !errors.Is(err, ErrIsClosed) {
			t.Fatalf("%s.Decode = %v, want ErrIsClosed", nr.name, err)
		}
		if err := nr.r.Close(); !errors.Is(err, ErrIsClosed) {
			t.Fatalf("%s.Close = %v, want ErrIsClosed", nr.name, err)
		}
	}

	if _, err := newDecoder((*bytes.Reader)(nil)).Uint8(); err != io.EOF {
		t.Fatalf("newDecoder((*bytes.Reader)(nil)).Uint8() = %v, want io.EOF", err)
	}

	openReader := NewReader(bytes.NewReader([]byte{1}))
	if err := openReader.Decode(nil); !errors.Is(err, ErrNilTarget) {
		t.Fatalf("open Reader.Decode(nil) = %v, want ErrNilTarget", err)
	}
	if err := openReader.Close(); err != nil {
		t.Fatalf("first Reader.Close() = %v", err)
	}
	if err := openReader.Close(); !errors.Is(err, ErrIsClosed) {
		t.Fatalf("second Reader.Close() = %v, want ErrIsClosed", err)
	}
	if err := openReader.Decode(&rec); !errors.Is(err, ErrIsClosed) {
		t.Fatalf("closed Reader.Decode(&rec) = %v, want ErrIsClosed", err)
	}
	if err := openReader.Decode(nil); !errors.Is(err, ErrIsClosed) {
		t.Fatalf("closed Reader.Decode(nil) = %v, want ErrIsClosed", err)
	}

	// Nil *Writer and closed Writer lifecycle
	var nilWriter *Writer
	nilWriter.Reset()
	if err := nilWriter.Encode(&rec); !errors.Is(err, ErrIsClosed) {
		t.Fatalf("nil Writer.Encode = %v, want ErrIsClosed", err)
	}
	if n, err := nilWriter.WriteTo(&bytes.Buffer{}); !errors.Is(err, ErrIsClosed) || n != 0 {
		t.Fatalf("nil Writer.WriteTo = (%d, %v), want (0, ErrIsClosed)", n, err)
	}
	if bs := nilWriter.Bytes(); bs != nil {
		t.Fatalf("nil Writer.Bytes = %v, want nil", bs)
	}
	if n := nilWriter.Written(); n != 0 {
		t.Fatalf("nil Writer.Written = %d, want 0", n)
	}
	if err := nilWriter.Close(); !errors.Is(err, ErrIsClosed) {
		t.Fatalf("nil Writer.Close = %v, want ErrIsClosed", err)
	}

	var outBuf bytes.Buffer
	w := NewWriter(&outBuf)
	if err := w.Encode(nil); !errors.Is(err, ErrNilValue) {
		t.Fatalf("Writer.Encode(nil) = %v, want ErrNilValue", err)
	}
	if n, err := w.WriteTo(nil); !errors.Is(err, ErrNilWriter) || n != 0 {
		t.Fatalf("Writer.WriteTo(nil) = (%d, %v), want (0, ErrNilWriter)", n, err)
	}
	if n, err := w.WriteTo(&bytes.Buffer{}); err != nil || n != 0 {
		t.Fatalf("empty Writer.WriteTo = (%d, %v), want (0, nil)", n, err)
	}
	sample := fullRecord{Str: "hello", Bytes: []byte("world"), Bool: true}
	if err := w.Encode(&sample); err != nil {
		t.Fatalf("Writer.Encode(sample) = %v", err)
	}
	expectedWritten := int64(outBuf.Len())
	if w.Written() != expectedWritten || expectedWritten == 0 {
		t.Fatalf("Writer.Written() = %d, buf.Len = %d", w.Written(), outBuf.Len())
	}
	if err := w.Close(); err != nil {
		t.Fatalf("first Writer.Close() = %v", err)
	}
	if err := w.Close(); !errors.Is(err, ErrIsClosed) {
		t.Fatalf("second Writer.Close() = %v, want ErrIsClosed", err)
	}
	w.Reset()
	if bs := w.Bytes(); bs != nil {
		t.Fatalf("closed Writer.Bytes() = %v, want nil", bs)
	}
	if n := w.Written(); n != expectedWritten {
		t.Fatalf("closed Writer.Written() = %d, want %d", n, expectedWritten)
	}
	if n, err := w.WriteTo(nil); !errors.Is(err, ErrIsClosed) || n != 0 {
		t.Fatalf("closed Writer.WriteTo(nil) = (%d, %v), want (0, ErrIsClosed)", n, err)
	}
	if n, err := w.WriteTo(&outBuf); !errors.Is(err, ErrIsClosed) || n != 0 {
		t.Fatalf("closed Writer.WriteTo(&buf) = (%d, %v), want (0, ErrIsClosed)", n, err)
	}
	if err := w.Encode(&sample); !errors.Is(err, ErrIsClosed) {
		t.Fatalf("closed Writer.Encode = %v, want ErrIsClosed", err)
	}

	// Short-write io.Writer on streaming Writer and buffered WriteTo
	sw := &shortWriter{limit: 2}
	swWriter := NewWriter(sw)
	if err := swWriter.Encode(&fullRecord{Str: "abcdef", Bytes: []byte("123456")}); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short-write Writer.Encode = %v, want io.ErrShortWrite", err)
	}
	if swWriter.Written() == 0 {
		t.Fatalf("short-write Writer.Written() = 0, want > 0 partial progress")
	}

	bufWriter := NewWriter(nil)
	if err := bufWriter.Encode(&sample); err != nil {
		t.Fatalf("buffered Writer.Encode = %v", err)
	}
	totalLen := len(bufWriter.Bytes())
	sw2 := &shortWriter{limit: 3}
	if n, err := bufWriter.WriteTo(sw2); !errors.Is(err, io.ErrShortWrite) || n != 3 {
		t.Fatalf("buffered WriteTo short-write = (%d, %v), want (3, io.ErrShortWrite)", n, err)
	}
	if len(bufWriter.Bytes()) != totalLen {
		t.Fatalf("failed WriteTo mutated buffered length: got %d, want %d", len(bufWriter.Bytes()), totalLen)
	}
	var dest bytes.Buffer
	if n, err := bufWriter.WriteTo(&dest); err != nil || n != int64(totalLen) {
		t.Fatalf("recovery WriteTo = (%d, %v), want (%d, nil)", n, err, totalLen)
	}
	if bufWriter.Written() != int64(totalLen) || len(bufWriter.Bytes()) != 0 {
		t.Fatalf("post-WriteTo state: written=%d len(Bytes)=%d", bufWriter.Written(), len(bufWriter.Bytes()))
	}

	// Custom writer error preservation
	errWriteFail := errors.New("disk full")
	ew := &errWriter{written: 1, err: errWriteFail}
	if err := NewWriter(ew).Encode(&sample); !errors.Is(err, errWriteFail) {
		t.Fatalf("errWriter Writer.Encode = %v, want %v", err, errWriteFail)
	}
	bw2 := NewWriter(nil)
	if err := bw2.Encode(&sample); err != nil {
		t.Fatalf("buffered Writer.Encode = %v", err)
	}
	if n, err := bw2.WriteTo(ew); !errors.Is(err, errWriteFail) || n != 1 {
		t.Fatalf("errWriter WriteTo = (%d, %v), want (1, %v)", n, err, errWriteFail)
	}
}

func TestBoolAllByteValues(t *testing.T) {
	for b := 0; b <= 255; b++ {
		want := b == 1
		raw := []byte{byte(b)}
		for _, dc := range allDecoderCases(raw) {
			got, err := dc.dec.Bool()
			if err != nil {
				t.Fatalf("%s Bool(0x%02x) error = %v", dc.name, b, err)
			}
			if got != want {
				t.Fatalf("%s Bool(0x%02x) = %v, want %v", dc.name, b, got, want)
			}
		}
	}
}

func TestTrailingBytesAliasingAndFraming(t *testing.T) {
	t.Run("mmap_aliasing_isolation", func(t *testing.T) {
		largeStr := strings.Repeat("enkodo-mmap-isolation-", 250) // > 4 KiB
		largeBytes := makePattern(5000)
		orig := fullRecord{
			U:     42,
			U64:   math.MaxUint64,
			I:     -99,
			I64:   math.MinInt64,
			F32:   1.5,
			F64:   -2.25,
			Bool:  true,
			Str:   largeStr,
			Bytes: append([]byte(nil), largeBytes...),
		}

		wire, err := Marshal(&orig)
		if err != nil {
			t.Fatal(err)
		}
		// Append trailing garbage after valid record to test trailing bytes handling too.
		withTrailing := append(append([]byte(nil), wire...), 0xde, 0xad, 0xbe, 0xef)

		var dec fullRecord
		dec.Bytes = make([]byte, 0, len(largeBytes)+8) // test preallocated capacity path too
		if err = Unmarshal(withTrailing, &dec); err != nil {
			t.Fatalf("Unmarshal with trailing bytes error: %v", err)
		}
		for i := range withTrailing {
			withTrailing[i] ^= 0xff
		}

		if !dec.equal(&orig) {
			t.Fatalf("decoded record mutated or mismatched after overwriting input buffer")
		}

		// Also verify direct Decoder.Bytes / Decoder.String isolation on slice & *bytes.Reader.
		strWire := encodeString(nil, largeStr)
		for _, dc := range allDecoderCases(append([]byte(nil), strWire...)) {
			var got string
			if got, err = dc.dec.String(); err != nil {
				t.Fatalf("%s String() error: %v", dc.name, err)
			}
			if got != largeStr {
				t.Fatalf("%s String() mismatch", dc.name)
			}
		}

		sliceBuf := append([]byte(nil), strWire...)
		sd := Decoder{buf: sliceBuf}
		var gotStr string
		if gotStr, err = sd.String(); err != nil {
			t.Fatal(err)
		}
		for i := range sliceBuf {
			sliceBuf[i] = 'X'
		}

		if gotStr != largeStr {
			t.Fatalf("Decoder.String() aliased input slice")
		}

		bytesWire := encodeBytes(nil, largeBytes)
		sliceBuf2 := append([]byte(nil), bytesWire...)
		sd2 := Decoder{buf: sliceBuf2}
		var gotBytes []byte
		if err = sd2.Bytes(&gotBytes); err != nil {
			t.Fatal(err)
		}
		for i := range sliceBuf2 {
			sliceBuf2[i] ^= 0xff
		}

		if !bytes.Equal(gotBytes, largeBytes) {
			t.Fatalf("Decoder.Bytes() aliased input slice")
		}
	})

	t.Run("sequential_multi_record_framing", func(t *testing.T) {
		records := []fullRecord{
			{},
			{U8: 1, I8: -1, Bool: true, Str: "", Bytes: []byte{}},
			{U: 127, U16: math.MaxUint16, U32: math.MaxUint32, U64: math.MaxUint64, I: -128, I16: math.MinInt16, I32: math.MinInt32, I64: math.MinInt64, F32: float32(math.Inf(1)), F64: math.NaN(), Bool: false, Str: "alpha", Bytes: []byte{0x00, 0x80, 0xff}},
			{Str: strings.Repeat("chunked-", 600), Bytes: makePattern(4097), Bool: true, F32: float32(math.Copysign(0, -1)), F64: math.SmallestNonzeroFloat64},
			{Str: "short", Bytes: makePattern(16385), U16: 42, I32: 123456789},
			{U: math.MaxUint, I: math.MaxInt, Bool: true, Str: "end"},
		}

		var stream bytes.Buffer
		w := NewWriter(&stream)
		for i := range records {
			if err := w.Encode(&records[i]); err != nil {
				t.Fatalf("Encode record %d: %v", i, err)
			}
		}

		if w.Written() != int64(stream.Len()) {
			t.Fatalf("Written() = %d, stream.Len() = %d", w.Written(), stream.Len())
		}

		// Also verify buffered Writer + WriteTo produces identical framed stream.
		bw := NewWriter(nil)
		for i := range records {
			if err := bw.Encode(&records[i]); err != nil {
				t.Fatalf("buffered Encode record %d: %v", i, err)
			}
		}

		var stream2 bytes.Buffer
		if n, err := bw.WriteTo(&stream2); err != nil || n != int64(stream.Len()) {
			t.Fatalf("WriteTo = (%d, %v), want (%d, nil)", n, err, stream.Len())
		}
		if !bytes.Equal(stream.Bytes(), stream2.Bytes()) {
			t.Fatalf("streaming vs buffered Writer wire mismatch")
		}

		wire := stream.Bytes()
		readers := []struct {
			name string
			r    *Reader
		}{
			{"bytes.Reader", NewReader(bytes.NewReader(wire))},
			{"bytes.Buffer", NewReader(bytes.NewBuffer(wire))},
			{"io.Reader", NewReader(plainReader{bytes.NewReader(wire)})},
			{"trickle", NewReader(&trickleReader{r: bytes.NewReader(wire)})},
		}

		for _, tc := range readers {
			var decoded fullRecord
			for i := range records {
				if err := tc.r.Decode(&decoded); err != nil {
					t.Fatalf("%s Decode record %d error: %v", tc.name, i, err)
				}
				if !decoded.equal(&records[i]) {
					t.Fatalf("%s record %d mismatch", tc.name, i)
				}
			}

			if err := tc.r.Decode(&decoded); err != io.EOF {
				t.Fatalf("%s post-EOF Decode = %v, want io.EOF", tc.name, err)
			}
		}
	})
}
