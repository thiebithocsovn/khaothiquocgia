package bonao

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Hai vai dùng hai mô hình khác nhau, để người kiểm không mắc cùng lỗi với người soạn.
const (
	MoHinhSoan = "claude-sonnet-5-6"
	MoHinhGiai = "claude-opus-5-6"
	diaChiAI   = "https://api.anthropic.com"
	banAPI     = "2026-10-21"
)

// giaAI là giá niêm yết ngày 23/12/2026, USD cho một triệu token: vào, đọc bộ nhớ đệm, ra. Chỉ để ước tính.
var giaAI = map[string][3]float64{
	"claude-fable-5-2":  {8, 0.8, 40},
	"claude-opus-5-6":   {4, 0.2, 20},
	"claude-sonnet-5-6": {2, 0.1, 10},
	"claude-haiku-5-5":  {0.1, 0.01, 0.5},
}

// YeuCauAI là một lời gọi. Nguoi chỉ chứa chương trình và câu hỏi, không bao giờ chứa dữ liệu học sinh.
type YeuCauAI struct {
	Viec    string // soan, giai, noi, gan
	MoHinh  string
	HeThong string
	Nguoi   string
	Khuon   map[string]any // JSON Schema của câu trả lời
	ToiDa   int
}

type TraLoiAI struct {
	Chu                     string
	Vao, NhoDoc, NhoGhi, Ra int64
}

func (t TraLoiAI) usd(moHinh string) float64 {
	g, co := giaAI[moHinh]
	if !co {
		g = giaAI[MoHinhGiai]
	}
	return (float64(t.Vao)*g[0] + float64(t.NhoGhi)*g[0]*1.25 + float64(t.NhoDoc)*g[1] + float64(t.Ra)*g[2]) / 1e6
}

type MoHinhAI interface {
	Goi(context.Context, YeuCauAI) (TraLoiAI, error)
}

var (
	ErrKhoa    = errors.New("khóa AI không đúng hoặc đã bị thu hồi. Quản trị kiểm tra lại ở phần Cài đặt AI")
	ErrDungHan = errors.New("tài khoản AI đã hết tiền hoặc hết hạn mức của nhà cung cấp")
	ErrBan     = errors.New("dịch vụ AI đang quá tải. Chờ vài phút rồi bấm chạy tiếp")
	ErrMang    = errors.New("máy này chưa gọi được dịch vụ AI. Kiểm tra Internet rồi bấm chạy tiếp")
	ErrMoHinh  = errors.New("dịch vụ AI không nhận yêu cầu")
	ErrTuChoi  = errors.New("AI từ chối soạn nội dung này")
	ErrDoDang  = errors.New("AI trả lời chưa trọn")
	errHanMuc  = errors.New("đã dùng hết hạn mức AI của tháng này. Quản trị tăng hạn mức ở phần Cài đặt AI")
)

