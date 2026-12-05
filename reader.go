package enkodo

import "io"

// NewReader will initialize a new instance of writer
func NewReader(in io.Reader) *Reader {
	var r Reader
	r.open = r.d.init(in)
	return &r
}

// Reader manages the writing of enkodo output
type Reader struct {
	d    Decoder
	open bool
}

// Decode will decode an decodee
func (r *Reader) Decode(v Decodee) (err error) {
	if r == nil || !r.open {
		return ErrIsClosed
	}
	if v == nil {
		return ErrNilTarget
	}

	return v.UnmarshalEnkodo(&r.d)
}

// Close will close the reader
func (r *Reader) Close() (err error) {
	if r == nil || !r.open {
		return ErrIsClosed
	}

	r.open = false
	r.d.br = nil
	r.d.r = nil
	r.d.buf = nil
	return
}
