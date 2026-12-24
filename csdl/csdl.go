// Package csdl chép tệp SQLite từ nơi khác về mà không đụng vào bản gốc.
package csdl

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/ncruces/go-sqlite3/driver"
)

// ChepTep chép một tệp và ép xuống đĩa.
func ChepTep(tu, den string) error {
	r, err := os.Open(tu)
	if err != nil {
		return err
	}
	defer r.Close()
	if err := os.MkdirAll(filepath.Dir(den), 0o700); err != nil {
		return err
	}
	w, err := os.OpenFile(den, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, r)
	if err == nil {
		err = w.Sync()
	}
	return errors.Join(err, w.Close())
}

// Gon dồn phần mới ghi còn nằm trong tệp -wal vào tệp chính, để ai chép riêng tệp .db cũng được đủ dữ liệu. Đang có
// người đọc hoặc ghi thì thôi, lần sau làm tiếp.
func Gon(db *sql.DB) error {
	nc := context.Background()
	c, err := db.Conn(nc)
	if err != nil {
		return err
	}
	defer c.Close()
	_, err = c.ExecContext(nc, "PRAGMA busy_timeout=100; PRAGMA wal_checkpoint(TRUNCATE); PRAGMA busy_timeout=10000;")
	return err
}

// Chep chép một CSDL cùng phần mới ghi còn nằm trong tệp -wal, gộp lại thành một tệp rồi soát xem có hỏng không.
// Mọi việc làm trên bản chép, thư mục nguồn chỉ bị đọc.
func Chep(tu, den string) (err error) {
	bo := func() {
		for _, d := range []string{"", "-wal", "-shm", "-journal"} {
			os.Remove(den + d)
		}
	}
	bo()
	defer func() {
		if err != nil {
			bo()
		}
	}()
	if err := ChepTep(tu, den); err != nil {
		return err
	}
	if err := ChepTep(tu+"-wal", den+"-wal"); err != nil && !os.IsNotExist(err) {
		return err
	}
	db, err := driver.Open(den)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	db.SetMaxOpenConns(1)
	var s string
	if err := db.QueryRow("PRAGMA journal_mode=DELETE").Scan(&s); err != nil {
		return fmt.Errorf("tệp %s bị hỏng: %w", filepath.Base(tu), err)
	}
	if err := db.QueryRow("PRAGMA quick_check(1)").Scan(&s); err != nil || s != "ok" {
		return fmt.Errorf("tệp %s bị hỏng", filepath.Base(tu))
	}
	return nil
}
