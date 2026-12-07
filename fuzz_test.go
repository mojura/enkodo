package enkodo

import (
	"bytes"
	"errors"
	"io"
	"math"
	"strings"
	"testing"
)

func checkPrimDecode[T any](
	t *testing.T,
	name string,
	data []byte,
	decFn func(*Decoder) (T, error),
	encFn func([]byte, T) []byte,
	eqFn func(a, b T) bool,
) {
	t.Helper()

	bufCopy := append([]byte(nil), data...)
	dSlice := &Decoder{buf: bufCopy}
	dBR := newDecoder(bytes.NewReader(data))
	dIO := newDecoder(plainReader{bytes.NewReader(data)})

	v1, err1 := decFn(dSlice)
	v2, err2 := decFn(dBR)
	v3, err3 := decFn(dIO)

	if !errors.Is(err1, err2) || !errors.Is(err1, err3) {
		t.Fatalf("%s error mismatch: slice=%v br=%v io=%v", name, err1, err2, err3)
	}
	if err1 != nil {
		return
	}
	if !eqFn(v1, v2) || !eqFn(v1, v3) {
		t.Fatalf("%s value mismatch across decoders: slice=%v br=%v io=%v", name, v1, v2, v3)
	}

	// Mutate the slice decoder's backing buffer and ensure v1 is isolated.
	for i := range bufCopy {
		bufCopy[i] ^= 0xff
	}

	if !eqFn(v1, v2) {
		t.Fatalf("%s decoded value aliased input slice after mutation", name)
	}

	// Re-encode and decode round-trip check.
	reencoded := encFn(nil, v1)
	rt, rtErr := decFn(&Decoder{buf: reencoded})
	if rtErr != nil {
		t.Fatalf("%s re-decode failed: %v", name, rtErr)
	}
	if !eqFn(v1, rt) {
		t.Fatalf("%s round-trip mismatch: got %v, want %v", name, rt, v1)
	}
}

