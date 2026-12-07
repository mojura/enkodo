package enkodo

import (
	"bytes"
	"io"
	"math"
	"testing"
)

type plainReader struct {
	r io.Reader
}

func (p plainReader) Read(b []byte) (int, error) {
	return p.r.Read(b)
}

func TestVarintBoundaryWireFormatAndAllDecoders(t *testing.T) {
	values := []uint64{
		0, 1,
		1<<7 - 2, 1<<7 - 1, 1 << 7,
		1<<14 - 2, 1<<14 - 1, 1 << 14,
		1<<21 - 2, 1<<21 - 1, 1 << 21,
		1<<28 - 2, 1<<28 - 1, 1 << 28,
		1<<35 - 2, 1<<35 - 1, 1 << 35,
		1<<42 - 2, 1<<42 - 1, 1 << 42,
		1<<49 - 2, 1<<49 - 1, 1 << 49,
		1<<56 - 2, 1<<56 - 1, 1 << 56,
		math.MaxUint64 - 1, math.MaxUint64,
	}

	// Reference encoder matching original wire format thresholds
	refEncode := func(v uint64) []byte {
		switch {
		case v < 1<<7-1:
			return []byte{byte(v)}
		case v < 1<<14-1:
			return []byte{byte(v) | 0x80, byte(v >> 7)}
		case v < 1<<21-1:
			return []byte{byte(v) | 0x80, byte(v>>7) | 0x80, byte(v >> 14)}
		case v < 1<<28-1:
			return []byte{byte(v) | 0x80, byte(v>>7) | 0x80, byte(v>>14) | 0x80, byte(v >> 21)}
		case v < 1<<35-1:
			return []byte{byte(v) | 0x80, byte(v>>7) | 0x80, byte(v>>14) | 0x80, byte(v>>21) | 0x80, byte(v >> 28)}
		case v < 1<<42-1:
			return []byte{byte(v) | 0x80, byte(v>>7) | 0x80, byte(v>>14) | 0x80, byte(v>>21) | 0x80, byte(v>>28) | 0x80, byte(v >> 35)}
		case v < 1<<49-1:
			return []byte{byte(v) | 0x80, byte(v>>7) | 0x80, byte(v>>14) | 0x80, byte(v>>21) | 0x80, byte(v>>28) | 0x80, byte(v>>35) | 0x80, byte(v >> 42)}
		case v < 1<<56-1:
			return []byte{byte(v) | 0x80, byte(v>>7) | 0x80, byte(v>>14) | 0x80, byte(v>>21) | 0x80, byte(v>>28) | 0x80, byte(v>>35) | 0x80, byte(v>>42) | 0x80, byte(v >> 49)}
		default:
			return []byte{byte(v) | 0x80, byte(v>>7) | 0x80, byte(v>>14) | 0x80, byte(v>>21) | 0x80, byte(v>>28) | 0x80, byte(v>>35) | 0x80, byte(v>>42) | 0x80, byte(v>>49) | 0x80, byte(v >> 56)}
		}
	}

	var all []byte
	for _, v := range values {
		got := encodeUint64(nil, v)
		want := refEncode(v)
		if !bytes.Equal(got, want) {
			t.Fatalf("wire mismatch for %d: got %x, want %x", v, got, want)
		}
		all = append(all, got...)

		// Test single-value decode at end-of-buffer (<9 bytes) for slice mode
		sd := Decoder{buf: got}
		sv, err := sd.Uint64()
		if err != nil || sv != v {
			t.Fatalf("slice decode single %d: got (%d, %v)", v, sv, err)
		}
		if _, err = sd.Uint64(); err != io.EOF {
			t.Fatalf("slice decode EOF after %d: got %v", v, err)
		}
	}

	decoders := []struct {
		name string
		dec  *Decoder
	}{
		{"slice", &Decoder{buf: all}},
		{"bytes.Reader", newDecoder(bytes.NewReader(all))},
		{"bytes.Buffer", newDecoder(bytes.NewBuffer(all))},
		{"bufio.Reader", newDecoder(plainReader{bytes.NewReader(all)})},
	}

	for _, tc := range decoders {
		for _, want := range values {
			got, err := tc.dec.Uint64()
			if err != nil {
				t.Fatalf("%s decode %d: unexpected error %v", tc.name, want, err)
			}
			if got != want {
				t.Fatalf("%s decode: got %d, want %d", tc.name, got, want)
			}
		}

		if _, err := tc.dec.Uint64(); err != io.EOF {
			t.Fatalf("%s trailing EOF: got %v", tc.name, err)
		}
	}
}

