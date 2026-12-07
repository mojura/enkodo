package enkodo

import (
	"bytes"
	"io"
	"math"
)

func newDecoder(r io.Reader) (out *Decoder) {
	var d Decoder
	d.init(r)
	return &d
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

func (d *Decoder) init(r io.Reader) (ok bool) {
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

func (d *Decoder) decodeUint64Slice() (v uint64, err error) {
	buf := d.buf
	if len(buf) == 0 {
		return 0, io.EOF
	}

	b := buf[0]
	if b < ceiling {
		d.buf = buf[1:]
		return uint64(b), nil
	}

	return d.decodeUint64SliceMulti()
}

func (d *Decoder) decodeUint64SliceMulti() (v uint64, err error) {
	buf := d.buf
	if len(buf) >= 9 {
		_ = buf[8]
		v = uint64(buf[0])

		b := buf[1]
		v += uint64(b) << 7
		if b < ceiling {
			d.buf = buf[2:]
			return v - byte1Subtractor, nil
		}

		b = buf[2]
		v += uint64(b) << 14
		if b < ceiling {
			d.buf = buf[3:]
			return v - byte2Subtractor, nil
		}

		b = buf[3]
		v += uint64(b) << 21
		if b < ceiling {
			d.buf = buf[4:]
			return v - byte3Subtractor, nil
		}

		b = buf[4]
		v += uint64(b) << 28
		if b < ceiling {
			d.buf = buf[5:]
			return v - byte4Subtractor, nil
		}

		b = buf[5]
		v += uint64(b) << 35
		if b < ceiling {
			d.buf = buf[6:]
			return v - byte5Subtractor, nil
		}

		b = buf[6]
		v += uint64(b) << 42
		if b < ceiling {
			d.buf = buf[7:]
			return v - byte6Subtractor, nil
		}

		b = buf[7]
		v += uint64(b) << 49
		if b < ceiling {
			d.buf = buf[8:]
			return v - byte7Subtractor, nil
		}

		b = buf[8]
		v += uint64(b) << 56
		d.buf = buf[9:]
		return v - byte8Subtractor, nil
	}

	v = uint64(buf[0])
	if len(buf) < 2 {
		d.buf = buf[1:]
		return 0, io.ErrUnexpectedEOF
	}
	b := buf[1]
	v += uint64(b) << 7
	if b < ceiling {
		d.buf = buf[2:]
		return v - byte1Subtractor, nil
	}
	if len(buf) < 3 {
		d.buf = buf[2:]
		return 0, io.ErrUnexpectedEOF
	}
	b = buf[2]
	v += uint64(b) << 14
	if b < ceiling {
		d.buf = buf[3:]
		return v - byte2Subtractor, nil
	}
	if len(buf) < 4 {
		d.buf = buf[3:]
		return 0, io.ErrUnexpectedEOF
	}
	b = buf[3]
	v += uint64(b) << 21
	if b < ceiling {
		d.buf = buf[4:]
		return v - byte3Subtractor, nil
	}
	if len(buf) < 5 {
		d.buf = buf[4:]
		return 0, io.ErrUnexpectedEOF
	}
	b = buf[4]
	v += uint64(b) << 28
	if b < ceiling {
		d.buf = buf[5:]
		return v - byte4Subtractor, nil
	}
	if len(buf) < 6 {
		d.buf = buf[5:]
		return 0, io.ErrUnexpectedEOF
	}
	b = buf[5]
	v += uint64(b) << 35
	if b < ceiling {
		d.buf = buf[6:]
		return v - byte5Subtractor, nil
	}
	if len(buf) < 7 {
		d.buf = buf[6:]
		return 0, io.ErrUnexpectedEOF
	}
	b = buf[6]
	v += uint64(b) << 42
	if b < ceiling {
		d.buf = buf[7:]
		return v - byte6Subtractor, nil
	}
	if len(buf) < 8 {
		d.buf = buf[7:]
		return 0, io.ErrUnexpectedEOF
	}
	b = buf[7]
	v += uint64(b) << 49
	if b < ceiling {
		d.buf = buf[8:]
		return v - byte7Subtractor, nil
	}

	d.buf = buf[8:]
	return 0, io.ErrUnexpectedEOF
}

// Uint decodes a uint value.
func (d *Decoder) Uint() (v uint, err error) {
	var v64 uint64
	if v64, err = d.Uint64(); err != nil {
		return 0, err
	}
	if v64 > math.MaxUint {
		return 0, ErrOverflow
	}

	return uint(v64), nil
}

// Uint8 decodes a uint8 value.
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
	return v, nil
}

// Uint16 decodes a uint16 value.
func (d *Decoder) Uint16() (v uint16, err error) {
	var v64 uint64
	if v64, err = d.Uint64(); err != nil {
		return 0, err
	}
	if v64 > math.MaxUint16 {
		return 0, ErrOverflow
	}

	return uint16(v64), nil
}

// Uint32 decodes a uint32 value.
func (d *Decoder) Uint32() (v uint32, err error) {
	var v64 uint64
	if v64, err = d.Uint64(); err != nil {
		return 0, err
	}
	if v64 > math.MaxUint32 {
		return 0, ErrOverflow
	}

	return uint32(v64), nil
}

// Uint64 decodes a uint64 value.
func (d *Decoder) Uint64() (v uint64, err error) {
	if d.br != nil {
		return decodeUint64BytesReader(d.br)
	}
	if d.r != nil {
		return decodeUint64(d.r)
	}

	return d.decodeUint64Slice()
}

// Int decodes an int value.
func (d *Decoder) Int() (v int, err error) {
	var v64 uint64
	if v64, err = d.Uint64(); err != nil {
		return 0, err
	}
	// ^uint64(math.MaxInt) is two's-complement MinInt as uint64 on 32- and 64-bit.
	if v64-^uint64(math.MaxInt) > math.MaxUint {
		return 0, ErrOverflow
	}

	return int(int64(v64)), nil
}

// Int8 decodes an int8 value.
func (d *Decoder) Int8() (v int8, err error) {
	var u8 uint8
	if u8, err = d.Uint8(); err != nil {
		return 0, err
	}

	return int8(u8), nil
}

// Int16 decodes an int16 value.
func (d *Decoder) Int16() (v int16, err error) {
	var v64 uint64
	if v64, err = d.Uint64(); err != nil {
		return 0, err
	}
	if v64-^uint64(math.MaxInt16) > math.MaxUint16 {
		return 0, ErrOverflow
	}

	return int16(int64(v64)), nil
}

// Int32 decodes an int32 value.
func (d *Decoder) Int32() (v int32, err error) {
	var v64 uint64
	if v64, err = d.Uint64(); err != nil {
		return 0, err
	}
	if v64-^uint64(math.MaxInt32) > math.MaxUint32 {
		return 0, ErrOverflow
	}

	return int32(int64(v64)), nil
}

// Int64 decodes an int64 value.
func (d *Decoder) Int64() (v int64, err error) {
	var v64 uint64
	if v64, err = d.Uint64(); err != nil {
		return 0, err
	}

	return int64(v64), nil
}

// Float32 decodes a float32 value.
func (d *Decoder) Float32() (v float32, err error) {
	var v64 uint64
	if v64, err = d.Uint64(); err != nil {
		return 0, err
	}
	if v64 > math.MaxUint32 {
		return 0, ErrOverflow
	}

	return math.Float32frombits(uint32(v64)), nil
}

// Float64 decodes a float64 value.
func (d *Decoder) Float64() (v float64, err error) {
	var v64 uint64
	if v64, err = d.Uint64(); err != nil {
		return 0, err
	}

	return math.Float64frombits(v64), nil
}

// Bool decodes a 1-byte boolean value. Wire byte 0x01 decodes as true; 0x00
// and any other non-0x01 byte value decode as false.
func (d *Decoder) Bool() (v bool, err error) {
	var u8 uint8
	if u8, err = d.Uint8(); err != nil {
		return false, err
	}

	return u8 == 1, nil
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
		return err
	}
	if bsLength < 0 {
		return ErrInvalidLength
	}
	if bsLength == 0 {
		expandSlice(in, 0)
		return nil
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
	return nil
}

// String decodes a varint length-prefixed string into newly owned memory that
// never aliases input buffers (safe for borrowed or mmap-backed slices).
// Returns ErrInvalidLength for negative lengths, ErrOverflow if the length
// exceeds platform int bounds, io.EOF at a clean boundary, or
// io.ErrUnexpectedEOF if truncated.
func (d *Decoder) String() (str string, err error) {
	var bsLength int
	if bsLength, err = d.Int(); err != nil {
		return "", err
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
		return str, nil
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

// Decode decodes a Decodee value from the Decoder.
func (d *Decoder) Decode(v Decodee) (err error) {
	if d == nil {
		return ErrIsClosed
	}
	if v == nil {
		return ErrNilTarget
	}

	return v.UnmarshalEnkodo(d)
}

// Decodee is implemented by types that can unmarshal themselves from a Decoder.
type Decodee interface {
	UnmarshalEnkodo(*Decoder) error
}
