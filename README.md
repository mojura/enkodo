# Enkodo &emsp; [![GoDoc][GoDoc Badge]][GoDoc URL] [![Coverage][Coverage Badge]][Coverage URL] [![CI][CI Badge]][CI URL] [![Go Version][Go Version Badge]][Go Version URL] [![MIT licensed][License Badge]][License URL]

[GoDoc Badge]: https://pkg.go.dev/badge/github.com/mojura/enkodo
[GoDoc URL]: https://pkg.go.dev/github.com/mojura/enkodo
[Coverage Badge]: https://codecov.io/gh/mojura/enkodo/branch/main/graph/badge.svg
[Coverage URL]: https://codecov.io/gh/mojura/enkodo
[CI Badge]: https://github.com/mojura/enkodo/actions/workflows/ci.yml/badge.svg
[CI URL]: https://github.com/mojura/enkodo/actions/workflows/ci.yml
[Go Version Badge]: https://img.shields.io/badge/Go-1.27.3+-00ADD8?logo=go&logoColor=white
[Go Version URL]: go.mod
[License Badge]: https://img.shields.io/badge/license-MIT-blue.svg
[License URL]: https://github.com/mojura/enkodo/blob/main/LICENSE

![Enkodo billboard](billboard.webp)

Enkodo is a fast, minimal, zero-dependency binary encoder and decoder for Go. Types implement explicit `Encodee` and `Decodee` methods instead of relying on runtime reflection, delivering low-nanosecond serialization with zero or minimal allocations.

## Features

- **Zero external dependencies** — built solely on the Go standard library (`go 1.27+`).
- **Explicit, reflection-free contracts** — implement `MarshalEnkodo(*Encoder) error` (`Encodee`) and `UnmarshalEnkodo(*Decoder) error` (`Decodee`).
- **Slice helpers** — `Marshal`, `MarshalAppend`, and `Unmarshal` for single-value encoding and decoding.
- **Streaming and buffered I/O** — `Writer` and `Reader` for `io.Writer` / `io.Reader` streams or reusable in-memory buffers.
- **Compact varint wire format** — 1–9 byte bijective base-128 varints for integers and floats, raw bytes for `uint8`/`int8`/`bool`, and varint length-prefixed `string` and `[]byte`.
- **Hardened decoding & memory safety** — bounds, overflow, and truncation checks, plus copy-on-decode semantics safe for borrowed or `mmap`-backed buffers.

## Installation

```bash
go get github.com/mojura/enkodo
```

## Usage

### Implementing `Encodee` and `Decodee`

```go
package main

import (
	"log"

	"github.com/mojura/enkodo"
)

// User holds basic information for a user.
type User struct {
	Email   string
	Age     uint8
	Twitter string
}

// MarshalEnkodo encodes a User into enc.
func (u *User) MarshalEnkodo(enc *enkodo.Encoder) (err error) {
	if err = enc.String(u.Email); err != nil {
		return err
	}
	if err = enc.Uint8(u.Age); err != nil {
		return err
	}
	if err = enc.String(u.Twitter); err != nil {
		return err
	}

	return nil
}

// UnmarshalEnkodo decodes a User from dec.
func (u *User) UnmarshalEnkodo(dec *enkodo.Decoder) (err error) {
	if u.Email, err = dec.String(); err != nil {
		return err
	}
	if u.Age, err = dec.Uint8(); err != nil {
		return err
	}
	if u.Twitter, err = dec.String(); err != nil {
		return err
	}

	return nil
}

func main() {
	var (
		u   User
		nu  User
		bs  []byte
		err error
	)

	u.Email = "johndoe@gmail.com"
	u.Age = 46
	u.Twitter = "@johndoe"

	if bs, err = enkodo.Marshal(&u); err != nil {
		log.Fatalf("error encoding: %v", err)
	}

	if err = enkodo.Unmarshal(bs, &nu); err != nil {
		log.Fatalf("error decoding: %v", err)
	}

	log.Printf("decoded user: %+v", nu)
}
```

