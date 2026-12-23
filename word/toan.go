package word

import "strings"

// latex đổi công thức Equation của Word (OMML) sang LaTeX cho KaTeX.
func latex(n *nut) string {
	var b strings.Builder
	for _, c := range n.con {
		b.WriteString(latexMot(c))
	}
	return b.String()
}

func nhom(n *nut) string {
	if n == nil {
		return "{}"
	}
	return "{" + latex(n) + "}"
}

var hamToan = map[string]bool{"sin": true, "cos": true, "tan": true, "cot": true, "log": true, "ln": true, "lim": true, "max": true, "min": true, "arcsin": true, "arccos": true, "arctan": true, "gcd": true, "deg": true}

var dauTo = map[string]string{"∑": `\sum`, "∏": `\prod`, "∫": `\int`, "∬": `\iint`, "∮": `\oint`, "⋃": `\bigcup`, "⋂": `\bigcap`, "": `\int`}

var dauMu = map[string]string{"\u0302": `\widehat`, "^": `\widehat`, "\u0305": `\overline`, "¯": `\overline`, "\u20d7": `\overrightarrow`, "→": `\overrightarrow`, "\u0307": `\dot`, "\u0308": `\ddot`, "\u0303": `\tilde`, "~": `\tilde`}

func chuToan(s string) string {
	if hamToan[strings.TrimSpace(s)] {
		return `\` + strings.TrimSpace(s) + " "
	}
	var b strings.Builder
	viet := false // đang trong \text{}
	for _, r := range s {
		laViet := r > 0xbf && r < 0x250 && r != '×' && r != '÷' || r >= 0x1ea0 && r <= 0x1ef9
		if laViet && !viet {
			b.WriteString(`\text{`)
			viet = true
		} else if viet && !laViet && !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == ' ') {
			b.WriteString("}")
			viet = false
		}
		switch r {
		case '%', '#', '&', '_', '{', '}', '$':
			b.WriteString(`\` + string(r))
		case '\\':
			b.WriteString(`\backslash `)
		case '−':
			b.WriteString("-")
		case '\u00a0', '\u2009', '\u2003':
			b.WriteString(`\ `)
		case '\u2061', '\u200b', '\u2062':
		case '°':
			b.WriteString(`^\circ `)
		default:
			b.WriteRune(r)
		}
	}
	if viet {
		b.WriteString("}")
	}
	return b.String()
}

func ngoac(s string, mo bool) string {
	switch s {
	case "":
		return "."
	case "{", "}":
		return `\` + s
	case "⟨", "〈":
		return `\langle `
	case "⟩", "〉":
		return `\rangle `
	case "‖":
		return `\|`
	}
	return s
}

func latexMot(n *nut) string {
	e := n.mot("m:e")
	switch n.ten {
	case "m:r":
		var b strings.Builder
		thuong := n.mot("m:rPr", "m:nor").bat()
		for _, c := range n.con {
			if c.ten == "m:t" {
				if thuong {
					b.WriteString(`\text{` + strings.NewReplacer("{", "", "}", "", `\`, "", "$", "", "%", `\%`, "#", `\#`, "&", `\&`, "_", `\_`).Replace(c.chu) + "}")
				} else {
					b.WriteString(chuToan(c.chu))
				}
			}
		}
		return b.String()
	case "m:f":
		tu, mau := nhom(n.mot("m:num")), nhom(n.mot("m:den"))
		switch n.mot("m:fPr", "m:type").val() {
		case "lin", "skw":
			return tu + "/" + mau
		case "noBar":
			return `\genfrac{}{}{0pt}{}` + tu + mau
		}
		return `\dfrac` + tu + mau
	case "m:sSup":
		return nhom(e) + "^" + nhom(n.mot("m:sup"))
	case "m:sSub":
		return nhom(e) + "_" + nhom(n.mot("m:sub"))
	case "m:sSubSup":
		return nhom(e) + "_" + nhom(n.mot("m:sub")) + "^" + nhom(n.mot("m:sup"))
	case "m:sPre":
		return "{}_" + nhom(n.mot("m:sub")) + "^" + nhom(n.mot("m:sup")) + nhom(e)
	case "m:rad":
		if d := n.mot("m:deg"); !n.mot("m:radPr", "m:degHide").bat() && d != nil && latex(d) != "" {
			return `\sqrt[` + latex(d) + "]" + nhom(e)
		}
		return `\sqrt` + nhom(e)
	case "m:d":
		p := n.mot("m:dPr")
		mo, dong, ngan := "(", ")", "|"
		if x := p.mot("m:begChr"); x != nil {
			mo = x.val()
		}
		if x := p.mot("m:endChr"); x != nil {
			dong = x.val()
		}
		if x := p.mot("m:sepChr"); x != nil {
			ngan = x.val()
		}
		var ds []string
		for _, c := range n.con {
			if c.ten == "m:e" {
				ds = append(ds, latex(c))
			}
		}
		return `\left` + ngoac(mo, true) + strings.Join(ds, ngan) + `\right` + ngoac(dong, false)
	case "m:nary":
		k := n.mot("m:naryPr", "m:chr").val()
		s := dauTo[k]
		if s == "" {
			s = k
		}
		if x := n.mot("m:sub"); x != nil && latex(x) != "" {
			s += "_" + nhom(x)
		}
		if x := n.mot("m:sup"); x != nil && latex(x) != "" {
			s += "^" + nhom(x)
		}
		return s + nhom(e)
	case "m:func":
		return latex(orTrong(n.mot("m:fName"))) + nhom(e)
	case "m:limLow":
		x := strings.TrimSpace(latex(orTrong(e)))
		if strings.HasPrefix(x, `\lim`) || strings.HasPrefix(x, `\max`) || strings.HasPrefix(x, `\min`) {
			return x + "_" + nhom(n.mot("m:lim"))
		}
		return `\underset` + nhom(n.mot("m:lim")) + nhom(e)
	case "m:limUpp":
		return `\overset` + nhom(n.mot("m:lim")) + nhom(e)
	case "m:acc":
		k := "\u0302"
		if x := n.mot("m:accPr", "m:chr"); x != nil {
			k = x.val()
		}
		s := dauMu[k]
		if s == "" {
			s = `\widehat`
		}
		return s + nhom(e)
	case "m:bar":
		if n.mot("m:barPr", "m:pos").val() == "top" {
			return `\overline` + nhom(e)
		}
		return `\underline` + nhom(e)
	case "m:groupChr":
		return `\underbrace` + nhom(e)
	case "m:m", "m:eqArr":
		var hang []string
		for _, r := range n.con {
			if n.ten == "m:eqArr" && r.ten == "m:e" {
				hang = append(hang, strings.ReplaceAll(latex(r), `\&`, "&"))
			}
			if r.ten == "m:mr" {
				var o []string
				for _, c := range r.con {
					if c.ten == "m:e" {
						o = append(o, latex(c))
					}
				}
				hang = append(hang, strings.Join(o, " & "))
			}
		}
		if n.ten == "m:m" {
			return `\begin{matrix}` + strings.Join(hang, ` \\ `) + `\end{matrix}`
		}
		return `\begin{aligned}` + strings.Join(hang, ` \\ `) + `\end{aligned}`
	case "m:rPr", "m:ctrlPr", "m:fPr", "m:sSupPr", "m:sSubPr", "m:radPr", "m:dPr", "m:naryPr", "m:oMathParaPr":
		return ""
	}
	return latex(n) // hộp, khung và các thẻ bọc: chỉ lấy phần bên trong
}

func orTrong(n *nut) *nut {
	if n == nil {
		return &nut{}
	}
	return n
}
