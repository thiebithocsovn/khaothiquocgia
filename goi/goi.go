// Package goi đóng và mở hai loại file đi giữa trung tâm và trường: gói đề và file kết quả.
//
// Gói đề có ba lớp mã độc lập:
//   - mã nạp gói: mở danh sách thí sinh và phần vỏ, trường nhận cùng lúc với gói;
//   - mã mở đề: mở khóa của từng mã đề, trung tâm cấp đúng giờ thi;
//   - mã đáp án: mở đáp án, chỉ cấp sau ca thi.
package goi

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"time"

	"golang.org/x/crypto/nacl/box"

	"github.com/thiebithocsovn/khaothiquocgia/matma"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

const dauGoi = "KTQG-GOI-1\n"

var (
	ErrKhongPhaiGoi    = errors.New("file này không phải gói đề")
	ErrKhongPhaiKetQua = errors.New("file này không phải file kết quả")
	ErrChuKy           = errors.New("chữ ký không khớp: file đã bị sửa hoặc không phải của trường này")
)

type ThongTin struct {
	KyThi     string    `json:"ky_thi"`
	Ten       string    `json:"ten"`
	Mon       string    `json:"mon"`
	MaTruong  string    `json:"ma_truong"`
	TenTruong string    `json:"ten_truong"`
	GioDuKien time.Time `json:"gio_du_kien"`
	ThoiLuong int64     `json:"thoi_luong"` // giây
	CaiDat    CaiDat    `json:"cai_dat,omitzero"`
	GiaoDien  int       `json:"giao_dien,omitempty"` // trang học sinh phải từ bản này mới hiện đủ các loại câu trong đề
	GioRieng  bool      `json:"gio_rieng,omitempty"` // giờ của mỗi em tính từ lúc em bấm “Làm bài”; ca mở từ bản trước không có phần này nên vẫn tính giờ chung
	HaiPhan   bool      `json:"hai_phan,omitempty"`  // nộp các phần khác xong mới mở phần thực hành
}

type Ma struct{ Nap, MoDe, DapAn string }

// Goi là phần ruột sau khi mở bằng mã nạp gói. Đề và đáp án vẫn còn niêm phong.
type Goi struct {
	ThongTin
	De           map[string][]byte `json:"de"`
	MuoiDe       []byte            `json:"muoi_de"`
	KhoaDeKin    []byte            `json:"khoa_de"`
	MuoiDapAn    []byte            `json:"muoi_dap_an"`
	DapAnKin     []byte            `json:"dap_an"`
	ThiSinh      []ThiSinh         `json:"thi_sinh"`
	KhoaKy       []byte            `json:"khoa_ky"`
	KhoaTrungTam []byte            `json:"khoa_trung_tam"`
}

// DeCoKhoa là một mã đề kèm khóa riêng của nó; trung tâm giữ để mọi trường dùng chung.
type DeCoKhoa struct {
	De   DeThi  `json:"de"`
	Khoa []byte `json:"khoa"`
}

type KhoaTruong struct{ Cong, Rieng []byte }

func TaoKhoaTruong() KhoaTruong {
	c, r, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	return KhoaTruong{c, r}
}

func TaoKhoaTrungTam() (cong, rieng []byte) {
	c, r, err := box.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	return c[:], r[:]
}

func KhoaDe(de []DeThi) ([]DeCoKhoa, error) {
	if len(de) == 0 {
		return nil, errors.New("chưa có mã đề nào")
	}
	var r []DeCoKhoa
	for _, d := range de {
		r = append(r, DeCoKhoa{d, matma.NgauNhien(32)})
	}
	return r, nil
}

func nhanDe(ky, maDe string) string { return "de:" + ky + ":" + maDe }

// KhoaThucHanh là tên khóa phần thực hành của một mã đề trong bộ khóa mà MoDe trả về.
func KhoaThucHanh(maDe string) string { return maDe + "/th" }

