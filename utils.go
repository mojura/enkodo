package enkodo

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"math"
	"unsafe"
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

type reader interface {
	io.Reader
	io.ByteReader
}

//go:noinline
func wrapReader(r io.Reader) (out reader) {
	return bufio.NewReader(r)
}

func getStringFromBytes(bs []byte) (str string) {
	return unsafe.String(unsafe.SliceData(bs), len(bs))
}

func expandSlice(bs *[]byte, sz int) {
	if *bs != nil && cap(*bs) >= sz {
		*bs = (*bs)[:sz]
		return
	}

	*bs = make([]byte, sz)
}

func encodeUint(bs []byte, v uint) (out []byte) {
	return encodeUint64(bs, uint64(v))
}

func encodeUint8(bs []byte, v uint8) (out []byte) {
	return append(bs, v)
}

func encodeUint16(bs []byte, v uint16) (out []byte) {
	return encodeUint64(bs, uint64(v))
}

func encodeUint32(bs []byte, v uint32) (out []byte) {
	return encodeUint64(bs, uint64(v))
}

func encodeUint64(in []byte, v uint64) (buf []byte) {
	if v < 1<<7-1 {
		return append(in, byte(v))
	}

	return encodeUint64Multi(in, v)
}

func encodeUint64Multi(in []byte, v uint64) (out []byte) {
	if v < 1<<28-1 {
		if v < 1<<14-1 {
			return append(in, byte(v)|0x80, byte(v>>7))
		}
		if v < 1<<21-1 {
			return append(in, byte(v)|0x80, byte(v>>7)|0x80, byte(v>>14))
		}

		return append(in, byte(v)|0x80, byte(v>>7)|0x80, byte(v>>14)|0x80, byte(v>>21))
	}
	if v >= 1<<56-1 {
		return append(in, byte(v)|0x80, byte(v>>7)|0x80, byte(v>>14)|0x80, byte(v>>21)|0x80, byte(v>>28)|0x80, byte(v>>35)|0x80, byte(v>>42)|0x80, byte(v>>49)|0x80, byte(v>>56))
	}
	if v < 1<<42-1 {
		if v < 1<<35-1 {
			return append(in, byte(v)|0x80, byte(v>>7)|0x80, byte(v>>14)|0x80, byte(v>>21)|0x80, byte(v>>28))
		}

		return append(in, byte(v)|0x80, byte(v>>7)|0x80, byte(v>>14)|0x80, byte(v>>21)|0x80, byte(v>>28)|0x80, byte(v>>35))
	}
	if v < 1<<49-1 {
		return append(in, byte(v)|0x80, byte(v>>7)|0x80, byte(v>>14)|0x80, byte(v>>21)|0x80, byte(v>>28)|0x80, byte(v>>35)|0x80, byte(v>>42))
	}

	return append(in, byte(v)|0x80, byte(v>>7)|0x80, byte(v>>14)|0x80, byte(v>>21)|0x80, byte(v>>28)|0x80, byte(v>>35)|0x80, byte(v>>42)|0x80, byte(v>>49))
}

func encodeInt(bs []byte, v int) (out []byte) {
	return encodeInt64(bs, int64(v))
}

func encodeInt8(bs []byte, v int8) (out []byte) {
	return encodeUint8(bs, uint8(v))
}

func encodeInt16(bs []byte, v int16) (out []byte) {
	return encodeInt64(bs, int64(v))
}

func encodeInt32(bs []byte, v int32) (out []byte) {
	return encodeInt64(bs, int64(v))
}

func encodeInt64(bs []byte, v int64) (out []byte) {
	return encodeUint64(bs, uint64(v))
}

func encodeFloat32(bs []byte, v float32) (out []byte) {
	return encodeUint32(bs, math.Float32bits(v))
}

func encodeFloat64(bs []byte, v float64) (out []byte) {
	return encodeUint64(bs, math.Float64bits(v))
}

