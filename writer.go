package enkodo

import (
	"fmt"
	"io"
)

// NewWriter initializes a Writer targeting in. If in is nil, encoded bytes are
// buffered in memory and accessed via Bytes or WriteTo.
func NewWriter(in io.Writer) (out *Writer) {
	var w Writer
	w.enc.init(in)
	w.e = &w.enc
	return &w
}

// Writer manages the streaming or buffered encoding of enkodo values.
// It is not safe for concurrent use without external synchronization.
// Encode writes raw concatenated field bytes without outer message framing;
// callers streaming multiple records must supply their own record framing or
// rely on self-delimiting Decodee layouts.
type Writer struct {
	e   *Encoder
	enc Encoder
}

// Encode encodes v into the Writer.
// Returns ErrIsClosed if the Writer is nil or closed, or ErrNilValue if v is nil.
func (w *Writer) Encode(v Encodee) (err error) {
	if w == nil || w.e == nil {
		return ErrIsClosed
	}
	if v == nil {
		return ErrNilValue
	}

	return v.MarshalEnkodo(w.e)
}

// Reset clears the Writer's internal buffer while preserving its capacity and
// cumulative Written count. No-op if nil or closed.
func (w *Writer) Reset() {
	if w == nil || w.e == nil {
		return
	}

	w.e.bs = w.e.bs[:0]
}

// WriteTo writes buffered bytes to dest and resets the buffer on success.
// Returns ErrIsClosed if closed, ErrNilWriter if dest is nil, or io.ErrShortWrite
// if dest writes fewer bytes than buffered.
func (w *Writer) WriteTo(dest io.Writer) (n int64, err error) {
	if w == nil || w.e == nil {
		return 0, ErrIsClosed
	}
	if dest == nil {
		return 0, ErrNilWriter
	}

	bs := w.Bytes()
	if len(bs) == 0 {
		return 0, nil
	}

	var written int
	written, err = dest.Write(bs)
	n = int64(written)
	if err == nil && written < len(bs) {
		return n, io.ErrShortWrite
	}
	if err != nil {
		return n, fmt.Errorf("write buffered bytes: %w", err)
	}

	w.e.written += n
	w.Reset()
	return n, nil
}

// Bytes returns a slice aliasing the Writer's internal buffer, or nil if nil or
// closed. The returned slice is only valid until the next Encode, Reset, WriteTo,
// or Close call; callers must copy it before retaining it across calls.
// When constructed with a non-nil io.Writer, primitive writes flush immediately,
// so Bytes is empty between calls.
func (w *Writer) Bytes() (bs []byte) {
	if w == nil || w.e == nil {
		return nil
	}

	return w.e.bs
}

// Written returns the cumulative number of bytes written to the underlying
// io.Writer or via WriteTo.
func (w *Writer) Written() (n int64) {
	if w == nil {
		return 0
	}

	return w.enc.written
}

// Close releases internal Encoder references. Subsequent Encode, WriteTo, or
// Close calls return ErrIsClosed.
func (w *Writer) Close() (err error) {
	if w == nil || w.e == nil {
		return ErrIsClosed
	}

	w.e.teardown()
	w.e = nil
	return nil
}
