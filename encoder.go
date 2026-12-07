package enkodo

import (
	"fmt"
	"io"
)

const inlineBufSize = 128

func newEncoder(w io.Writer) (out *Encoder) {
	var e Encoder
	e.init(w)
	return &e
}

// Encoder encodes enkodo wire-format primitives and Encodee values.
type Encoder struct {
	bs []byte
	w  io.Writer

	written int64

	buf [inlineBufSize]byte
}

func (e *Encoder) init(w io.Writer) {
	e.w = w
	e.bs = e.buf[:0]
}

func (e *Encoder) flush() (err error) {
	if e.w == nil {
		return nil
	}

	return e.flushWriter()
}

func (e *Encoder) flushWriter() (err error) {
	var n int
	n, err = e.w.Write(e.bs)
	if n > 0 {
		e.written += int64(n)
	}
	if err == nil && n < len(e.bs) {
		err = io.ErrShortWrite
	}

	e.bs = e.bs[:0]
	if err != nil && err != io.ErrShortWrite {
		return fmt.Errorf("write encoded bytes: %w", err)
	}

	return err
}

func (e *Encoder) teardown() {
	e.bs = nil
	e.w = nil
}

// Uint encodes a uint value.
func (e *Encoder) Uint(v uint) (err error) {
	e.bs = encodeUint(e.bs, v)
	return e.flush()
}

// Uint8 encodes a uint8 value.
func (e *Encoder) Uint8(v uint8) (err error) {
	e.bs = encodeUint8(e.bs, v)
	return e.flush()
}

// Uint16 encodes a uint16 value.
func (e *Encoder) Uint16(v uint16) (err error) {
	e.bs = encodeUint16(e.bs, v)
	return e.flush()
}

// Uint32 encodes a uint32 value.
func (e *Encoder) Uint32(v uint32) (err error) {
	e.bs = encodeUint32(e.bs, v)
	return e.flush()
}

// Uint64 encodes a uint64 value.
func (e *Encoder) Uint64(v uint64) (err error) {
	e.bs = encodeUint64(e.bs, v)
	return e.flush()
}

// Int encodes an int value.
func (e *Encoder) Int(v int) (err error) {
	e.bs = encodeInt(e.bs, v)
	return e.flush()
}

// Int8 encodes an int8 value.
func (e *Encoder) Int8(v int8) (err error) {
	e.bs = encodeInt8(e.bs, v)
	return e.flush()
}

// Int16 encodes an int16 value.
func (e *Encoder) Int16(v int16) (err error) {
	e.bs = encodeInt16(e.bs, v)
	return e.flush()
}

// Int32 encodes an int32 value.
func (e *Encoder) Int32(v int32) (err error) {
	e.bs = encodeInt32(e.bs, v)
	return e.flush()
}

// Int64 encodes an int64 value.
func (e *Encoder) Int64(v int64) (err error) {
	e.bs = encodeInt64(e.bs, v)
	return e.flush()
}

// Float32 encodes a float32 value.
func (e *Encoder) Float32(v float32) (err error) {
	e.bs = encodeFloat32(e.bs, v)
	return e.flush()
}

// Float64 encodes a float64 value.
func (e *Encoder) Float64(v float64) (err error) {
	e.bs = encodeFloat64(e.bs, v)
	return e.flush()
}

// Bytes encodes a length-prefixed byte slice.
func (e *Encoder) Bytes(v []byte) (err error) {
	e.bs = encodeBytes(e.bs, v)
	return e.flush()
}

// String encodes a length-prefixed string.
func (e *Encoder) String(v string) (err error) {
	e.bs = encodeString(e.bs, v)
	return e.flush()
}

// Bool encodes a boolean value as a single byte (0x01 for true, 0x00 for false).
func (e *Encoder) Bool(v bool) (err error) {
	e.bs = encodeBool(e.bs, v)
	return e.flush()
}

// Encode encodes an Encodee value.
func (e *Encoder) Encode(v Encodee) (err error) {
	if e == nil {
		return ErrIsClosed
	}
	if v == nil {
		return ErrNilValue
	}

	return v.MarshalEnkodo(e)
}

// Encodee is implemented by types that can marshal themselves into an Encoder.
type Encodee interface {
	MarshalEnkodo(*Encoder) error
}
