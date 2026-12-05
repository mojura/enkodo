package enkodo

import "errors"

var (
	// ErrEmptyBytes are returned when inbound bytes are empty during decode
	ErrEmptyBytes = errors.New("cannot decode, inbound bytes are empty")
	// ErrInvalidLength is returned when a byteslice has an invalid length for it's desired primitive
	ErrInvalidLength = errors.New("invalid length")
	// ErrIsClosed is returned when an action is attempted on a closed instance
	ErrIsClosed = errors.New("cannot perform action on closed instance")
	// ErrOverflow is returned when a decoded integer overflows the target type
	ErrOverflow = errors.New("integer overflow")
	// ErrNilTarget is returned when decoding into a nil target or nil slice pointer
	ErrNilTarget = errors.New("cannot decode into nil target")
	// ErrNilValue is returned when encoding a nil Encodee
	ErrNilValue = errors.New("cannot encode nil value")
	// ErrNilWriter is returned when writing to a nil io.Writer
	ErrNilWriter = errors.New("cannot write to nil writer")
)

const (
	ceiling = 0x80
)
