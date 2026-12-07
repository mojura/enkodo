package enkodo_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"github.com/mojura/enkodo"
)

var (
	exampleUser = User{
		Email:   "johndoe@gmail.com",
		Age:     46,
		Twitter: "@johndoe",
	}
	exampleBytes       = mustMarshal(&exampleUser)
	exampleStreamBytes = mustMarshal(
		&exampleUser,
		&User{Email: "janedoe@gmail.com", Age: 42, Twitter: "@janedoe"},
	)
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

func mustMarshal(users ...*User) (bs []byte) {
	var err error

	for _, u := range users {
		if bs, err = enkodo.MarshalAppend(u, bs); err != nil {
			panic(err)
		}
	}

	return bs
}

func Example() {
	var (
		nu  User
		bs  []byte
		err error
	)

	if bs, err = enkodo.Marshal(&exampleUser); err != nil {
		fmt.Println(err)
		return
	}

	if err = enkodo.Unmarshal(bs, &nu); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("%+v\n", nu)
	// Output:
	// {Email:johndoe@gmail.com Age:46 Twitter:@johndoe}
}

func ExampleMarshal() {
	var (
		bs  []byte
		err error
	)

	if bs, err = enkodo.Marshal(&exampleUser); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(len(bs))
	// Output:
	// 28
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
