package main

import (
	"bytes"
	"log"

	"github.com/mojura/enkodo"
)

func main() {
	var (
		u   User
		nu  User
		err error
	)

	u.Email = "johndoe@gmail.com"
	u.Age = 46
	u.Twitter = "@johndoe"

	buffer := bytes.NewBuffer(nil)
	w := enkodo.NewWriter(buffer)
	if err = w.Encode(&u); err != nil {
		log.Fatalf("Error encoding: %v", err)
	}

	if err = enkodo.Unmarshal(buffer.Bytes(), &nu); err != nil {
		log.Fatalf("Error decoding: %v", err)
	}

	log.Printf("New user: %v", nu)
}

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
