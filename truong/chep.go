package truong

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/csdl"
)

// ChepCa chép một ca thi từ thư mục dữ liệu khác: bài làm, điểm, nhật ký và các tệp học sinh nộp.
func ChepCa(tu, den string) (err error) {
	XoaFileCa(den)
	defer func() {
		if err != nil {
			XoaFileCa(den)
		}
	}()
	if err := csdl.Chep(tu, den); err != nil {
		return err
	}
	ds, err := os.ReadDir(thuMucTep(tu))
	if os.IsNotExist(err) {
		return nil
	}
	for _, x := range ds {
		if err == nil && maTepHopLe(x.Name()) && x.Type().IsRegular() {
			err = csdl.ChepTep(filepath.Join(thuMucTep(tu), x.Name()), filepath.Join(thuMucTep(den), x.Name()))
		}
	}
	return err
}

// DoiChoCa đưa ca vừa chép vào đúng chỗ. Trình diệt virus trên Windows hay giữ tệp mới trong chốc lát, nên thử vài lần.
func DoiChoCa(tu, den string) error {
	XoaFileCa(den)
	doi := func(tu, den string) (err error) {
		for i := range 10 {
			if err = os.Rename(tu, den); err == nil || errors.Is(err, os.ErrNotExist) {
				return err
			}
			time.Sleep(time.Duration(i+1) * 50 * time.Millisecond)
		}
		return err
	}
	if err := doi(thuMucTep(tu), thuMucTep(den)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return doi(tu, den)
}

// GonDia dồn phần mới ghi vào tệp chính của ca.
func (c *Ca) GonDia() error { return csdl.Gon(c.kho.ghi) }

// SoTepThieu đếm những tệp học sinh đã nộp mà không còn nội dung trên đĩa.
func (c *Ca) SoTepThieu() int {
	b := BanSao{k: c.kho}
	return len(b.TepThieu(1 << 30))
}
