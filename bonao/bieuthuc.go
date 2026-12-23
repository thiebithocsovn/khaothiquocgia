// Package bonao là phần “bộ não” soạn đề: bản đồ chương trình, ma trận, dây chuyền soạn câu bằng AI, bộ kiểm định
// và phân tích sau thi. AI chỉ soạn; code tính; giáo viên quyết.
package bonao

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

/*
Máy tính biểu thức dùng để kiểm lại đáp số do AI đưa ra. Chỉ có phép tính, không có vòng lặp, không đọc ghi gì,
nên biểu thức lạ không làm hại được máy chủ.

	số        3   2.5   3,5   pi   e   x (biến)
	phép      + - * / % ^   == != < <= > >=   && || !   (hoặc and, or, not)
	hàm       sqrt canbac(x,n) abs ucln bcnn giaithua C(n,k) A(n,k) sin cos tan ln log exp floor ceil round(x,n) min max nguyento
*/

const (
	bieuThucDai = 2000
	bieuThucSau = 60
)

type giaTri struct {
	so   float64
	dung bool
	laDS bool // là mệnh đề đúng sai, không phải số
}

type mayTinh struct {
	s    []rune
	i    int
	sau  int
	bien map[string]float64
	ham  int // đang ở trong bao nhiêu lớp ngoặc của hàm: ở đó dấu phẩy ngăn các đối số
}

var errThieu = errors.New("biểu thức thiếu một vế")

func tinh(s string, bien map[string]float64) (v giaTri, err error) {
	if len(s) > bieuThucDai {
		return v, errors.New("biểu thức quá dài")
	}
	s = strings.NewReplacer("−", "-", "–", "-", "×", "*", "·", "*", "÷", "/", "≤", "<=", "≥", ">=", "≠", "!=", "π", "pi", "²", "^2", "³", "^3").Replace(s)
	m := &mayTinh{s: []rune(s), bien: bien}
	if v, err = m.hoac(); err != nil {
		return
	}
	if m.bo(); m.i < len(m.s) {
		return v, fmt.Errorf("không hiểu “%s” trong biểu thức", string(m.s[m.i:min(len(m.s), m.i+12)]))
	}
	return
}

// TinhSo tính một biểu thức ra số.
func TinhSo(s string, bien map[string]float64) (float64, error) {
	v, err := tinh(s, bien)
	if err == nil && v.laDS {
		err = errors.New("biểu thức phải ra một số")
	}
	return v.so, err
}

// TinhDungSai tính một mệnh đề so sánh.
func TinhDungSai(s string, bien map[string]float64) (bool, error) {
	v, err := tinh(s, bien)
	if err == nil && !v.laDS {
		err = errors.New("biểu thức phải là một phép so sánh")
	}
	return v.dung, err
}

// GanBang so hai số, bỏ qua sai số làm tròn của máy.
func GanBang(a, b float64) bool {
	return a == b || math.Abs(a-b) <= 1e-9*max(1, math.Abs(a), math.Abs(b))
}

func (m *mayTinh) bo() {
	for m.i < len(m.s) && unicode.IsSpace(m.s[m.i]) {
		m.i++
	}
}

// an nuốt một trong các ký hiệu nếu nó đứng ngay đây. Ký hiệu bằng chữ phải đứng riêng.
func (m *mayTinh) an(ds ...string) string {
	m.bo()
	for _, k := range ds {
		r := []rune(k)
		if m.i+len(r) > len(m.s) || string(m.s[m.i:m.i+len(r)]) != k {
			continue
		}
		if sau := m.i + len(r); unicode.IsLetter(r[0]) && sau < len(m.s) && (unicode.IsLetter(m.s[sau]) || m.s[sau] == '(' && k != "not" && k != "and" && k != "or") {
			continue
		}
		m.i += len(r)
		return k
	}
	return ""
}

func (m *mayTinh) hoac() (giaTri, error) {
	return m.lap(m.va, []string{"||", "or"}, func(_ string, a, b giaTri) (giaTri, error) {
		return logic(a, b, a.dung || b.dung)
	})
}

