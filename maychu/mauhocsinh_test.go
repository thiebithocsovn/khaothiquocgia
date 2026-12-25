package maychu

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	"github.com/xuri/excelize/v2"
)

// dienMau điền danh sách vào đúng file mẫu của phần mềm. Mỗi dòng: SBD, họ tên, ngày sinh, lớp, tên trường.
func dienMau(t *testing.T, em ...[5]string) []byte {
	t.Helper()
	f, err := excelize.OpenReader(bytes.NewReader(excel.MauThiSinh()))
	if err != nil {
		t.Fatal(err)
	}
	for i, e := range em {
		f.SetSheetRow("Thí sinh", fmt.Sprintf("A%d", i+2), &[]any{i + 1, e[0], e[1], e[2], e[3], e[4]})
	}
	b, err := f.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// Tài khoản nào, trường nào, vừa tạo hay đã cũ, cũng tải về cùng một file mẫu và nhập lại được ở mọi chỗ tạo ca thi.
func TestMotFileMauChoMoiTaiKhoan(t *testing.T) {
	x := dungHeThong(t)
	sen, mai := x.truongMoi("THCS Hoa Sen", "sen"), x.truongMoi("THCS Hoa Mai", "mai")
	gvSen, gvMai := sen.gvCua("THCS Hoa Sen", "gvsen"), mai.gvCua("THCS Hoa Mai", "gvmai")
	for _, y := range []*mayThu{x, sen, mai, gvSen, gvMai} {
		if ma, _, raw := y.goi("GET", "/api/tt/mau/thi-sinh.xlsx", nil, ""); ma != 200 || !bytes.Equal(raw, excel.MauThiSinh()) {
			t.Fatal("file mẫu khác nhau", ma, len(raw))
		}
	}
	b := dienMau(t, [5]string{"0001", "Nguyễn Văn An", "05/09/2012", "9A", ""}, [5]string{"0002", "Trần Thị Bình", "", "9A", ""})
	for _, duong := range []string{"/thi-sinh", "/them-lop"} { // bước Học sinh của kỳ thi mới; thêm lớp, chọn lại đề cũ
		id := gvMai.kyMoi()
		if ma, s := gvMai.guiTep("/api/tt/ky/"+id+duong, b, nil); ma != 200 {
			t.Fatal(duong, ma, s)
		}
		em, err := x.m.tt.ThiSinhLop(id, "9A")
		if err != nil || len(em) != 2 || em[0].SBD != "0001" || em[0].NgaySinh != "05/09/2012" {
			t.Fatal(duong, em, err)
		}
	}
}

// Thi chung nhiều trường bằng mẫu mới: chia theo tên trường, và mã trường ghi vào cột Tên trường cũng nhận.
func TestThiChungBangMauMoi(t *testing.T) {
	x := dungHeThong(t)
	x.truongMoi("THCS Hoa Sen", "sen")
	x.truongMoi("THCS Hoa Mai", "mai")
	maMai := timTruong(x.m.CauHinh().Truong, x.idTruong("THCS Hoa Mai")).Ma
	id := x.kyMoi()
	em := [][5]string{{"01", "A", "", "9A", "THCS Hoa Sen"}, {"02", "B", "", "9A", maMai}, {"03", "C", "", "9B", "thcs hoa sen"}}
	if ma, s := x.guiTep("/api/tt/ky/"+id+"/thi-sinh", dienMau(t, em...), nil); ma != 200 {
		t.Fatal(ma, s)
	}
	k, _ := x.ok("GET", "/api/tt/ky/"+id, nil, "")
	so := map[string]float64{}
	for _, p := range k["phan"].([]any) {
		p := p.(map[string]any)
		so[p["ten_truong"].(string)] = p["so_em"].(float64)
	}
	if k["chua_co"] != nil || so["THCS Hoa Sen"] != 2 || so["THCS Hoa Mai"] != 1 {
		t.Fatal(so, k["chua_co"])
	}
	if ma, s := x.guiTep("/api/tt/ky/"+id+"/thi-sinh", dienMau(t, append(em, [5]string{"04", "D", "", "9A", ""})...), nil); ma != 400 {
		t.Fatal("em không ghi trường mà vẫn nhận", ma, s)
	}
}
