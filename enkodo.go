package enkodo

import "errors"

var (
	// ErrEmptyBytes is returned when inbound bytes are empty during decode.
	ErrEmptyBytes = errors.New("cannot decode, inbound bytes are empty")
	// ErrInvalidLength is returned when a byte slice has an invalid length for its target type.
	ErrInvalidLength = errors.New("invalid length")
	// ErrIsClosed is returned when an action is attempted on a closed instance.
	ErrIsClosed = errors.New("cannot perform action on closed instance")
	// ErrOverflow is returned when a decoded integer overflows the target type.
	ErrOverflow = errors.New("integer overflow")
	// ErrNilTarget is returned when decoding into a nil target or nil slice pointer.
	ErrNilTarget = errors.New("cannot decode into nil target")
	// ErrNilValue is returned when encoding a nil Encodee.
	ErrNilValue = errors.New("cannot encode nil value")
	// ErrNilWriter is returned when writing to a nil io.Writer.
	ErrNilWriter = errors.New("cannot write to nil writer")
)

const (
	ceiling = 0x80
)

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
	switch {
	case buffer != nil:
		enc.bs = buffer
	default:
		enc.bs = enc.buf[:0]
	}

	if err = enc.Encode(v); err != nil {
		return nil, err
	}

	return enc.bs, nil
}

// Unmarshal decodes a single value from bs into v.
// Decoded strings and byte slices are always copied into caller-owned memory
// and never alias bs (safe for borrowed or mmap-backed input buffers).
// Returns ErrNilTarget if v is nil.
func Unmarshal(bs []byte, v Decodee) (err error) {
	dec := Decoder{buf: bs}
	return dec.Decode(v)
}
