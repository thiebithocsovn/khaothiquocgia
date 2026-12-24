package goi

import "golang.org/x/crypto/curve25519"

// congTu tính lại khóa công khai của trung tâm từ khóa riêng.
func congTu(rieng *[32]byte) *[32]byte {
	b, err := curve25519.X25519(rieng[:], curve25519.Basepoint)
	if err != nil {
		panic(err)
	}
	return (*[32]byte)(b)
}

// CongTu tính khóa công khai từ khóa riêng 32 byte.
func CongTu(rieng []byte) *[32]byte { return congTu((*[32]byte)(rieng)) }