### Appending to Existing Buffers

Use `MarshalAppend` to reuse caller-owned slice capacity and avoid allocations on repeated encodes:

```go
buf := make([]byte, 0, 128)

// Inside an encoding loop, reset with buf[:0] to reuse backing capacity:
var err error
if buf, err = enkodo.MarshalAppend(buf[:0], &u); err != nil {
	return err
}
```

### Streaming with `Writer` and `Reader`

`NewWriter` writes directly to an `io.Writer` (or buffers in memory when passed `nil`, exposing `Bytes`, `WriteTo`, `Reset`, and `Written`). `NewReader` decodes sequential values from an `io.Reader`:

```go
var (
	buf bytes.Buffer
	out User
	err error
)

w := enkodo.NewWriter(&buf)
if err = w.Encode(&u); err != nil {
	return err
}
if err = w.Close(); err != nil {
	return err
}

r := enkodo.NewReader(&buf)
if err = r.Decode(&out); err != nil {
	return err
}
if err = r.Close(); err != nil {
	return err
}
```

> **Note on framing:** `Writer` and `Reader` emit and consume concatenated field bytes without outer message framing. When streaming multiple records, rely on self-delimiting `Decodee` layouts or supply your own record framing.

## Wire Format & Safety Guarantees

### Wire Format

| Type | Encoding |
| :--- | :--- |
| `bool` | 1 byte (`0x01` for `true`, `0x00` for `false`; any non-`0x01` decodes as `false`) |
| `uint8`, `int8` | 1 raw byte |
| `uint16`, `uint32`, `uint64`, `uint` | 1–9 byte bijective base-128 varint (9th byte encodes bits 56–63 with no continuation bit) |
| `int16`, `int32`, `int64`, `int` | Two's-complement bit pattern encoded as a 1–9 byte varint |
| `float32`, `float64` | IEEE-754 bit pattern encoded via `uint32` / `uint64` varint |
| `string`, `[]byte` | Varint byte-length prefix followed by raw payload bytes |

### Safety & Lifetime Contracts

- **Mmap-safe copying:** `Unmarshal` and `Decoder` (`String`, `Bytes`) always copy decoded strings and byte slices into caller-owned memory and never alias borrowed or `mmap`-backed input slices. `Decoder.Bytes(&dst)` reuses `dst`'s capacity when sufficient.
- **`Writer.Bytes()` lifetime:** When created with `NewWriter(nil)`, `Writer.Bytes()` returns a slice aliasing the internal buffer that remains valid only until the next `Encode`, `Reset`, `WriteTo`, or `Close` call; copy it before retaining across calls. When created with a non-nil `io.Writer`, primitive writes flush immediately so `Bytes()` is empty between calls.
- **Validation & error sentinels:** Decoders and streams validate bounds, truncation, and state transitions, returning `io.EOF` at clean boundaries, `io.ErrUnexpectedEOF` on mid-varint or mid-payload truncation, and exported sentinels:
  - `ErrEmptyBytes` — inbound bytes are empty during decode.
  - `ErrInvalidLength` — negative length prefix for `string` or `[]byte`.
  - `ErrIsClosed` — operation attempted on a nil or closed `Writer`, `Reader`, `Encoder`, or `Decoder`.
  - `ErrOverflow` — decoded integer exceeds the target type's range (including `float32` bit-width check).
  - `ErrNilTarget` — decoding into a nil `Decodee` or nil `*[]byte`.
  - `ErrNilValue` — encoding a nil `Encodee`.
  - `ErrNilWriter` — `Writer.WriteTo` called with a nil `io.Writer`.
- **Concurrency:** `Writer`, `Reader`, `Encoder`, and `Decoder` are not safe for concurrent use without external synchronization.

## Benchmarks

Measured with Go `go1.27.3` on `darwin/arm64` (`Apple M3`):