func FuzzDecode(f *testing.F) {
	sample := fullRecord{
		U:     12345,
		U8:    0xfe,
		U16:   math.MaxUint16,
		U32:   math.MaxUint32,
		U64:   math.MaxUint64,
		I:     -12345,
		I8:    math.MinInt8,
		I16:   math.MinInt16,
		I32:   math.MinInt32,
		I64:   math.MinInt64,
		F32:   3.5,
		F64:   -9.25,
		Bool:  true,
		Str:   "hello fuzz",
		Bytes: []byte{1, 2, 3, 4},
	}
	validWire, err := Marshal(&sample)
	if err != nil {
		f.Fatal(err)
	}

	f.Add([]byte{})
	f.Add(validWire)
	f.Add([]byte{0x00})
	f.Add([]byte{0x01})
	f.Add([]byte{0x02})
	f.Add([]byte{0xff})
	f.Add([]byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80})
	f.Add([]byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x00})
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff})
	f.Add(encodeInt(nil, -1))
	f.Add(encodeInt(nil, 1<<30))
	f.Add(encodeInt(nil, math.MaxInt))
	f.Add(append(encodeInt(nil, 10), "abc"...))

	f.Fuzz(func(t *testing.T, data []byte) {
		checkPrimDecode(t, "Uint", data, (*Decoder).Uint, encodeUint, func(a, b uint) bool { return a == b })
		checkPrimDecode(t, "Uint8", data, (*Decoder).Uint8, encodeUint8, func(a, b uint8) bool { return a == b })
		checkPrimDecode(t, "Uint16", data, (*Decoder).Uint16, encodeUint16, func(a, b uint16) bool { return a == b })
		checkPrimDecode(t, "Uint32", data, (*Decoder).Uint32, encodeUint32, func(a, b uint32) bool { return a == b })
		checkPrimDecode(t, "Uint64", data, (*Decoder).Uint64, encodeUint64, func(a, b uint64) bool { return a == b })
		checkPrimDecode(t, "Int", data, (*Decoder).Int, encodeInt, func(a, b int) bool { return a == b })
		checkPrimDecode(t, "Int8", data, (*Decoder).Int8, encodeInt8, func(a, b int8) bool { return a == b })
		checkPrimDecode(t, "Int16", data, (*Decoder).Int16, encodeInt16, func(a, b int16) bool { return a == b })
		checkPrimDecode(t, "Int32", data, (*Decoder).Int32, encodeInt32, func(a, b int32) bool { return a == b })
		checkPrimDecode(t, "Int64", data, (*Decoder).Int64, encodeInt64, func(a, b int64) bool { return a == b })
		checkPrimDecode(t, "Float32", data, (*Decoder).Float32, encodeFloat32, func(a, b float32) bool {
			return math.Float32bits(a) == math.Float32bits(b)
		})
		checkPrimDecode(t, "Float64", data, (*Decoder).Float64, encodeFloat64, func(a, b float64) bool {
			return math.Float64bits(a) == math.Float64bits(b)
		})
		checkPrimDecode(t, "Bool", data, (*Decoder).Bool, encodeBool, func(a, b bool) bool { return a == b })
		checkPrimDecode(t, "String", data, (*Decoder).String, encodeString, func(a, b string) bool { return a == b })
		checkPrimDecode(t, "Bytes", data, func(d *Decoder) ([]byte, error) {
			var out []byte
			err := d.Bytes(&out)
			return out, err
		}, encodeBytes, bytes.Equal)

		// Composite Decodee across Unmarshal, *bytes.Reader, and generic io.Reader.
		bufCopy := append([]byte(nil), data...)
		var r1, r2, r3 fullRecord
		err1 := Unmarshal(bufCopy, &r1)
		err2 := NewReader(bytes.NewReader(data)).Decode(&r2)
		err3 := NewReader(plainReader{bytes.NewReader(data)}).Decode(&r3)

		if !errors.Is(err1, err2) || !errors.Is(err1, err3) {
			t.Fatalf("fullRecord error mismatch: unmarshal=%v br=%v io=%v", err1, err2, err3)
		}
		if err1 != nil {
			return
		}
		if !r1.equal(&r2) || !r1.equal(&r3) {
			t.Fatalf("fullRecord decode mismatch across modes")
		}

		// Mutate input buffer and ensure decoded string/bytes remain isolated.
		for i := range bufCopy {
			bufCopy[i] ^= 0xff
		}

		if !r1.equal(&r2) {
			t.Fatalf("fullRecord aliased input buffer after mutation")
		}

		// Re-encode and decode round-trip.
		wire, err := Marshal(&r1)
		if err != nil {
			t.Fatalf("Marshal(r1) error: %v", err)
		}
		var rt fullRecord
		if err = Unmarshal(wire, &rt); err != nil {
			t.Fatalf("Unmarshal(reencoded) error: %v", err)
		}
		if !r1.equal(&rt) {
			t.Fatalf("fullRecord round-trip mismatch")
		}
	})
}

