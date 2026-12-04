package enkodo

import (
	"bufio"
	"bytes"
	"io"
	"math"
	"unsafe"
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

// Decoder helps to Marshal data
type Decoder struct {
	br  *bytes.Reader
	r   reader
	buf []byte
}

func (d *Decoder) init(r io.Reader) {
	if br, ok := r.(*bytes.Reader); ok {
		d.br = br
		return
	}
	if rd, ok := r.(reader); ok {
		d.r = rd
		return
	}
	d.r = wrapReader(r)
}

// Uint decodes a uint type
func (d *Decoder) Uint() (v uint, err error) {
	var v64 uint64
	if v64, err = d.Uint64(); err != nil {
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
	if v64, err = d.Uint64(); err != nil {
		return
	}

	v = uint16(v64)
	return
}

// Uint32 decodes a uint32 type
func (d *Decoder) Uint32() (v uint32, err error) {
	var v64 uint64
	if v64, err = d.Uint64(); err != nil {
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
	if v64, err = d.Uint64(); err != nil {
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
	if v64, err = d.Uint64(); err != nil {
		return
	}

	v = int16(int64(v64))
	return
}

// Int32 decodes an int32 type
func (d *Decoder) Int32() (v int32, err error) {
	var v64 uint64
	if v64, err = d.Uint64(); err != nil {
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

// Float32 decodes a float64 type
func (d *Decoder) Float32() (v float32, err error) {
	var v64 uint64
	if v64, err = d.Uint64(); err != nil {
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

// Bool will return a decoded boolean value
func (d *Decoder) Bool() (v bool, err error) {
	var u8 uint8
	if u8, err = d.Uint8(); err != nil {
		return
	}

	v = u8 == 1
	return
}

// Bytes will append bytes to the inbound byteslice
func (d *Decoder) Bytes(in *[]byte) (err error) {
	var bsLength int
	if bsLength, err = d.Int(); err != nil {
		return
	}
	if bsLength < 0 {
		return ErrInvalidLength
	}

	expandSlice(in, bsLength)

	if bsLength == 0 {
		// We do not have any bytes to read, return
		return
	}

	v := *in
	if d.br != nil {
		var n int
		n, err = d.br.Read(v)
		if n == bsLength {
			return nil
		}
		if err != nil && err != io.EOF {
			return err
		}
		if n > 0 {
			return io.ErrUnexpectedEOF
		}
		return io.EOF
	}
	if d.r != nil {
		_, err = io.ReadAtLeast(d.r, v, bsLength)
		return
	}
	if len(d.buf) < bsLength {
		n := copy(v, d.buf)
		d.buf = d.buf[n:]
		if n > 0 {
			return io.ErrUnexpectedEOF
		}
		return io.EOF
	}
	copy(v, d.buf[:bsLength])
	d.buf = d.buf[bsLength:]
	return
}

// String will return a decoded string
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
			n := len(d.buf)
			d.buf = d.buf[n:]
			if n > 0 {
				return "", io.ErrUnexpectedEOF
			}
			return "", io.EOF
		}
		str = string(d.buf[:bsLength])
		d.buf = d.buf[bsLength:]
		return
	}

	bs := make([]byte, bsLength)
	if d.br != nil {
		var n int
		n, err = d.br.Read(bs)
		if n == bsLength {
			return unsafe.String(unsafe.SliceData(bs), bsLength), nil
		}
		if err != nil && err != io.EOF {
			return "", err
		}
		if n > 0 {
			return "", io.ErrUnexpectedEOF
		}
		return "", io.EOF
	}

	if _, err = io.ReadAtLeast(d.r, bs, bsLength); err != nil {
		return "", err
	}
	return unsafe.String(unsafe.SliceData(bs), bsLength), nil
}

// Decode will decode a decodee
func (d *Decoder) Decode(v Decodee) (err error) {
	return v.UnmarshalEnkodo(d)
}

// Decodee is a data structure to be dedoded
type Decodee interface {
	UnmarshalEnkodo(*Decoder) error
}