func (m *mayTinh) va() (giaTri, error) {
	return m.lap(m.soSanh, []string{"&&", "and"}, func(_ string, a, b giaTri) (giaTri, error) {
		return logic(a, b, a.dung && b.dung)
	})
}

func logic(a, b giaTri, d bool) (giaTri, error) {
	if !a.laDS || !b.laDS {
		return giaTri{}, errors.New("“và”, “hoặc” chỉ nối các phép so sánh")
	}
	return giaTri{dung: d, laDS: true}, nil
}

func (m *mayTinh) lap(cap func() (giaTri, error), dau []string, f func(string, giaTri, giaTri) (giaTri, error)) (giaTri, error) {
	a, err := cap()
	for err == nil {
		k := m.an(dau...)
		if k == "" {
			break
		}
		var b giaTri
		if b, err = cap(); err == nil {
			a, err = f(k, a, b)
		}
	}
	return a, err
}

func (m *mayTinh) soSanh() (giaTri, error) {
	a, err := m.tong()
	if err != nil {
		return a, err
	}
	k := m.an("==", "!=", "<=", ">=", "<", ">", "=")
	if k == "" {
		return a, nil
	}
	b, err := m.tong()
	if err != nil {
		return b, err
	}
	if a.laDS || b.laDS {
		return a, errors.New("chỉ so sánh được hai số")
	}
	bang := GanBang(a.so, b.so)
	d := false
	switch k {
	case "==", "=":
		d = bang
	case "!=":
		d = !bang
	case "<":
		d = !bang && a.so < b.so
	case "<=":
		d = bang || a.so < b.so
	case ">":
		d = !bang && a.so > b.so
	case ">=":
		d = bang || a.so > b.so
	}
	return giaTri{dung: d, laDS: true}, nil
}

func soHoc(k string, a, b giaTri) (giaTri, error) {
	if a.laDS || b.laDS {
		return a, errors.New("không cộng trừ nhân chia được mệnh đề")
	}
	x := 0.0
	switch k {
	case "+":
		x = a.so + b.so
	case "-":
		x = a.so - b.so
	case "*":
		x = a.so * b.so
	case "/":
		if b.so == 0 {
			return a, errors.New("chia cho 0")
		}
		x = a.so / b.so
	case "%":
		if b.so == 0 || !nguyen(a.so) || !nguyen(b.so) {
			return a, errors.New("phép chia lấy dư cần hai số nguyên")
		}
		x = math.Mod(math.Mod(math.Round(a.so), math.Round(b.so))+math.Abs(b.so), math.Abs(b.so))
	case "^":
		x = math.Pow(a.so, b.so)
	}
	return huuHan(x)
}

func huuHan(x float64) (giaTri, error) {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return giaTri{}, errors.New("phép tính không ra số xác định")
	}
	return giaTri{so: x}, nil
}

func nguyen(x float64) bool { return math.Abs(x) < 1e15 && GanBang(x, math.Round(x)) }

func (m *mayTinh) tong() (giaTri, error) { return m.lap(m.tich, []string{"+", "-"}, soHoc) }
func (m *mayTinh) tich() (giaTri, error) { return m.lap(m.dau, []string{"*", "/", "%"}, soHoc) }

// dau xử lý dấu đứng trước: -2^2 là -(2^2) như trong toán.
func (m *mayTinh) dau() (giaTri, error) {
	if m.sau++; m.sau > bieuThucSau {
		return giaTri{}, errors.New("biểu thức lồng quá sâu")
	}
	defer func() { m.sau-- }()
	switch m.an("-", "+", "!", "not") {
	case "-":
		v, err := m.dau()
		if err == nil && v.laDS {
			err = errors.New("dấu trừ chỉ đứng trước số")
		}
		v.so = -v.so
		return v, err
	case "+":
		return m.dau()
	case "!", "not":
		v, err := m.dau()
		if err == nil && !v.laDS {
			err = errors.New("phủ định chỉ dùng cho mệnh đề")
		}
		v.dung = !v.dung
		return v, err
	}
	a, err := m.gocThua()
	if err != nil || m.an("^", "**") == "" {
		return a, err
	}
	b, err := m.dau() // lũy thừa tính từ phải sang
	if err != nil {
		return b, err
	}
	return soHoc("^", a, b)
}

