package enkodo

import (
	"bufio"
	"bytes"
	"io"
	"math"
)

func newDecoder(r io.Reader) *Decoder {
	var d Decoder
	d.init(r)
	return &d
}

//go:noinline
func wrapReader(r io.Reader) reader {
	return bufio.NewReader(r)
}

// Decoder decodes enkodo wire-format primitives and Decodee values from a
// []byte slice, *bytes.Reader, or io.Reader. Integers use 1-9 byte bijective
// base-128 varints (the 9th byte encodes bits 56-63 directly without a
// continuation bit). Decoded byte slices and strings are always copied and never
// alias the underlying input buffer.
type Decoder struct {
	br  *bytes.Reader
	r   reader
	buf []byte
}

func (d *Decoder) init(r io.Reader) bool {
	d.br = nil
	d.r = nil
	d.buf = nil
	if r == nil {
		return false
	}
	if br, ok := r.(*bytes.Reader); ok {
		if br == nil {
			return false
		}
		d.br = br
		return true
	}
	if rd, ok := r.(reader); ok {
		d.r = rd
		return true
	}
	d.r = wrapReader(r)
	return true
}

// Uint decodes a uint type
func (d *Decoder) Uint() (v uint, err error) {
	var v64 uint64
	v64, err = d.Uint64()
	if v64 > math.MaxUint {
		if err == nil {
			err = ErrOverflow
		}
		return
	}
	v = uint(v64)
	return
}

// Uint8 decodes a uint8 type
func (d *Decoder) Uint8() (v uint8, err error) {
	if d.br != nil {
		return d.br.ReadByte()
	}
	if d.r != nil {
		return d.r.ReadByte()
	}
	if len(d.buf) == 0 {
		return 0, io.EOF
	}
	v = d.buf[0]
	d.buf = d.buf[1:]
	return
}

// Uint16 decodes a uint16 type
func (d *Decoder) Uint16() (v uint16, err error) {
	var v64 uint64
	v64, err = d.Uint64()
	if v64 > math.MaxUint16 {
		if err == nil {
			err = ErrOverflow
		}
		return
	}
	v = uint16(v64)
	return
}

// Uint32 decodes a uint32 type
func (d *Decoder) Uint32() (v uint32, err error) {
	var v64 uint64
	v64, err = d.Uint64()
	if v64 > math.MaxUint32 {
		if err == nil {
			err = ErrOverflow
		}
		return
	}
	v = uint32(v64)
	return
}

// Uint64 decodes a uint64 type
func (d *Decoder) Uint64() (v uint64, err error) {
	if d.br != nil {
		return decodeUint64BytesReader(d.br)
	}
	if d.r != nil {
		return decodeUint64(d.r)
	}
	return d.decodeUint64Slice()
}

// Int decodes an int type
func (d *Decoder) Int() (v int, err error) {
	var v64 uint64
	v64, err = d.Uint64()
	// ^uint64(math.MaxInt) is two's-complement MinInt as uint64 on 32- and 64-bit.
	if v64-^uint64(math.MaxInt) > math.MaxUint {
		if err == nil {
			err = ErrOverflow
		}
		return
	}
	v = int(int64(v64))
	return
}

// Int8 decodes an int8 type
func (d *Decoder) Int8() (v int8, err error) {
	var u8 uint8
	if u8, err = d.Uint8(); err != nil {
		return
	}

	v = int8(u8)
	return
}

// Int16 decodes an int16 type
func (d *Decoder) Int16() (v int16, err error) {
	var v64 uint64
	v64, err = d.Uint64()
	if v64+(1<<15) > math.MaxUint16 {
		if err == nil {
			err = ErrOverflow
		}
		return
	}
	v = int16(int64(v64))
	return
}

// Int32 decodes an int32 type
func (d *Decoder) Int32() (v int32, err error) {
	var v64 uint64
	v64, err = d.Uint64()
	if v64+(1<<31) > math.MaxUint32 {
		if err == nil {
			err = ErrOverflow
		}
		return
	}
	v = int32(int64(v64))
	return
}

// Int64 decodes an int64 type
func (d *Decoder) Int64() (v int64, err error) {
	var v64 uint64
	if v64, err = d.Uint64(); err != nil {
		return
	}

	v = int64(v64)
	return
}