func FuzzRoundTrip(f *testing.F) {
	f.Add(uint64(0), int64(0), uint8(0), int8(0), uint16(0), int16(0), uint32(0), int32(0), float32(0), float64(0), false, "", []byte{})
	f.Add(
		uint64(math.MaxUint64), int64(math.MinInt64),
		uint8(math.MaxUint8), int8(math.MinInt8),
		uint16(math.MaxUint16), int16(math.MinInt16),
		uint32(math.MaxUint32), int32(math.MinInt32),
		float32(math.NaN()), math.Inf(-1),
		true, "hello enkodo", []byte{0x00, 0x80, 0xff},
	)
	f.Add(
		uint64(1<<56-1), int64(1<<42-1),
		uint8(1), int8(-1),
		uint16(1<<14), int16(math.MaxInt16),
		uint32(1<<28), int32(math.MaxInt32),
		float32(math.Copysign(0, -1)), math.SmallestNonzeroFloat64,
		true, strings.Repeat("chunk-", 700), makePattern(4097),
	)

	f.Fuzz(func(
		t *testing.T,
		u64 uint64, i64 int64,
		u8 uint8, i8 int8,
		u16 uint16, i16 int16,
		u32 uint32, i32 int32,
		f32 float32, f64 float64,
		b bool, s string, bs []byte,
	) {
		rec := fullRecord{
			U:     uint(u64),
			U8:    u8,
			U16:   u16,
			U32:   u32,
			U64:   u64,
			I:     int(i64),
			I8:    i8,
			I16:   i16,
			I32:   i32,
			I64:   i64,
			F32:   f32,
			F64:   f64,
			Bool:  b,
			Str:   s,
			Bytes: bs,
		}

		wireMarshal, err := Marshal(&rec)
		if err != nil {
			t.Fatalf("Marshal error: %v", err)
		}
		wireAppend, err := MarshalAppend(make([]byte, 0, 8), &rec)
		if err != nil {
			t.Fatalf("MarshalAppend error: %v", err)
		}
		prefix := []byte("HDR:")
		wirePrefixed, err := MarshalAppend(append([]byte(nil), prefix...), &rec)
		if err != nil {
			t.Fatalf("MarshalAppend(prefix) error: %v", err)
		}
		if !bytes.HasPrefix(wirePrefixed, prefix) || !bytes.Equal(wirePrefixed[len(prefix):], wireMarshal) {
			t.Fatalf("MarshalAppend(prefix) mismatch")
		}

		wNil := NewWriter(nil)
		if err = wNil.Encode(&rec); err != nil {
			t.Fatalf("Writer(nil).Encode error: %v", err)
		}
		wireWriterBuf := append([]byte(nil), wNil.Bytes()...)

		var streamBuf bytes.Buffer
		wStream := NewWriter(&streamBuf)
		if err = wStream.Encode(&rec); err != nil {
			t.Fatalf("Writer(buf).Encode error: %v", err)
		}
		wireStream := streamBuf.Bytes()
		if wStream.Written() != int64(len(wireStream)) {
			t.Fatalf("Writer.Written() = %d, want %d", wStream.Written(), len(wireStream))
		}

		var (
			writeToBuf bytes.Buffer
			n          int64
		)

		if n, err = wNil.WriteTo(&writeToBuf); err != nil || n != int64(len(wireMarshal)) {
			t.Fatalf("Writer.WriteTo = (%d, %v), want (%d, nil)", n, err, len(wireMarshal))
		}
		if wNil.Written() != int64(len(wireMarshal)) {
			t.Fatalf("buffered Writer.Written() = %d, want %d", wNil.Written(), len(wireMarshal))
		}

		if !bytes.Equal(wireMarshal, wireAppend) ||
			!bytes.Equal(wireMarshal, wireWriterBuf) ||
			!bytes.Equal(wireMarshal, wireStream) ||
			!bytes.Equal(wireMarshal, writeToBuf.Bytes()) {
			t.Fatalf("wire-format mismatch across Marshal/MarshalAppend/Writer paths")
		}

		// Unmarshal + buffer mutation isolation
		unmarshalBuf := append([]byte(nil), wireMarshal...)
		var gotUnmarshal fullRecord
		if err = Unmarshal(unmarshalBuf, &gotUnmarshal); err != nil {
			t.Fatalf("Unmarshal error: %v", err)
		}
		for i := range unmarshalBuf {
			unmarshalBuf[i] ^= 0xff
		}

		if !gotUnmarshal.equal(&rec) {
			t.Fatalf("Unmarshal mismatch or aliasing")
		}

		// Reader across *bytes.Reader, *bytes.Buffer, and plain io.Reader (2-record framing)
		doubleWire := append(append([]byte(nil), wireMarshal...), wireMarshal...)
		for _, tc := range []struct {
			name string
			r    *Reader
		}{
			{"bytes.Reader", NewReader(bytes.NewReader(doubleWire))},
			{"bytes.Buffer", NewReader(bytes.NewBuffer(doubleWire))},
			{"io.Reader", NewReader(plainReader{bytes.NewReader(doubleWire)})},
		} {
			var g1, g2, g3 fullRecord
			if err = tc.r.Decode(&g1); err != nil {
				t.Fatalf("%s Decode 1 error: %v", tc.name, err)
			}
			if err = tc.r.Decode(&g2); err != nil {
				t.Fatalf("%s Decode 2 error: %v", tc.name, err)
			}
			if !g1.equal(&rec) || !g2.equal(&rec) {
				t.Fatalf("%s Decode mismatch", tc.name)
			}
			if err = tc.r.Decode(&g3); err != io.EOF {
				t.Fatalf("%s Decode 3 = %v, want io.EOF", tc.name, err)
			}
		}
	})
}