// tachThucHanh niêm phong riêng các câu thực hành. Đề không có câu nào khác thì để nguyên và trả về khóa nil.
func tachThucHanh(ky string, d DeThi) (DeThi, []byte) {
	la := func(c CauThi) bool { return c.Loai == ThucHanh }
	th := slices.DeleteFunc(slices.Clone(d.Cau), func(c CauThi) bool { return !la(c) })
	if len(th) == 0 || len(th) == len(d.Cau) {
		return d, nil
	}
	k := matma.NgauNhien(32)
	d.Cau = slices.DeleteFunc(slices.Clone(d.Cau), la)
	d.KinTH = matma.NiemPhong(k, nen(th), nhanDe(ky, d.MaDe)+":th")
	return d, k
}

// MoThucHanh mở phần thực hành rồi ghép vào đề. Đề không chia phần thì không làm gì.
func MoThucHanh(ky string, d *DeThi, khoa []byte) error {
	if d.KinTH == nil {
		return nil
	}
	r, err := matma.MoNiemPhong(khoa, d.KinTH, nhanDe(ky, d.MaDe)+":th")
	if err != nil {
		return err
	}
	var th []CauThi
	if err := giai(r, &th); err != nil {
		return err
	}
	d.Cau, d.KinTH = append(d.Cau, th...), nil
	slices.SortFunc(d.Cau, func(a, b CauThi) int { return cmp.Compare(a.So, b.So) })
	return nil
}

func Dong(tt ThongTin, de []DeCoKhoa, da []DapAnDe, ts []ThiSinh, ma Ma, khoaKy, khoaTT []byte) ([]byte, error) {
	nap, err := matma.DocMa(ma.Nap)
	if err != nil {
		return nil, err
	}
	moDe, err := matma.DocMa(ma.MoDe)
	if err != nil {
		return nil, err
	}
	moDA, err := matma.DocMa(ma.DapAn)
	if err != nil {
		return nil, err
	}
	g := Goi{ThongTin: tt, De: map[string][]byte{}, MuoiDe: matma.NgauNhien(16), MuoiDapAn: matma.NgauNhien(16), ThiSinh: ts, KhoaKy: khoaKy, KhoaTrungTam: khoaTT}
	khoa := map[string][]byte{}
	for _, d := range de {
		if tt.HaiPhan {
			var kt []byte
			if d.De, kt = tachThucHanh(tt.KyThi, d.De); kt != nil {
				khoa[KhoaThucHanh(d.De.MaDe)] = kt
			}
		}
		g.De[d.De.MaDe] = matma.NiemPhong(d.Khoa, nen(d.De), nhanDe(tt.KyThi, d.De.MaDe))
		khoa[d.De.MaDe] = d.Khoa
	}
	kj, _ := json.Marshal(khoa)
	g.KhoaDeKin = matma.NiemPhong(matma.KhoaTuMa(moDe, g.MuoiDe), kj, "khoa-de:"+tt.KyThi)
	g.DapAnKin = matma.NiemPhong(matma.KhoaTuMa(moDA, g.MuoiDapAn), nen(da), "dap-an:"+tt.KyThi)
	muoi := matma.NgauNhien(16)
	return append(append([]byte(dauGoi), muoi...), matma.NiemPhong(matma.KhoaTuMa(nap, muoi), nen(g), dauGoi)...), nil
}

// Mo mở vỏ gói bằng mã nạp gói.
func Mo(b []byte, maNap string) (*Goi, error) {
	if !bytes.HasPrefix(b, []byte(dauGoi)) || len(b) < len(dauGoi)+44 {
		return nil, ErrKhongPhaiGoi
	}
	ma, err := matma.DocMa(maNap)
	if err != nil {
		return nil, err
	}
	b = b[len(dauGoi):]
	r, err := matma.MoNiemPhong(matma.KhoaTuMa(ma, b[:16]), b[16:], dauGoi)
	if err != nil {
		return nil, err
	}
	g := new(Goi)
	if err := giai(r, g); err != nil {
		return nil, err
	}
	return g, nil
}

// MoDe trả về khóa của từng mã đề.
func (g *Goi) MoDe(ma string) (map[string][]byte, error) {
	m, err := matma.DocMa(ma)
	if err != nil {
		return nil, err
	}
	r, err := matma.MoNiemPhong(matma.KhoaTuMa(m, g.MuoiDe), g.KhoaDeKin, "khoa-de:"+g.KyThi)
	if err != nil {
		return nil, err
	}
	k := map[string][]byte{}
	if err := json.Unmarshal(r, &k); err != nil {
		return nil, err
	}
	return k, nil
}