func TestMarshalUnmarshalAndBufferIsolation(t *testing.T) {
	orig := makeTestStruct()

	bs, err := Marshal(&orig)
	if err != nil {
		t.Fatal(err)
	}

	prealloc := make([]byte, 0, 256)
	bs2, err := MarshalAppend(&orig, prealloc)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bs, bs2) {
		t.Fatalf("Marshal vs MarshalAppend mismatch")
	}

	var decoded testStruct
	if err = Unmarshal(bs, &decoded); err != nil {
		t.Fatal(err)
	}
	if !orig.isMatch(&decoded) || !bytes.Equal(orig.Bytes, decoded.Bytes) {
		t.Fatalf("Unmarshal mismatch: got %+v, want %+v", decoded, orig)
	}

	// Mutate input buffer and verify decoded String and Bytes are isolated
	for i := range bs {
		bs[i] ^= 0xff
	}

	if decoded.Str != orig.Str {
		t.Fatalf("decoded.Str aliased input buffer: got %q, want %q", decoded.Str, orig.Str)
	}
	if !bytes.Equal(decoded.Bytes, orig.Bytes) {
		t.Fatalf("decoded.Bytes aliased input buffer: got %q, want %q", decoded.Bytes, orig.Bytes)
	}
}

func TestDecoderErrors(t *testing.T) {
	// Truncated 9-byte varint at every length 0..8
	full := encodeUint64(nil, math.MaxUint64)
	for n := 0; n < len(full); n++ {
		want := io.EOF
		if n > 0 {
			want = io.ErrUnexpectedEOF
		}
		trunc := full[:n]
		for _, d := range []*Decoder{
			{buf: trunc},
			newDecoder(bytes.NewReader(trunc)),
			newDecoder(bytes.NewBuffer(trunc)),
			newDecoder(plainReader{bytes.NewReader(trunc)}),
		} {
			if _, err := d.Uint64(); err != want {
				t.Fatalf("truncated len=%d: got %v, want %v", n, err, want)
			}
		}
	}

	// Negative length for Bytes and String
	neg := encodeInt(nil, -1)
	for _, d := range []*Decoder{
		{buf: neg},
		newDecoder(bytes.NewReader(neg)),
		newDecoder(plainReader{bytes.NewReader(neg)}),
	} {
		var out []byte
		if err := d.Bytes(&out); err != ErrInvalidLength {
			t.Fatalf("negative Bytes length: got %v, want ErrInvalidLength", err)
		}
	}

	for _, d := range []*Decoder{
		{buf: neg},
		newDecoder(bytes.NewReader(neg)),
		newDecoder(plainReader{bytes.NewReader(neg)}),
	} {
		if _, err := d.String(); err != ErrInvalidLength {
			t.Fatalf("negative String length: got %v, want ErrInvalidLength", err)
		}
	}

	// Truncated payload for Bytes and String
	shortPayload := append(encodeInt(nil, 10), "abc"...)
	for _, d := range []*Decoder{
		{buf: shortPayload},
		newDecoder(bytes.NewReader(shortPayload)),
		newDecoder(plainReader{bytes.NewReader(shortPayload)}),
	} {
		var out []byte
		if err := d.Bytes(&out); err != io.ErrUnexpectedEOF {
			t.Fatalf("truncated Bytes payload: got %v, want ErrUnexpectedEOF", err)
		}
	}

	for _, d := range []*Decoder{
		{buf: shortPayload},
		newDecoder(bytes.NewReader(shortPayload)),
		newDecoder(plainReader{bytes.NewReader(shortPayload)}),
	} {
		if _, err := d.String(); err != io.ErrUnexpectedEOF {
			t.Fatalf("truncated String payload: got %v, want ErrUnexpectedEOF", err)
		}
	}
}

func TestWriterReaderCloseAndWritten(t *testing.T) {
	var buf bytes.Buffer
	w := NewWriter(&buf)
	orig := makeTestStruct()
	if err := w.Encode(&orig); err != nil {
		t.Fatal(err)
	}
	if w.Written() != int64(buf.Len()) {
		t.Fatalf("Written() = %d, want %d", w.Written(), buf.Len())
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := w.Encode(&orig); err != ErrIsClosed {
		t.Fatalf("closed Writer.Encode: got %v, want ErrIsClosed", err)
	}

	r := NewReader(bytes.NewReader(buf.Bytes()))
	var dec testStruct
	if err := r.Decode(&dec); err != nil {
		t.Fatal(err)
	}
	if !orig.isMatch(&dec) {
		t.Fatalf("Reader decode mismatch")
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if err := r.Decode(&dec); err != ErrIsClosed {
		t.Fatalf("closed Reader.Decode: got %v, want ErrIsClosed", err)
	}
}
