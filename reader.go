package enkodo

import "io"

// NewReader initializes a Reader over in. If in is nil (or a typed nil
// *bytes.Reader), the returned Reader behaves as closed (Decode and Close
// return ErrIsClosed).
func NewReader(in io.Reader) (out *Reader) {
	var r Reader
	r.open = r.d.init(in)
	return &r
}

// Reader manages streaming decoding of sequential enkodo values from an io.Reader.
// It is not safe for concurrent use without external synchronization.
// Reader adds no outer message framing; values are decoded sequentially according
// to each Decodee's field layout. Inputs that do not implement io.ByteReader
// (other than *bytes.Reader) are wrapped in a bufio.Reader, which may read ahead
// from the underlying stream.
type Reader struct {
	d    Decoder
	open bool
}

// Decode decodes the next value from the stream into v.
// Returns ErrIsClosed if nil or closed, ErrNilTarget if v is nil, io.EOF at a
// clean boundary with zero bytes remaining, or io.ErrUnexpectedEOF on mid-varint
// or mid-payload truncation.
func (r *Reader) Decode(v Decodee) (err error) {
	if r == nil || !r.open {
		return ErrIsClosed
	}
	if v == nil {
		return ErrNilTarget
	}

	return v.UnmarshalEnkodo(&r.d)
}

// Close closes the Reader and releases its underlying reader reference.
// Subsequent Decode or Close calls return ErrIsClosed.
func (r *Reader) Close() (err error) {
	if r == nil || !r.open {
		return ErrIsClosed
	}

	r.open = false
	r.d.br = nil
	r.d.r = nil
	r.d.buf = nil
	return nil
}
