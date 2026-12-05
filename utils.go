package enkodo

import (
	"fmt"
	"io"
	"unsafe"
)

const notEnoughBytesLayout = "not enough bytes available to decode <%T>, needed %d and has an available %d"

func getStringFromBytes(bs []byte) string {
	return unsafe.String(unsafe.SliceData(bs), len(bs))
}

// Marshal encodes v into a newly allocated byte slice owned by the caller.
// Returns ErrNilValue if v is nil.
func Marshal(v Encodee) (bs []byte, err error) {
	return MarshalAppend(v, nil)
}

// MarshalAppend encodes v and appends the wire bytes to buffer, returning the
// resulting slice. Standard append semantics apply: the returned slice may share
// buffer's backing array if cap(buffer) is sufficient, or allocate a new slice
// on growth. Returns ErrNilValue if v is nil.
func MarshalAppend(v Encodee, buffer []byte) (bs []byte, err error) {
	var enc Encoder
	if buffer != nil {
		enc.bs = buffer
	} else {
		enc.bs = enc.buf[:0]
	}
	if err = enc.Encode(v); err != nil {
		return
	}

	bs = enc.bs
	return
}

// Unmarshal decodes a single value from bs into v.
// Decoded strings and byte slices are always copied into caller-owned memory
// and never alias bs (safe for borrowed or mmap-backed input buffers).
// Returns ErrNilTarget if v is nil.
func Unmarshal(bs []byte, v Decodee) (err error) {
	dec := Decoder{buf: bs}
	return dec.Decode(v)
}

func newNotEnoughBytesError(target interface{}, needed, remaining int) (err error) {
	err = fmt.Errorf(notEnoughBytesLayout, target, needed, remaining)
	return
}

type reader interface {
	io.Reader
	io.ByteReader
}

func expandSlice(bs *[]byte, sz int) {
	if *bs != nil && cap(*bs) >= sz {
		*bs = (*bs)[:sz]
		return
	}

	*bs = make([]byte, sz)
}
