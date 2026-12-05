package enkodo

import "io"

// NewWriter will initialize a new instance of writer
func NewWriter(in io.Writer) *Writer {
	var w Writer
	w.enc.init(in)
	w.e = &w.enc
	return &w
}

// Writer manages the writing of enkodo output
type Writer struct {
	e   *Encoder
	enc Encoder
}

// Encode will encode an encodee
func (w *Writer) Encode(v Encodee) (err error) {
	if w == nil || w.e == nil {
		return ErrIsClosed
	}
	if v == nil {
		return ErrNilValue
	}

	return v.MarshalEnkodo(w.e)
}

// Reset will reset the underlying bytes of the Encoder
func (w *Writer) Reset() {
	if w == nil || w.e == nil {
		return
	}

	w.e.bs = w.e.bs[:0]
}

// WriteTo will write to an io.Writer
func (w *Writer) WriteTo(dest io.Writer) (n int64, err error) {
	if w == nil || w.e == nil {
		err = ErrIsClosed
		return
	}
	if dest == nil {
		err = ErrNilWriter
		return
	}

	bs := w.Bytes()
	if len(bs) == 0 {
		return
	}

	var written int
	written, err = dest.Write(bs)
	n = int64(written)
	if err == nil && written < len(bs) {
		err = io.ErrShortWrite
	}
	if err != nil {
		return
	}

	w.e.written += n
	w.Reset()
	return
}

// Bytes will expose the underlying bytes
func (w *Writer) Bytes() []byte {
	if w == nil || w.e == nil {
		return nil
	}
	return w.e.bs
}

// Written will return the total number of bytes written
func (w *Writer) Written() int64 {
	if w == nil {
		return 0
	}
	return w.enc.written
}

// Close will close the writer
func (w *Writer) Close() (err error) {
	if w == nil || w.e == nil {
		return ErrIsClosed
	}

	w.e.teardown()
	w.e = nil
	return
}