func encodeBytes(bs, v []byte) (out []byte) {
	out = encodeInt(bs, len(v))
	out = append(out, v...)
	return out
}

func encodeString(bs []byte, v string) (out []byte) {
	out = encodeInt(bs, len(v))
	out = append(out, v...)
	return out
}

func encodeBool(bs []byte, v bool) (out []byte) {
	switch v {
	case true:
		return encodeUint8(bs, 1)
	default:
		return encodeUint8(bs, 0)
	}
}

func decodeUint64BytesReader(br *bytes.Reader) (v uint64, err error) {
	var b byte
	if b, err = br.ReadByte(); err != nil {
		return 0, err
	}

	if v = uint64(b); v < ceiling {
		return v, nil
	}

	return decodeUint64BytesReaderMulti(br, v)
}

func decodeUint64BytesReaderMulti(br *bytes.Reader, v uint64) (out uint64, err error) {
	var b byte
	if b, err = br.ReadByte(); err != nil {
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

func decodeUint64(r reader) (v uint64, err error) {
	var b byte
	if b, err = r.ReadByte(); err != nil {
		return 0, err
	}

	if v = uint64(b); v < ceiling {
		return v, nil
	}

	if b, err = r.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}
	v += uint64(b) << 7
	if b < ceiling {
		return v - byte1Subtractor, nil
	}

	if b, err = r.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}
	v += uint64(b) << 14
	if b < ceiling {
		return v - byte2Subtractor, nil
	}

	if b, err = r.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}
	v += uint64(b) << 21
	if b < ceiling {
		return v - byte3Subtractor, nil
	}

	if b, err = r.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}
	v += uint64(b) << 28
	if b < ceiling {
		return v - byte4Subtractor, nil
	}

	if b, err = r.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}
	v += uint64(b) << 35
	if b < ceiling {
		return v - byte5Subtractor, nil
	}

	if b, err = r.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}
	v += uint64(b) << 42
	if b < ceiling {
		return v - byte6Subtractor, nil
	}

	if b, err = r.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}
	v += uint64(b) << 49
	if b < ceiling {
		return v - byte7Subtractor, nil
	}

	if b, err = r.ReadByte(); err != nil {
		return 0, unexpectedEOF(err)
	}
	v += uint64(b) << 56
	return v - byte8Subtractor, nil
}

func decodeInt64(r reader) (v int64, err error) {
	var u64 uint64
	if u64, err = decodeUint64(r); err != nil {
		return 0, err
	}

	return int64(u64), nil
}

func unexpectedEOF(err error) (out error) {
	if err == io.EOF {
		return io.ErrUnexpectedEOF
	}

	return err
}

func readExact(r io.Reader, dst []byte) (err error) {
	if _, err = io.ReadFull(r, dst); err != nil {
		if err = unexpectedEOF(err); err == io.ErrUnexpectedEOF {
			return err
		}

		return fmt.Errorf("read encoded bytes: %w", err)
	}

	return nil
}

func readExactChunked(r io.Reader, total int) (buf []byte, err error) {
	var offset int
	buf = make([]byte, min(total, maxByteChunk))
	for offset < total {
		if err = readExact(r, buf[offset:]); err != nil {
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

func decodeBytesFromReader(r io.Reader, in *[]byte, bsLength int) (err error) {
	if bsLength <= maxByteChunk || (*in != nil && cap(*in) >= bsLength) {
		expandSlice(in, bsLength)
		return readExact(r, *in)
	}

	var buf []byte
	if buf, err = readExactChunked(r, bsLength); err != nil {
		return err
	}

	*in = buf
	return nil
}

func decodeStringFromReader(r io.Reader, bsLength int) (str string, err error) {
	var bs []byte
	switch {
	case bsLength <= maxByteChunk:
		bs = make([]byte, bsLength)
		err = readExact(r, bs)
	default:
		bs, err = readExactChunked(r, bsLength)
	}
	if err != nil {
		return "", err
	}

	return getStringFromBytes(bs), nil
}
