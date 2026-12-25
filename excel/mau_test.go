package excel

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// Mọi máy và mọi tài khoản dùng chung một file mẫu; phần đọc danh sách phải nhận đúng file đó.
func TestMauThiSinhMotFileChung(t *testing.T) {
	f, err := excelize.OpenReader(bytes.NewReader(MauThiSinh()))
	if err != nil {
		t.Fatal(err)
	}
	hang, _ := f.GetRows("Thí sinh")
	if !slices.Equal(hang[0], []string{"STT", "SBD", "Họ và tên", "Ngày sinh", "Lớp", "Tên trường"}) || len(hang) > 1 {
		t.Fatal(hang)
	}
	// Hướng dẫn chỉ nói về những cột có trong file.
	hd, _ := f.GetRows("Hướng dẫn")
	for _, h := range hd {
		for _, cam := range []string{"Mã đề", "Mã riêng", "Ảnh", "Mã trường"} {
			if strings.Contains(strings.Join(h, " "), cam) {
				t.Fatal(h)
			}
		}
	}
	// Ô kiểu Văn bản thì Excel không bỏ số 0 đầu của SBD, không đảo ngày với tháng, không biến lớp 10/1 thành ngày.
	for _, o := range []string{"B2", "D2", "E31", "B500"} {
		s, _ := f.GetCellStyle("Thí sinh", o)
		k, err := f.GetStyle(s)
		if err != nil || k.NumFmt != 49 {
			t.Fatal(o, k, err)
		}
	}
	for i, h := range [][]any{{1, "000123", "Nguyễn Văn An", "05/09/2012", "10/1", ""}, {2, "000124", "Trần Thị Bình", "", "10/2", ""}, {3}, {4}} {
		f.SetSheetRow("Thí sinh", "A"+string(rune('2'+i)), &h)
	}
	b, _ := f.WriteToBuffer()
	ds, err := DocThiSinh(b)
	if err != nil || len(ds) != 2 || ds[0].SBD != "000123" || ds[0].NgaySinh != "05/09/2012" || ds[0].Lop != "10/1" || ds[1].HoTen != "Trần Thị Bình" {
		t.Fatal(ds, err)
	}
}

// Mẫu chung không có cột Mã trường: danh sách nhiều trường được chia theo Tên trường.
func TestChiaTruongTheoTen(t *testing.T) {
	dau := []any{"STT", "SBD", "Họ và tên", "Ngày sinh", "Lớp", "Tên trường"}
	ds, err := DocThiSinh(bytes.NewReader(taoFile(dau, []any{1, "1", "A", "", "", "THCS Hoa Sen"}, []any{2, "2", "B", "", "", "THCS Hoa Ban"}, []any{3, "3", "C", "", "", " thcs  hoa sen "})))
	if err != nil || ds[0].Truong == "" || ds[0].Truong != ds[2].Truong || ds[0].Truong == ds[1].Truong {
		t.Fatal(ds, err)
	}
	// Một tên trường, hoặc có em để trống, vẫn là một trường như trước.
	ds, err = DocThiSinh(bytes.NewReader(taoFile(dau, []any{1, "1", "A", "", "", "THCS Hoa Sen"}, []any{2, "2", "B"})))
	if err != nil || ds[0].Truong != "" || ds[1].Truong != "" {
		t.Fatal(ds, err)
	}
	// Nhiều trường mà có em không ghi trường thì phải báo, không tự xếp em đó vào trường khác.
	_, err = DocThiSinh(bytes.NewReader(taoFile(dau, []any{1, "1", "A", "", "", "THCS Hoa Sen"}, []any{2, "2", "B", "", "", "THCS Hoa Ban"}, []any{3, "3", "C"})))
	if err == nil || !strings.Contains(err.Error(), "Dòng 4: chưa ghi tên trường") {
		t.Fatal(err)
	}
	// File cũ có cột Mã trường vẫn đọc theo mã.
	ds, err = DocThiSinh(bytes.NewReader(taoFile([]any{"SBD", "Họ và tên", "Mã trường", "Tên trường"}, []any{"1", "A", "T001", "THCS Hoa Sen"}, []any{"2", "B", "t002", "THCS Hoa Ban"})))
	if err != nil || ds[0].Truong != "T001" || ds[1].Truong != "T002" {
		t.Fatal(ds, err)
	}
}
