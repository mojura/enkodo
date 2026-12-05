package enkodo

import (
	"bytes"
	"io"
	"math"
)

const (
	maxByteChunk = 4 << 10

	byte1Subtractor = (1 << 7)
	byte2Subtractor = (1<<7 + 1<<14)
	byte3Subtractor = (1<<7 + 1<<14 + 1<<21)
	byte4Subtractor = (1<<7 + 1<<14 + 1<<21 + 1<<28)
	byte5Subtractor = (1<<7 + 1<<14 + 1<<21 + 1<<28 + 1<<35)
	byte6Subtractor = (1<<7 + 1<<14 + 1<<21 + 1<<28 + 1<<35 + 1<<42)
	byte7Subtractor = (1<<7 + 1<<14 + 1<<21 + 1<<28 + 1<<35 + 1<<42 + 1<<49)
	byte8Subtractor = (1<<7 + 1<<14 + 1<<21 + 1<<28 + 1<<35 + 1<<42 + 1<<49 + 1<<56)
)

func (d *Decoder) decodeUint64Slice() (uint64, error) {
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

func (d *Decoder) decodeUint64SliceMulti() (uint64, error) {
	buf := d.buf
	if len(buf) >= 9 {
		_ = buf[8]
		v := uint64(buf[0])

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

	v := uint64(buf[0])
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

func decodeUint64BytesReader(br *bytes.Reader) (v uint64, err error) {
	var b byte
	if b, err = br.ReadByte(); err != nil {
		return 0, err
	}

	if v = uint64(b); v < ceiling {
		return
	}

	return decodeUint64BytesReaderMulti(br, v)
}

func decodeUint64BytesReaderMulti(br *bytes.Reader, v uint64) (uint64, error) {
	b, err := br.ReadByte()
	if err != nil {
		return 0, unexpectedEOF(err)
	}
	v += uint64(b) << 7
	if b < ceiling {
		return v - byte1Subtractor, nil
	}

	if b, err = br.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}
	v += uint64(b) << 14
	if b < ceiling {
		return v - byte2Subtractor, nil
	}

	if b, err = br.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}
	v += uint64(b) << 21
	if b < ceiling {
		return v - byte3Subtractor, nil
	}

	if b, err = br.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}
	v += uint64(b) << 28
	if b < ceiling {
		return v - byte4Subtractor, nil
	}

	if b, err = br.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}
	v += uint64(b) << 35
	if b < ceiling {
		return v - byte5Subtractor, nil
	}

	if b, err = br.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}
	v += uint64(b) << 42
	if b < ceiling {
		return v - byte6Subtractor, nil
	}

	if b, err = br.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}
	v += uint64(b) << 49
	if b < ceiling {
		return v - byte7Subtractor, nil
	}

	if b, err = br.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}
	v += uint64(b) << 56
	return v - byte8Subtractor, nil
}

func decodeUint(r reader) (v uint, err error) {
	var u64 uint64
	if u64, err = decodeUint64(r); err != nil {
		return
	}
	if u64 > math.MaxUint {
		return 0, ErrOverflow
	}

	v = uint(u64)
	return
}

func decodeUint8(r reader) (v uint8, err error) {
	return r.ReadByte()
}

func decodeUint16(r reader) (v uint16, err error) {
	var u64 uint64
	if u64, err = decodeUint64(r); err != nil {
		return
	}
	if u64 > math.MaxUint16 {
		return 0, ErrOverflow
	}

	v = uint16(u64)
	return
}

func decodeUint32(r reader) (v uint32, err error) {
	var u64 uint64
	if u64, err = decodeUint64(r); err != nil {
		return
	}
	if u64 > math.MaxUint32 {
		return 0, ErrOverflow
	}

	v = uint32(u64)
	return
}

func decodeUint64(r reader) (v uint64, err error) {
	var b byte
	if b, err = r.ReadByte(); err != nil {
		return 0, err
	}

	if v = uint64(b); v < ceiling {
		return
	}

	// Read next byte
	if b, err = r.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}

	v += uint64(b) << 7

	if b < ceiling {
		v -= byte1Subtractor
		return
	}

	// Read next byte
	if b, err = r.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}

	v += uint64(b) << 14
	if b < ceiling {
		v -= byte2Subtractor
		return
	}

	// Read next byte
	if b, err = r.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}

	v += uint64(b) << 21
	if b < ceiling {
		v -= byte3Subtractor
		return
	}

	// Read next byte
	if b, err = r.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}

	v += uint64(b) << 28
	if b < ceiling {
		v -= byte4Subtractor
		return
	}

	// Read next byte
	if b, err = r.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}

	v += uint64(b) << 35
	if b < ceiling {
		v -= byte5Subtractor
		return
	}

	// Read next byte
	if b, err = r.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}

	v += uint64(b) << 42
	if b < ceiling {
		v -= byte6Subtractor
		return
	}

	// Read next byte
	if b, err = r.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}

	v += uint64(b) << 49
	if b < ceiling {
		v -= byte7Subtractor
		return
	}

	// Read next byte
	if b, err = r.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}

	v += uint64(b) << 56
	v -= byte8Subtractor
	return
}