| Operation | Enkodo | `encoding/json` | `encoding/gob` |
| :--- | :--- | :--- | :--- |
| **Encode (reused)** | `30.61 ns/op` · `0 B` · `0 allocs` | `413.4 ns/op` · `0 B` · `0 allocs` | `204.2 ns/op` · `0 B` · `0 allocs` |
| **Decode (reused)** | `59.59 ns/op` · `16 B` · `1 alloc` | `1273 ns/op` · `0 B` · `0 allocs` | — *(cannot reuse decoder)* |
| **Decode (reused, no string)** | `52.50 ns/op` · `0 B` · `0 allocs` | `1266 ns/op` · `0 B` · `0 allocs` | — *(cannot reuse decoder)* |
| **Encode (new instance)** | `54.82 ns/op` · `192 B` · `1 alloc` | `417.5 ns/op` · `0 B` · `0 allocs` | `1532 ns/op` · `1472 B` · `17 allocs` |
| **Decode (new instance)** | `63.27 ns/op` · `16 B` · `1 alloc` | `1449 ns/op` · `824 B` · `6 allocs` | `7182 ns/op` · `8624 B` · `198 allocs` |
| **Decode (new, no string)** | `55.52 ns/op` · `0 B` · `0 allocs` | `1427 ns/op` · `824 B` · `6 allocs` | `7233 ns/op` · `8608 B` · `197 allocs` |

<details>
<summary>Full benchmark output (<code>go test -bench=. -benchmem -run=^$ .</code>)</summary>

```text
goos: darwin
goarch: arm64
pkg: github.com/mojura/enkodo
cpu: Apple M3
BenchmarkEnkodoEncoding-8                         	39996681	        30.61 ns/op	       0 B/op	       0 allocs/op
BenchmarkEnkodoDecoding-8                         	20016735	        59.59 ns/op	      16 B/op	       1 allocs/op
BenchmarkEnkodoDecoding_no_string-8               	23256715	        52.50 ns/op	       0 B/op	       0 allocs/op
BenchmarkEnkodoEncoding_new_encoder-8             	21583267	        54.82 ns/op	     192 B/op	       1 allocs/op
BenchmarkEnkodoDecoding_new_decoder-8             	18381214	        63.27 ns/op	      16 B/op	       1 allocs/op
BenchmarkEnkodoDecoding_new_decoder_no_string-8   	21795890	        55.52 ns/op	       0 B/op	       0 allocs/op
BenchmarkJSONEncoding-8                           	 2879400	       413.4 ns/op	       0 B/op	       0 allocs/op
BenchmarkJSONDecoding-8                           	  966553	      1273 ns/op	       0 B/op	       0 allocs/op
BenchmarkJSONDecoding_no_string-8                 	  971784	      1266 ns/op	       0 B/op	       0 allocs/op
BenchmarkJSONEncoding_new_encoder-8               	 2870522	       417.5 ns/op	       0 B/op	       0 allocs/op
BenchmarkJSONDecoding_new_decoder-8               	  827816	      1449 ns/op	     824 B/op	       6 allocs/op
BenchmarkJSONDecoding_new_decoder_no_string-8     	  842467	      1427 ns/op	     824 B/op	       6 allocs/op
BenchmarkGOBEncoding-8                            	 5866752	       204.2 ns/op	       0 B/op	       0 allocs/op
BenchmarkGOBEncoding_new_encoder-8                	  778866	      1532 ns/op	    1472 B/op	      17 allocs/op
BenchmarkGOBDecoding_new_decoder-8                	  168410	      7182 ns/op	    8624 B/op	     198 allocs/op
BenchmarkGOBDecoding_new_decoder_no_string-8      	  164694	      7233 ns/op	    8608 B/op	     197 allocs/op
BenchmarkEncodeInt64-8                            	430684216	         2.788 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncoder_Uint64-8                         	413273482	         3.009 ns/op	       0 B/op	       0 allocs/op
BenchmarkEncodeUint64-8                           	652395070	         1.991 ns/op	       0 B/op	       0 allocs/op
```

</details>
