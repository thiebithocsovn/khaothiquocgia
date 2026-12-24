package csdl

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ncruces/go-sqlite3"
	"github.com/ncruces/go-sqlite3/driver"
)

// Máy cũ mất điện hoặc bị tắt ngang: phần mới nhất còn nằm trong tệp -wal, chưa vào tệp chính.
func TestChepCaPhanChuaVaoTepChinh(t *testing.T) {
	d := t.TempDir()
	goc := filepath.Join(d, "cu có dấu", "a.db")
	os.MkdirAll(filepath.Dir(goc), 0o700)
	db, err := driver.Open(goc, func(c *sqlite3.Conn) error { return c.Exec("PRAGMA journal_mode=WAL; PRAGMA wal_autocheckpoint=0;") })
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, s := range []string{"CREATE TABLE b (x TEXT)", "INSERT INTO b VALUES ('đã nộp')"} {
		if _, err := db.Exec(s); err != nil {
			t.Fatal(err)
		}
	}
	truoc, _ := os.ReadDir(filepath.Dir(goc))
	den := filepath.Join(d, "moi", "a.db")
	if err := Chep(goc, den); err != nil {
		t.Fatal(err)
	}
	if sau, _ := os.ReadDir(filepath.Dir(goc)); len(sau) != len(truoc) {
		t.Error("chép mà làm thay đổi thư mục cũ:", sau)
	}
	if ds, _ := os.ReadDir(filepath.Dir(den)); len(ds) != 1 {
		t.Error("bản chép phải gọn trong một tệp:", ds)
	}
	m, _ := driver.Open(den)
	defer m.Close()
	var s string
	if err := m.QueryRow("SELECT x FROM b").Scan(&s); err != nil || s != "đã nộp" {
		t.Fatal(s, err)
	}
}

func TestChepTepHongThiBao(t *testing.T) {
	d := t.TempDir()
	goc, den := filepath.Join(d, "a.db"), filepath.Join(d, "b.db")
	os.WriteFile(goc, []byte(strings.Repeat("không phải CSDL ", 500)), 0o600)
	if err := Chep(goc, den); err == nil {
		t.Fatal("tệp hỏng mà không báo")
	}
	if _, err := os.Stat(den); err == nil {
		t.Error("để lại bản chép hỏng")
	}
	if err := Chep(filepath.Join(d, "khong-co.db"), den); !os.IsNotExist(err) {
		t.Error(err)
	}
}