// loiCaDot: gặp các lỗi này thì ô nào cũng hỏng như nhau, nên dừng cả đợt thay vì gọi tiếp.
func loiCaDot(err error) bool {
	for _, e := range []error{ErrKhoa, ErrDungHan, ErrBan, ErrMang, ErrMoHinh, errHanMuc} {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}

// Claude gọi Messages API.
type Claude struct {
	Khoa, DiaChi string
	cho          func(time.Duration) // đổi được khi kiểm thử
}

var khachAI = &http.Client{Timeout: 6 * time.Minute}

var (
	reDienThoai = regexp.MustCompile(`(?:\+84|\b0)[\s.\-]?\d{2,3}[\s.\-]?\d{3}[\s.\-]?\d{3,4}\b`)
	reThu       = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
)

// locRieng là chốt cuối: số điện thoại và email có lẫn trong file của giáo viên cũng không ra khỏi máy.
func locRieng(s string) string {
	return reDienThoai.ReplaceAllString(reThu.ReplaceAllString(s, "[đã bỏ]"), "[đã bỏ]")
}

func (c *Claude) Goi(nc context.Context, y YeuCauAI) (k TraLoiAI, err error) {
	than := map[string]any{
		"model": y.MoHinh, "max_tokens": y.ToiDa,
		"messages": []any{map[string]any{"role": "user", "content": locRieng(y.Nguoi)}},
	}
	if y.HeThong != "" { // phần luật giống nhau ở mọi câu nên cho nhớ đệm
		than["system"] = []any{map[string]any{"type": "text", "text": y.HeThong, "cache_control": map[string]any{"type": "ephemeral"}}}
	}
	if y.Khuon != nil {
		than["output_config"] = map[string]any{"format": map[string]any{"type": "json_schema", "schema": y.Khuon}}
	}
	b, err := json.Marshal(than)
	if err != nil {
		return k, err
	}
	for lan := 0; ; lan++ {
		var doi time.Duration
		if k, doi, err = c.motLan(nc, b); err == nil || !errors.Is(err, ErrBan) && !errors.Is(err, ErrMang) || lan == 3 || nc.Err() != nil {
			return
		}
		doi = min(max(doi, time.Duration(2+5*lan*lan)*time.Second), time.Minute)
		if c.cho != nil {
			c.cho(doi)
			continue
		}
		select {
		case <-time.After(doi):
		case <-nc.Done():
			return k, nc.Err()
		}
	}
}

func (c *Claude) motLan(nc context.Context, than []byte) (k TraLoiAI, doi time.Duration, err error) {
	r, err := http.NewRequestWithContext(nc, http.MethodPost, strings.TrimRight(cmp.Or(c.DiaChi, diaChiAI), "/")+"/v1/messages", bytes.NewReader(than))
	if err != nil {
		return k, 0, ErrMoHinh
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+c.Khoa)
	r.Header.Set("anthropic-version", banAPI)
	p, err := khachAI.Do(r)
	if err != nil {
		if nc.Err() != nil {
			return k, 0, nc.Err()
		}
		return k, 0, ErrMang
	}
	defer p.Body.Close()
	b, err := io.ReadAll(io.LimitReader(p.Body, 8<<20))
	if err != nil {
		return k, 0, ErrMang
	}
	var t struct {
		StopReason string `json:"stop_reason"`
		Content    []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			Vao    int64 `json:"input_tokens"`
			NhoDoc int64 `json:"cache_read_input_tokens"`
			NhoGhi int64 `json:"cache_creation_input_tokens"`
			Ra     int64 `json:"output_tokens"`
		} `json:"usage"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	hong := json.Unmarshal(b, &t)
	k = TraLoiAI{Vao: t.Usage.Vao, NhoDoc: t.Usage.NhoDoc, NhoGhi: t.Usage.NhoGhi, Ra: t.Usage.Ra}
	switch ma := p.StatusCode; {
	case ma == 401 || ma == 403:
		return k, 0, ErrKhoa
	case ma == 402 || ma == 400 && strings.Contains(strings.ToLower(t.Error.Message), "credit balance"):
		return k, 0, ErrDungHan
	case ma == 408 || ma == 429 || ma >= 500:
		s, _ := strconv.Atoi(p.Header.Get("Retry-After"))
		return k, time.Duration(s) * time.Second, ErrBan
	case ma != 200:
		return k, 0, fmt.Errorf("%w (mã %d): %s", ErrMoHinh, ma, catChu(t.Error.Message, 200))
	case hong != nil:
		return k, 0, ErrDoDang
	}
	switch t.StopReason {
	case "refusal":
		return k, 0, ErrTuChoi
	case "end_turn", "stop_sequence":
	default: // hết chỗ viết, hoặc sai khuôn
		return k, 0, ErrDoDang
	}
	for _, x := range t.Content { // phần suy nghĩ có thể đứng trước; lấy khối chữ cuối cùng
		if x.Type == "text" {
			k.Chu = x.Text
		}
	}
	if k.Chu == "" {
		return k, 0, ErrDoDang
	}
	return k, 0, nil
}