// Float32 decodes a float32 type
func (d *Decoder) Float32() (v float32, err error) {
	var v64 uint64
	v64, err = d.Uint64()
	if v64 > math.MaxUint32 {
		if err == nil {
			err = ErrOverflow
		}
		return
	}
	v = math.Float32frombits(uint32(v64))
	return
}

// Float64 decodes a float64 type
func (d *Decoder) Float64() (v float64, err error) {
	var v64 uint64
	if v64, err = d.Uint64(); err != nil {
		return
	}

	v = math.Float64frombits(v64)
	return
}

// Bool decodes a 1-byte boolean value. Wire byte 0x01 decodes as true; 0x00
// and any other non-0x01 byte value decode as false.
func (d *Decoder) Bool() (v bool, err error) {
	var u8 uint8
	if u8, err = d.Uint8(); err != nil {
		return
	}

	v = u8 == 1
	return
}

// Bytes decodes a varint length-prefixed byte slice into *in, reusing *in's
// backing capacity when sufficient or allocating a fresh slice otherwise.
// Decoded payload bytes are always copied so *in never aliases internal or
// mmap-backed input slices. Returns ErrNilTarget if in is nil, ErrInvalidLength
// for negative lengths, ErrOverflow if the length exceeds platform int bounds,
// io.EOF at a clean boundary, or io.ErrUnexpectedEOF if truncated.
func (d *Decoder) Bytes(in *[]byte) (err error) {
	if in == nil {
		return ErrNilTarget
	}

	var bsLength int
	if bsLength, err = d.Int(); err != nil {
		return
	}
	if bsLength < 0 {
		return ErrInvalidLength
	}
	if bsLength == 0 {
		expandSlice(in, 0)
		return
	}

	if d.br != nil {
		if d.br.Len() < bsLength {
			return io.ErrUnexpectedEOF
		}
		expandSlice(in, bsLength)
		var n int
		n, err = d.br.Read(*in)
		if n == bsLength {
			return nil
		}
		if err != nil && err != io.EOF {
			return err
		}
		return io.ErrUnexpectedEOF
	}
	if d.r != nil {
		return decodeBytesFromReader(d.r, in, bsLength)
	}
	if len(d.buf) < bsLength {
		return io.ErrUnexpectedEOF
	}
	expandSlice(in, bsLength)
	copy(*in, d.buf[:bsLength])
	d.buf = d.buf[bsLength:]
	return
}

// String decodes a varint length-prefixed string into newly owned memory that
// never aliases input buffers (safe for borrowed or mmap-backed slices).
// Returns ErrInvalidLength for negative lengths, ErrOverflow if the length
// exceeds platform int bounds, io.EOF at a clean boundary, or
// io.ErrUnexpectedEOF if truncated.
func (d *Decoder) String() (str string, err error) {
	var bsLength int
	if bsLength, err = d.Int(); err != nil {
		return
	}
	if bsLength < 0 {
		return "", ErrInvalidLength
	}
	if bsLength == 0 {
		return "", nil
	}

	if d.br == nil && d.r == nil {
		if len(d.buf) < bsLength {
			return "", io.ErrUnexpectedEOF
		}
		str = string(d.buf[:bsLength])
		d.buf = d.buf[bsLength:]
		return
	}

	if d.br != nil {
		if d.br.Len() < bsLength {
			return "", io.ErrUnexpectedEOF
		}
		bs := make([]byte, bsLength)
		var n int
		n, err = d.br.Read(bs)
		if n == bsLength {
			return getStringFromBytes(bs), nil
		}
		if err != nil && err != io.EOF {
			return "", err
		}
		return "", io.ErrUnexpectedEOF
	}

	return decodeStringFromReader(d.r, bsLength)
}

// Decode will decode a decodee
func (d *Decoder) Decode(v Decodee) (err error) {
	if d == nil {
		return ErrIsClosed
	}
	if v == nil {
		return ErrNilTarget
	}
	return v.UnmarshalEnkodo(d)
}

// Decodee is a data structure to be dedoded
type Decodee interface {
	UnmarshalEnkodo(*Decoder) error
}
