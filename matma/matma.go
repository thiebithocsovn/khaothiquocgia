// Package matma gom mọi việc mã hóa: mã mở đề, niêm phong dữ liệu, mật khẩu.
package matma

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"math/big"
	"strings"

	"golang.org/x/crypto/argon2"
)

var (
	ErrMaThieu = errors.New("mã phải đủ 20 chữ số")
	ErrMaSai   = errors.New("mã gõ nhầm ở đâu đó, hãy đọc lại từng nhóm 4 chữ số")
	ErrKhongMo = errors.New("mã không đúng, hoặc dữ liệu đã bị sửa")
)

func NgauNhien(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return b
}

func ChuoiNgauNhien(n int) string { return base64.RawURLEncoding.EncodeToString(NgauNhien(n)) }

// ChuSo sinh n chữ số ngẫu nhiên đều.
func ChuSo(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		x, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			panic(err)
		}
		b.WriteByte('0' + byte(x.Int64()))
	}
	return b.String()
}

// Bảng Damm: bắt được mọi lỗi sai một chữ số và đảo hai chữ số liền nhau.
var damm = [10][10]byte{
	{0, 3, 1, 7, 5, 9, 8, 6, 4, 2}, {7, 0, 9, 2, 1, 5, 4, 8, 6, 3},
	{4, 2, 0, 6, 8, 7, 1, 3, 5, 9}, {1, 7, 5, 0, 9, 8, 3, 4, 2, 6},
	{6, 1, 2, 3, 0, 4, 5, 9, 7, 8}, {3, 6, 7, 4, 2, 0, 9, 5, 8, 1},
	{5, 8, 6, 9, 7, 2, 0, 1, 3, 4}, {8, 9, 4, 5, 3, 6, 2, 0, 1, 7},
	{9, 4, 3, 8, 6, 1, 7, 2, 0, 5}, {2, 5, 8, 1, 4, 3, 6, 7, 9, 0},
}

func soKiemTra(s string) byte {
	var k byte
	for i := 0; i < len(s); i++ {
		k = damm[k][s[i]-'0']
	}
	return k
}

// TaoMa sinh mã 20 chữ số (19 ngẫu nhiên, 1 kiểm tra), viết thành 5 nhóm để đọc qua điện thoại.
func TaoMa() string {
	s := ChuSo(19)
	s += string('0' + soKiemTra(s))
	return s[:4] + " " + s[4:8] + " " + s[8:12] + " " + s[12:16] + " " + s[16:]
}

// DocMa bỏ khoảng trắng, dấu gạch và kiểm tra mã gõ vào.
func DocMa(s string) (string, error) {
	var b strings.Builder
	for _, c := range s {
		if c >= '0' && c <= '9' {
			b.WriteRune(c)
		}
	}
	m := b.String()
	if len(m) != 20 {
		return "", ErrMaThieu
	}
	if soKiemTra(m) != 0 {
		return "", ErrMaSai
	}
	return m, nil
}

// KhoaTuMa đổi mã người đọc được thành khóa 256 bit. Cố ý chậm và tốn bộ nhớ để chống dò.
func KhoaTuMa(ma string, muoi []byte) []byte {
	return argon2.IDKey([]byte(ma), muoi, 3, 64*1024, 2, 32)
}

func gcm(khoa []byte) cipher.AEAD {
	b, err := aes.NewCipher(khoa)
	if err != nil {
		panic(err)
	}
	g, err := cipher.NewGCM(b)
	if err != nil {
		panic(err)
	}
	return g
}

// NiemPhong mã hóa AES-256-GCM; nhan gắn dữ liệu với đúng ngữ cảnh của nó.
func NiemPhong(khoa, ro []byte, nhan string) []byte {
	n := NgauNhien(12)
	return gcm(khoa).Seal(n, n, ro, []byte(nhan))
}

func MoNiemPhong(khoa, kin []byte, nhan string) ([]byte, error) {
	if len(kin) < 28 || len(khoa) != 32 {
		return nil, ErrKhongMo
	}
	r, err := gcm(khoa).Open(nil, kin[:12], kin[12:], []byte(nhan))
	if err != nil {
		return nil, ErrKhongMo
	}
	return r, nil
}

func BamMatKhau(mk string) string {
	m := NgauNhien(16)
	return base64.RawStdEncoding.EncodeToString(append(m, argon2.IDKey([]byte(mk), m, 2, 32*1024, 2, 32)...))
}

func DungMatKhau(bam, mk string) bool {
	b, err := base64.RawStdEncoding.DecodeString(bam)
	if err != nil || len(b) != 48 {
		return false
	}
	return subtle.ConstantTimeCompare(b[16:], argon2.IDKey([]byte(mk), b[:16], 2, 32*1024, 2, 32)) == 1
}