func decodeInt(r reader) (v int, err error) {
	var i64 int64
	if i64, err = decodeInt64(r); err != nil {
		return
	}
	if i64 < math.MinInt || i64 > math.MaxInt {
		return 0, ErrOverflow
	}

	v = int(i64)
	return
}

func decodeInt8(r reader) (v int8, err error) {
	var u8 uint8
	if u8, err = decodeUint8(r); err != nil {
		return
	}

	v = int8(u8)
	return
}

func decodeInt16(r reader) (v int16, err error) {
	var i64 int64
	if i64, err = decodeInt64(r); err != nil {
		return
	}
	if i64 < math.MinInt16 || i64 > math.MaxInt16 {
		return 0, ErrOverflow
	}

	v = int16(i64)
	return
}

func decodeInt32(r reader) (v int32, err error) {
	var i64 int64
	if i64, err = decodeInt64(r); err != nil {
		return
	}
	if i64 < math.MinInt32 || i64 > math.MaxInt32 {
		return 0, ErrOverflow
	}

	v = int32(i64)
	return
}

func decodeInt64(r reader) (v int64, err error) {
	var u64 uint64
	if u64, err = decodeUint64(r); err != nil {
		return
	}

	v = int64(u64)
	return
}

func decodeFloat32(r reader) (v float32, err error) {
	var u32 uint32
	if u32, err = decodeUint32(r); err != nil {
		return
	}

	v = math.Float32frombits(u32)
	return
}

func decodeFloat64(r reader) (v float64, err error) {
	var u64 uint64
	if u64, err = decodeUint64(r); err != nil {
		return
	}

	v = math.Float64frombits(u64)
	return
}

func unexpectedEOF(err error) error {
	if err == io.EOF {
		return io.ErrUnexpectedEOF
	}
	return err
}

func readExact(r io.Reader, dst []byte) error {
	_, err := io.ReadFull(r, dst)
	return unexpectedEOF(err)
}

func readExactChunked(r io.Reader, total int) ([]byte, error) {
	buf := make([]byte, min(total, maxByteChunk))
	offset := 0
	for offset < total {
		if err := readExact(r, buf[offset:]); err != nil {
			return nil, err
		}
		offset = len(buf)
		if offset < total {
			grow := len(buf)
			if rem := total - len(buf); grow > rem {
				grow = rem
			}
			next := make([]byte, len(buf)+grow)
			copy(next, buf)
			buf = next
		}
	}
	return buf, nil
}

func decodeBytesFromReader(r io.Reader, in *[]byte, bsLength int) error {
	if bsLength <= maxByteChunk || (*in != nil && cap(*in) >= bsLength) {
		expandSlice(in, bsLength)
		return readExact(r, *in)
	}
	buf, err := readExactChunked(r, bsLength)
	if err != nil {
		return err
	}
	*in = buf
	return nil
}

func decodeStringFromReader(r io.Reader, bsLength int) (string, error) {
	var (
		bs  []byte
		err error
	)
	if bsLength <= maxByteChunk {
		bs = make([]byte, bsLength)
		err = readExact(r, bs)
	} else {
		bs, err = readExactChunked(r, bsLength)
	}
	if err != nil {
		return "", err
	}
	return getStringFromBytes(bs), nil
}

func decodeBytes(r reader, in *[]byte) (err error) {
	if in == nil {
		return ErrNilTarget
	}

	var bsLength int
	if bsLength, err = decodeInt(r); err != nil {
		return
	}
	if bsLength < 0 {
		return ErrInvalidLength
	}
	if bsLength == 0 {
		expandSlice(in, 0)
		return
	}

	return decodeBytesFromReader(r, in, bsLength)
}

func decodeString(r reader) (str string, err error) {
	var bsLength int
	if bsLength, err = decodeInt(r); err != nil {
		return
	}
	if bsLength < 0 {
		return "", ErrInvalidLength
	}
	if bsLength == 0 {
		return "", nil
	}

	return decodeStringFromReader(r, bsLength)
}

func decodeBool(r reader) (v bool, err error) {
	var u8 uint8
	if u8, err = decodeUint8(r); err != nil {
		return
	}

	v = u8 == 1
	return
}