func (g *Goi) MoDapAn(ma string) ([]DapAnDe, error) {
	m, err := matma.DocMa(ma)
	if err != nil {
		return nil, err
	}
	r, err := matma.MoNiemPhong(matma.KhoaTuMa(m, g.MuoiDapAn), g.DapAnKin, "dap-an:"+g.KyThi)
	if err != nil {
		return nil, err
	}
	var d []DapAnDe
	if err := giai(r, &d); err != nil {
		return nil, err
	}
	return d, nil
}

func GiaiMaDe(ky, maDe string, khoa, kin []byte) (d DeThi, err error) {
	r, err := matma.MoNiemPhong(khoa, kin, nhanDe(ky, maDe))
	if err != nil {
		return d, err
	}
	err = giai(r, &d)
	return d, err
}

type tepKetQua struct {
	Loai    string `json:"loai"`
	KyThi   string `json:"ky_thi"`
	Truong  string `json:"truong"`
	NoiDung []byte `json:"noi_dung"`
	ChuKy   []byte `json:"chu_ky"`
}

func (t tepKetQua) phanKy() []byte {
	var b bytes.Buffer
	for _, x := range [][]byte{[]byte("KTQG-KQ-1"), []byte(t.KyThi), []byte(t.Truong), t.NoiDung} {
		binary.Write(&b, binary.BigEndian, uint64(len(x)))
		b.Write(x)
	}
	return b.Bytes()
}

// DongKetQua niêm phong kết quả để chỉ trung tâm đọc được, rồi ký bằng khóa của trường.
func DongKetQua(kq KetQua, khoaKy, khoaTT []byte) ([]byte, error) {
	if len(khoaKy) != ed25519.PrivateKeySize || len(khoaTT) != 32 {
		return nil, errors.New("gói đề thiếu khóa ký kết quả")
	}
	kin, err := box.SealAnonymous(nil, nen(kq), (*[32]byte)(khoaTT), rand.Reader)
	if err != nil {
		return nil, err
	}
	t := tepKetQua{Loai: "KTQG-KQ-1", KyThi: kq.KyThi, Truong: kq.Truong, NoiDung: kin}
	t.ChuKy = ed25519.Sign(khoaKy, t.phanKy())
	return json.Marshal(t)
}

func docTep(b []byte) (t tepKetQua, err error) {
	if json.Unmarshal(b, &t) != nil || t.Loai != "KTQG-KQ-1" {
		return t, ErrKhongPhaiKetQua
	}
	return t, nil
}

func DocNhanKetQua(b []byte) (kyThi, truong string, err error) {
	t, err := docTep(b)
	return t.KyThi, t.Truong, err
}

func MoKetQua(b, khoaTruongCong, khoaTTRieng []byte) (kq KetQua, err error) {
	t, err := docTep(b)
	if err != nil {
		return kq, err
	}
	if len(khoaTruongCong) != ed25519.PublicKeySize || !ed25519.Verify(khoaTruongCong, t.phanKy(), t.ChuKy) {
		return kq, ErrChuKy
	}
	if len(khoaTTRieng) != 32 {
		return kq, matma.ErrKhongMo
	}
	rieng := (*[32]byte)(khoaTTRieng)
	r, ok := box.OpenAnonymous(nil, t.NoiDung, congTu(rieng), rieng)
	if !ok {
		return kq, matma.ErrKhongMo
	}
	if err = giai(r, &kq); err == nil && (kq.KyThi != t.KyThi || kq.Truong != t.Truong) {
		err = ErrChuKy
	}
	return kq, err
}

func nen(v any) []byte {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	if err := json.NewEncoder(z).Encode(v); err != nil {
		panic(err)
	}
	z.Close()
	return b.Bytes()
}

func giai(b []byte, v any) error {
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return err
	}
	return json.NewDecoder(io.LimitReader(z, 2<<30)).Decode(v)
}
