package enkodo_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"github.com/mojura/enkodo"
)

var (
	exampleUser        User
	exampleUser2       User
	exampleBytes       []byte
	exampleStreamBytes []byte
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

func Example() {
	exampleUser = User{
		Email:   "johndoe@gmail.com",
		Age:     46,
		Twitter: "@johndoe",
	}

	exampleUser2 = User{
		Email:   "janedoe@gmail.com",
		Age:     42,
		Twitter: "@janedoe",
	}
}

func ExampleMarshal() {
	var err error
	if exampleBytes, err = enkodo.Marshal(&exampleUser); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(len(exampleBytes))
	// Output:
	// 28
}

func ExampleMarshal_stream() {
	var err error
	if exampleStreamBytes, err = enkodo.MarshalAppend(&exampleUser, exampleBytes); err != nil {
		fmt.Println(err)
		return
	}

	if exampleStreamBytes, err = enkodo.MarshalAppend(&exampleUser2, exampleBytes); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(len(exampleStreamBytes))
	// Output:
	// 56
}

func ExampleMarshalAppend() {
	var err error
	buf := make([]byte, 0, 128)
	if buf, err = enkodo.MarshalAppend(&exampleUser, buf[:0]); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(len(buf))
	// Output:
	// 28
}

func ExampleUnmarshal() {
	var (
		nu  User
		err error
	)

	if err = enkodo.Unmarshal(exampleBytes, &nu); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("%+v\n", nu)
	// Output:
	// {Email:johndoe@gmail.com Age:46 Twitter:@johndoe}
}

func ExampleNewWriter() {
	var (
		buf bytes.Buffer
		err error
	)

	w := enkodo.NewWriter(&buf)
	if err = w.Encode(&exampleUser); err != nil {
		fmt.Println(err)
		return
	}
	if err = w.Close(); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(buf.Len())
	// Output:
	// 28
}

func ExampleNewReader() {
	var err error
	r := enkodo.NewReader(bytes.NewReader(exampleStreamBytes))
	for {
		var nu User
		err = r.Decode(&nu)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Printf("%+v\n", nu)
	}

	if err = r.Close(); err != nil {
		fmt.Println(err)
		return
	}

	// Output:
	// {Email:johndoe@gmail.com Age:46 Twitter:@johndoe}
	// {Email:janedoe@gmail.com Age:42 Twitter:@janedoe}
}