func (m *mayTinh) gocThua() (giaTri, error) {
	m.bo()
	if m.i >= len(m.s) {
		return giaTri{}, errThieu
	}
	r := m.s[m.i]
	switch {
	case r == '(':
		m.i++
		cu := m.ham
		m.ham = 0
		v, err := m.hoac()
		m.ham = cu
		if err == nil && m.an(")") == "" {
			err = errors.New("thiếu dấu đóng ngoặc")
		}
		return v, err
	case r >= '0' && r <= '9' || r == '.':
		return m.docSo()
	case unicode.IsLetter(r):
		dau := m.i
		for m.i < len(m.s) && (unicode.IsLetter(m.s[m.i]) || m.s[m.i] == '_' || m.s[m.i] >= '0' && m.s[m.i] <= '9') {
			m.i++
		}
		ten := string(m.s[dau:m.i])
		if m.an("(") != "" {
			return m.goiHam(ten)
		}
		if x, co := m.bien[ten]; co {
			return giaTri{so: x}, nil
		}
		switch strings.ToLower(ten) {
		case "pi":
			return giaTri{so: math.Pi}, nil
		case "e":
			return giaTri{so: math.E}, nil
		}
		return giaTri{}, fmt.Errorf("không biết “%s” là gì", ten)
	}
	return giaTri{}, fmt.Errorf("không hiểu ký hiệu “%c”", r)
}

func (m *mayTinh) docSo() (giaTri, error) {
	dau, cham := m.i, false
	so := func(i int) bool { return i < len(m.s) && m.s[i] >= '0' && m.s[i] <= '9' }
	for ; m.i < len(m.s); m.i++ {
		r := m.s[m.i]
		if so(m.i) {
			continue
		}
		if !cham && (r == '.' || r == ',' && m.ham == 0) && so(m.i+1) {
			cham = true
			continue
		}
		break
	}
	x, err := strconv.ParseFloat(strings.ReplaceAll(string(m.s[dau:m.i]), ",", "."), 64)
	if err != nil {
		return giaTri{}, errors.New("số viết không đúng")
	}
	return giaTri{so: x}, nil
}

func (m *mayTinh) goiHam(ten string) (giaTri, error) {
	var ds []float64
	cu := m.ham
	m.ham = 1
	defer func() { m.ham = cu }()
	for {
		v, err := m.hoac()
		if err != nil {
			return v, err
		}
		if v.laDS {
			return v, errors.New("hàm chỉ nhận số")
		}
		ds = append(ds, v.so)
		if m.an(",", ";") == "" {
			break
		}
	}
	if m.an(")") == "" {
		return giaTri{}, errors.New("thiếu dấu đóng ngoặc")
	}
	h, co := cacHam[ten]
	if !co {
		h, co = cacHam[strings.ToLower(ten)]
	}
	if !co {
		return giaTri{}, fmt.Errorf("không có hàm “%s”", ten)
	}
	if len(ds) < h.it || h.nhieu > 0 && len(ds) > h.nhieu {
		return giaTri{}, fmt.Errorf("hàm “%s” không đủ hoặc thừa số", ten)
	}
	if h.nguyen {
		for i, x := range ds {
			if !nguyen(x) {
				return giaTri{}, fmt.Errorf("hàm “%s” chỉ nhận số nguyên", ten)
			}
			ds[i] = math.Round(x)
		}
	}
	x, err := h.f(ds)
	if err != nil {
		return giaTri{}, err
	}
	if h.menhDe {
		return giaTri{dung: x != 0, laDS: true}, nil
	}
	return huuHan(x)
}

type hamToan struct {
	it, nhieu int // nhieu bằng 0: bao nhiêu cũng được
	nguyen    bool
	menhDe    bool
	f         func([]float64) (float64, error)
}

func mot(f func(float64) float64) hamToan {
	return hamToan{it: 1, nhieu: 1, f: func(x []float64) (float64, error) { return f(x[0]), nil }}
}

