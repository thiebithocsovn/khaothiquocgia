package truong

import (
	"io"
	"os"
	"path/filepath"

	"github.com/thiebithocsovn/khaothiquocgia/csdl"
)

// Chép ca đã thi xong ra một thư mục riêng để giữ lâu dài.

// TepCuaEm là một tệp học sinh đã nộp, kèm số báo danh.
type TepCuaEm struct {
	TepNop
	SBD string
}

// CacTepNop liệt kê mọi tệp đang tính là bài nộp, theo thứ tự em, câu, lúc nộp.
func (c *Ca) CacTepNop() ([]TepCuaEm, error) {
	r, err := c.kho.doc.Query("SELECT id, sbd, cau, ten, co, luc FROM tep_nop WHERE bo=0 ORDER BY sbd, cau, luc, id")
	if err != nil {
		return nil, err
	}
	defer r.Close()
	var ds []TepCuaEm
	for r.Next() {
		var t TepCuaEm
		if err := r.Scan(&t.ID, &t.SBD, &t.Cau, &t.Ten, &t.Co, &t.Luc); err != nil {
			return nil, err
		}
		ds = append(ds, t)
	}
	return ds, r.Err()
}

// LucKetThuc là lúc ca thi khép lại; 0 khi chưa kết thúc.
func (c *Ca) LucKetThuc() int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ketThuc
}

// LuuCSDL chép CSDL của ca sang tệp den, thay bản cũ nếu có. Đang ghi mà mất điện thì bản cũ còn nguyên.
func (c *Ca) LuuCSDL(den string) error {
	if err := os.MkdirAll(filepath.Dir(den), 0o700); err != nil {
		return err
	}
	tam := den + ".tam"
	XoaCSDL(tam)
	if _, err := c.kho.doc.Exec("VACUUM INTO ?", tam); err != nil {
		XoaCSDL(tam)
		return err
	}
	return os.Rename(tam, den)
}

// LuuTepGoc đặt một tệp đã nộp cạnh bản sao CSDL den, theo đúng chỗ mà chương trình sẽ tìm khi nhập lại. Cùng ổ đĩa thì
// chỉ thêm một tên cho cùng nội dung nên không tốn thêm chỗ. Tệp nộp bằng bản 3.7 về trước đã nằm sẵn trong CSDL.
func (c *Ca) LuuTepGoc(t TepCuaEm, den string) error {
	if _, co := coTep(c.kho.tepDia(t.ID)); !co {
		return nil
	}
	return c.LuuTep(t, filepath.Join(thuMucTep(den), t.ID), true)
}

// LuuTep ghi nội dung một tệp đã nộp ra den. noi: dùng chung nội dung với bản gốc khi ổ đĩa cho phép; không thì chép
// riêng, để người mở ra sửa không làm hỏng bài gốc. Đã có đủ rồi thì thôi.
func (c *Ca) LuuTep(t TepCuaEm, den string, noi bool) error {
	if n, co := coTep(den); co && n == int64(t.Co) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(den), 0o700); err != nil {
		return err
	}
	goc := c.kho.tepDia(t.ID)
	if _, co := coTep(goc); co {
		if noi {
			os.Remove(den)
			if os.Link(goc, den) == nil {
				return nil
			}
		}
		tam := den + ".tam"
		if err := csdl.ChepTep(goc, tam); err != nil {
			os.Remove(tam)
			return err
		}
		return os.Rename(tam, den)
	}
	m, err := c.MoTepNop(t.ID)
	if err != nil {
		return err
	}
	defer m.Close()
	w, err := os.OpenFile(den, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err = io.Copy(w, m); err != nil {
		w.Close()
		return err
	}
	return w.Close()
}

// SoCau là số câu của một mã đề trong ca; 0 khi đề chưa mở.
func (c *Ca) SoCau() int {
	for _, s := range c.thuTu {
		if d, err := c.deRo(c.bai[s].ts.MaDe); err == nil {
			return len(d.Cau)
		}
	}
	return 0
}
