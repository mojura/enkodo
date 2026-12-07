package enkodo_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"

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

func Example() {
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

func ExampleMarshalAppend() {
	var (
		u   User
		nu  User
		err error
	)

	u.Email = "johndoe@gmail.com"
	u.Age = 46
	u.Twitter = "@johndoe"

	buf := make([]byte, 0, 128)
	if buf, err = enkodo.MarshalAppend(&u, buf[:0]); err != nil {
		fmt.Println(err)
		return
	}

	if err = enkodo.Unmarshal(buf, &nu); err != nil {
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
		u   User
		nu  User
		err error
	)

	u.Email = "johndoe@gmail.com"
	u.Age = 46
	u.Twitter = "@johndoe"

	w := enkodo.NewWriter(&buf)
	if err = w.Encode(&u); err != nil {
		fmt.Println(err)
		return
	}
	if err = w.Close(); err != nil {
		fmt.Println(err)
		return
	}

	if err = enkodo.Unmarshal(buf.Bytes(), &nu); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("%+v\n", nu)
	// Output:
	// {Email:johndoe@gmail.com Age:46 Twitter:@johndoe}
}

func ExampleNewReader() {
	var (
		buf bytes.Buffer
		err error
	)

	users := []User{
		{Email: "johndoe@gmail.com", Age: 46, Twitter: "@johndoe"},
		{Email: "janedoe@gmail.com", Age: 42, Twitter: "@janedoe"},
	}

	w := enkodo.NewWriter(&buf)
	for i := range users {
		if err = w.Encode(&users[i]); err != nil {
			fmt.Println(err)
			return
		}
	}

	if err = w.Close(); err != nil {
		fmt.Println(err)
		return
	}

	r := enkodo.NewReader(&buf)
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