func ucln(a, b float64) float64 {
	a, b = math.Abs(a), math.Abs(b)
	for b > 0 {
		a, b = b, math.Mod(a, b)
	}
	return a
}

// chinhHop tính tích n(n-1)…(n-k+1).
func chinhHop(n, k float64) (float64, error) {
	if n < 0 || k < 0 || n > 170 || k > 170 {
		return 0, errors.New("số quá lớn hoặc âm")
	}
	r := 1.0
	for i := 0.0; i < k; i++ {
		r *= n - i
	}
	return r, nil
}

var cacHam = map[string]hamToan{
	"sqrt": mot(math.Sqrt), "can": mot(math.Sqrt), "abs": mot(math.Abs), "sin": mot(math.Sin), "cos": mot(math.Cos), "tan": mot(math.Tan),
	"ln": mot(math.Log), "log": mot(math.Log10), "exp": mot(math.Exp), "floor": mot(math.Floor), "ceil": mot(math.Ceil),
	"do": mot(func(x float64) float64 { return x * math.Pi / 180 }), // sin(do(30))
	"round": {it: 1, nhieu: 2, f: func(x []float64) (float64, error) {
		n := 0.0
		if len(x) == 2 {
			n = x[1]
		}
		if !nguyen(n) || math.Abs(n) > 12 {
			return 0, errors.New("số chữ số làm tròn không hợp lệ")
		}
		p := math.Pow(10, math.Round(n))
		return math.Copysign(math.Floor(math.Abs(x[0])*p+0.5+1e-9), x[0]) / p, nil
	}},
	"canbac": {it: 2, nhieu: 2, f: func(x []float64) (float64, error) {
		if !nguyen(x[1]) || x[1] < 1 || x[0] < 0 && math.Mod(x[1], 2) == 0 {
			return 0, errors.New("căn không xác định")
		}
		r := math.Copysign(math.Pow(math.Abs(x[0]), 1/x[1]), x[0])
		if y := math.Round(r); GanBang(math.Pow(y, x[1]), x[0]) {
			r = y
		}
		return r, nil
	}},
	"ucln": {it: 2, nguyen: true, f: func(x []float64) (float64, error) {
		r := x[0]
		for _, y := range x[1:] {
			r = ucln(r, y)
		}
		return r, nil
	}},
	"bcnn": {it: 2, nguyen: true, f: func(x []float64) (float64, error) {
		r := math.Abs(x[0])
		for _, y := range x[1:] {
			if r == 0 || y == 0 {
				return 0, errors.New("bội chung nhỏ nhất cần các số khác 0")
			}
			r = r / ucln(r, y) * math.Abs(y)
		}
		return r, nil
	}},
	"min": {it: 1, f: func(x []float64) (float64, error) {
		r := x[0]
		for _, y := range x {
			r = min(r, y)
		}
		return r, nil
	}},
	"max": {it: 1, f: func(x []float64) (float64, error) {
		r := x[0]
		for _, y := range x {
			r = max(r, y)
		}
		return r, nil
	}},
	"giaithua": {it: 1, nhieu: 1, nguyen: true, f: func(x []float64) (float64, error) { return chinhHop(x[0], x[0]) }},
	"A":        {it: 2, nhieu: 2, nguyen: true, f: func(x []float64) (float64, error) { return chinhHop(x[0], x[1]) }},
	"C": {it: 2, nhieu: 2, nguyen: true, f: func(x []float64) (float64, error) {
		a, err := chinhHop(x[0], x[1])
		if err != nil {
			return 0, err
		}
		b, err := chinhHop(x[1], x[1])
		if err != nil {
			return 0, err
		}
		return math.Round(a / b), nil
	}},
	"nguyento": {it: 1, nhieu: 1, nguyen: true, menhDe: true, f: func(x []float64) (float64, error) {
		if x[0] > 1e12 {
			return 0, errors.New("số quá lớn")
		}
		if x[0] < 2 {
			return 0, nil
		}
		for i := 2.0; i*i <= x[0]; i++ {
			if math.Mod(x[0], i) == 0 {
				return 0, nil
			}
		}
		return 1, nil
	}},
}
