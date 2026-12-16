package main

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"fmt"
	"html"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type pkg struct {
	order []string
	files map[string][]byte
	wrap  map[string]string // stil -> stil cu Wrap Text
}

var reMerge22 = regexp.MustCompile(`<mergeCell ref="([FG])10:([F-H])2[12]"\s*/>`)
var reMergeG9 = regexp.MustCompile(`<mergeCell ref="G9:H9"\s*/>`)
var reColEl = regexp.MustCompile(`<col\b[^>]*?/>`)

// "Valoare bon in lei" ramane doar in coloana G: G9 fara H9, coloana G cat G+H, coloana H curata
func doarColoanaG(sheet string) string {
	if !reMergeG9.MatchString(sheet) {
		return sheet // fila model are deja aspectul nou
	}
	sheet = reMergeG9.ReplaceAllString(sheet, "")
	sheet = fixMergeCount(sheet)
	wG, wH, wI := colWidth(sheet, 7), colWidth(sheet, 8), colWidth(sheet, 9)
	if wG > 0 && wH > 0 {
		sheet = setColWidth(sheet, 7, wG+wH)
		if wI <= 0 {
			wI = wH
		}
		sheet = setColWidth(sheet, 8, wI)
	}
	// H9:H22 primeste formatul coloanei I (fara chenare/culoare)
	for r := 9; r <= 22; r++ {
		rs := strconv.Itoa(r)
		sheet = setStyle(sheet, "H"+rs, cellStyle(sheet, "I"+rs))
	}
	return sheet
}

func fixMergeCount(sheet string) string {
	n := strings.Count(sheet, "<mergeCell ")
	re := regexp.MustCompile(`<mergeCells count="\d+"`)
	if n == 0 {
		return regexp.MustCompile(`(?s)<mergeCells[^>]*>\s*</mergeCells>`).ReplaceAllString(sheet, "")
	}
	return re.ReplaceAllString(sheet, `<mergeCells count="`+strconv.Itoa(n)+`"`)
}

func colRange(el string) (int, int) {
	a, _ := strconv.Atoi(attr(reAttr("min"), el))
	b, _ := strconv.Atoi(attr(reAttr("max"), el))
	return a, b
}

func colWidth(sheet string, c int) float64 {
	for _, el := range reColEl.FindAllString(sheet, -1) {
		a, b := colRange(el)
		if c >= a && c <= b {
			w, _ := strconv.ParseFloat(attr(reAttr("width"), el), 64)
			return w
		}
	}
	return 0
}

// seteaza latimea unei coloane, despartind intervalul <col min max> daca e nevoie
func setColWidth(sheet string, c int, w float64) string {
	ws := strconv.FormatFloat(w, 'f', 2, 64)
	done := false
	sheet = reColEl.ReplaceAllStringFunc(sheet, func(el string) string {
		a, b := colRange(el)
		if done || c < a || c > b {
			return el
		}
		done = true
		mk := func(x, y int, width string) string {
			e := regexp.MustCompile(`\smin="\d+"`).ReplaceAllString(el, ` min="`+strconv.Itoa(x)+`"`)
			e = regexp.MustCompile(`\smax="\d+"`).ReplaceAllString(e, ` max="`+strconv.Itoa(y)+`"`)
			if width != "" {
				e = regexp.MustCompile(`\swidth="[^"]*"`).ReplaceAllString(e, ` width="`+width+`"`)
			}
			return e
		}
		out := ""
		if a < c {
			out += mk(a, c-1, "")
		}
		out += mk(c, c, ws)
		if c < b {
			out += mk(c+1, b, "")
		}
		return out
	})
	return sheet
}

// schimba doar stilul unei celule existente (fara valoare)
func setStyle(sheet, ref, style string) string {
	re := regexp.MustCompile(`<c r="` + ref + `"(\s[^>]*?)?(/?>)`)
	return re.ReplaceAllStringFunc(sheet, func(h string) string {
		h = reStyle.ReplaceAllString(h, "")
		if style == "" {
			return h
		}
		return strings.Replace(h, `<c r="`+ref+`"`, `<c r="`+ref+`" s="`+style+`"`, 1)
	})
}

var reCellXfs = regexp.MustCompile(`(?s)<cellXfs\b[^>]*>(.*?)</cellXfs>`)
var reXf = regexp.MustCompile(`(?s)<xf\b[^>]*?(?:/>|>.*?</xf>)`)

// wrapStyle intoarce un stil identic cu cel dat, dar cu "Wrap Text" activ
// (altfel Excel nu afiseaza randurile noi din celula pana la dublu click)
func (p *pkg) wrapStyle(idx string) string {
	if p.wrap == nil {
		p.wrap = map[string]string{}
	}
	if v, ok := p.wrap[idx]; ok {
		return v
	}
	st := string(p.files["xl/styles.xml"])
	m := reCellXfs.FindStringSubmatchIndex(st)
	if m == nil {
		return idx
	}
	inner := st[m[2]:m[3]]
	xfs := reXf.FindAllString(inner, -1)
	i, err := strconv.Atoi(idx)
	if idx == "" {
		i, err = 0, nil
	}
	if err != nil || i >= len(xfs) {
		return idx
	}
	xf := xfs[i]
	if regexp.MustCompile(`wrapText="(1|true)"`).MatchString(xf) {
		p.wrap[idx] = idx
		return idx
	}
	if strings.Contains(xf, "<alignment") {
		al := regexp.MustCompile(`<alignment\b[^>]*?/?>`)
		xf = al.ReplaceAllStringFunc(xf, func(a string) string {
			a = regexp.MustCompile(`\swrapText="[^"]*"`).ReplaceAllString(a, "")
			return strings.Replace(a, "<alignment", `<alignment wrapText="1"`, 1)
		})
	} else if strings.HasSuffix(xf, "/>") {
		xf = strings.TrimSuffix(xf, "/>") + `><alignment horizontal="center" vertical="center" wrapText="1"/></xf>`
	} else {
		xf = strings.Replace(xf, ">", `><alignment horizontal="center" vertical="center" wrapText="1"/>`, 1)
	}
	if !strings.Contains(xf, "applyAlignment") {
		xf = strings.Replace(xf, "<xf ", `<xf applyAlignment="1" `, 1)
	}
	nou := strconv.Itoa(len(xfs))
	newInner := inner + xf
	head := regexp.MustCompile(`\scount="\d+"`).ReplaceAllString(st[m[0]:m[2]], ` count="`+strconv.Itoa(len(xfs)+1)+`"`)
	st = st[:m[0]] + head + newInner + st[m[3]:]
	p.files["xl/styles.xml"] = []byte(st)
	p.wrap[idx] = nou
	return nou
}

type stilOpt struct {
	wrap, centru, chenar bool
	font                 string // fontId de copiat ("" = neschimbat)
}

const chenarComplet = `<border><left style="thin"><color auto="1"/></left><right style="thin"><color auto="1"/></right><top style="thin"><color auto="1"/></top><bottom style="thin"><color auto="1"/></bottom><diagonal/></border>`

// stilVariant intoarce un stil copiat dupa idx, cu centrare, Wrap Text, chenar complet si/sau alt font
func (p *pkg) stilVariant(idx string, o stilOpt) string {
	if p.wrap == nil {
		p.wrap = map[string]string{}
	}
	key := fmt.Sprintf("%s|%v|%v|%v|%s", idx, o.wrap, o.centru, o.chenar, o.font)
	if v, ok := p.wrap[key]; ok {
		return v
	}
	st := string(p.files["xl/styles.xml"])
	m := reCellXfs.FindStringSubmatchIndex(st)
	if m == nil {
		return idx
	}
	xfs := reXf.FindAllString(st[m[2]:m[3]], -1)
	i := 0
	if idx != "" {
		i, _ = strconv.Atoi(idx)
	}
	if i >= len(xfs) {
		return idx
	}
	xf := xfs[i]
	setA := func(x, name, val string) string {
		re := regexp.MustCompile(`\s` + name + `="[^"]*"`)
		head := x[:strings.Index(x, ">")]
		rest := x[len(head):]
		head = re.ReplaceAllString(head, "")
		head = strings.Replace(head, "<xf", `<xf `+name+`="`+val+`"`, 1)
		return head + rest
	}
	// alinierea
	if o.wrap || o.centru {
		al := ""
		if mm := regexp.MustCompile(`<alignment\b[^>]*?/>`).FindString(xf); mm != "" {
			al = mm
		} else {
			al = `<alignment/>`
		}
		nal := al
		set := func(name, val string) {
			nal = regexp.MustCompile(`\s`+name+`="[^"]*"`).ReplaceAllString(nal, "")
			nal = strings.Replace(nal, "<alignment", `<alignment `+name+`="`+val+`"`, 1)
		}
		if o.wrap {
			set("wrapText", "1")
		}
		if o.centru {
			set("vertical", "center")
			set("horizontal", "center")
		}
		if strings.Contains(xf, "<alignment") {
			xf = strings.Replace(xf, al, nal, 1)
		} else if strings.HasSuffix(xf, "/>") {
			xf = strings.TrimSuffix(xf, "/>") + ">" + nal + "</xf>"
		} else {
			j := strings.Index(xf, ">")
			xf = xf[:j+1] + nal + xf[j+1:]
		}
		xf = setA(xf, "applyAlignment", "1")
	}
	if o.font != "" {
		xf = setA(xf, "fontId", o.font)
		xf = setA(xf, "applyFont", "1")
	}
	if o.chenar {
		bid, ok := p.wrap["#chenar"]
		if !ok {
			bm := regexp.MustCompile(`(?s)<borders\b[^>]*>(.*?)</borders>`).FindStringSubmatchIndex(st)
			if bm != nil {
				n := len(regexp.MustCompile(`(?s)<border\b[^>]*?(?:/>|>.*?</border>)`).FindAllString(st[bm[2]:bm[3]], -1))
				head := regexp.MustCompile(`\scount="\d+"`).ReplaceAllString(st[bm[0]:bm[2]], ` count="`+strconv.Itoa(n+1)+`"`)
				st = st[:bm[0]] + head + st[bm[2]:bm[3]] + chenarComplet + st[bm[3]:]
				bid = strconv.Itoa(n)
				p.wrap["#chenar"] = bid
				m = reCellXfs.FindStringSubmatchIndex(st)
			}
		}
		if bid != "" {
			xf = setA(xf, "borderId", bid)
			xf = setA(xf, "applyBorder", "1")
		}
	}
	nou := strconv.Itoa(len(xfs))
	head := regexp.MustCompile(`\scount="\d+"`).ReplaceAllString(st[m[0]:m[2]], ` count="`+strconv.Itoa(len(xfs)+1)+`"`)
	st = st[:m[0]] + head + st[m[2]:m[3]] + xf + st[m[3]:]
	p.files["xl/styles.xml"] = []byte(st)
	p.wrap[key] = nou
	return nou
}

func fontId(p *pkg, idx string) string {
	st := string(p.files["xl/styles.xml"])
	m := reCellXfs.FindStringSubmatch(st)
	if m == nil {
		return ""
	}
	xfs := reXf.FindAllString(m[1], -1)
	i, err := strconv.Atoi(idx)
	if err != nil || i >= len(xfs) {
		return ""
	}
	return attr(reAttr("fontId"), xfs[i][:strings.Index(xfs[i], ">")])
}

// aplica stilul pe toate celulele unei zone comasate (marginile primesc chenarul)
func stilZona(p *pkg, sheet, col string, r1, r2 int, o stilOpt) string {
	nou := p.stilVariant(cellStyle(sheet, col+strconv.Itoa(r1)), o)
	for r := r1; r <= r2; r++ {
		ref := col + strconv.Itoa(r)
		if !regexp.MustCompile(`<c r="` + ref + `"[\s/>]`).MatchString(sheet) {
			sheet = setCell(sheet, ref, cell{})
		}
		sheet = setStyle(sheet, ref, nou)
	}
	return sheet
}

func cellStyle(sheet, ref string) string {
	re := regexp.MustCompile(`<c r="` + ref + `"(\s[^>]*?)?/?>`)
	if m := re.FindString(sheet); m != "" {
		if s := reStyle.FindStringSubmatch(m); s != nil {
			return s[1]
		}
	}
	return ""
}

// seteaza celula cu text pe mai multe randuri, cu Wrap Text activ
func setCellWrap(p *pkg, sheet, ref string, c cell) string {
	sheet = setCell(sheet, ref, c)
	old := cellStyle(sheet, ref)
	nou := p.wrapStyle(old)
	if nou == old {
		return sheet
	}
	re := regexp.MustCompile(`<c r="` + ref + `"(\s[^>]*?)?(/?>)`)
	return re.ReplaceAllStringFunc(sheet, func(h string) string {
		if reStyle.MatchString(h) {
			return reStyle.ReplaceAllString(h, ` s="`+nou+`"`)
		}
		return strings.Replace(h, `<c r="`+ref+`"`, `<c r="`+ref+`" s="`+nou+`"`, 1)
	})
}

func readPkg(b []byte) (*pkg, error) {
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, fmt.Errorf("fisierul nu este un .xlsx valid: %v", err)
	}
	p := &pkg{files: map[string][]byte{}}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		p.order = append(p.order, f.Name)
		p.files[f.Name] = data
	}
	return p, nil
}

func (p *pkg) put(name string, data []byte) {
	if _, ok := p.files[name]; !ok {
		p.order = append(p.order, name)
	}
	p.files[name] = data
}

func (p *pkg) del(name string) {
	delete(p.files, name)
	for i, n := range p.order {
		if n == name {
			p.order = append(p.order[:i], p.order[i+1:]...)
			break
		}
	}
}

func (p *pkg) bytes() ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	// [Content_Types].xml primul
	names := append([]string{}, p.order...)
	sort.SliceStable(names, func(i, j int) bool { return names[i] == "[Content_Types].xml" && names[j] != "[Content_Types].xml" })
	for _, n := range names {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Deflate, Modified: time.Now()})
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(p.files[n]); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ---------- celule ----------

type cell struct {
	kind int // 0 gol, 1 text, 2 numar, 3 formula
	s    string
	n    float64
	v    string // rezultatul text al unei formule (kind 4)
}

func txt(s string) cell            { return cell{kind: 1, s: s} }
func num(n float64) cell           { return cell{kind: 2, n: n} }
func fml(f string, v float64) cell { return cell{kind: 3, s: f, n: v} }

var reStyle = regexp.MustCompile(`\ss="(\d+)"`)

func fmtNum(n float64) string { return strconv.FormatFloat(n, 'f', -1, 64) }

func cellXML(ref, style string, c cell) string {
	st := ""
	if style != "" {
		st = ` s="` + style + `"`
	}
	switch c.kind {
	case 1:
		return `<c r="` + ref + `"` + st + ` t="inlineStr"><is><t xml:space="preserve">` + html.EscapeString(c.s) + `</t></is></c>`
	case 2:
		return `<c r="` + ref + `"` + st + `><v>` + fmtNum(c.n) + `</v></c>`
	case 3:
		return `<c r="` + ref + `"` + st + `><f>` + html.EscapeString(c.s) + `</f><v>` + fmtNum(c.n) + `</v></c>`
	case 4: // formula cu rezultat text
		return `<c r="` + ref + `"` + st + ` t="str"><f>` + html.EscapeString(c.s) + `</f><v>` + html.EscapeString(c.v) + `</v></c>`
	}
	return `<c r="` + ref + `"` + st + `/>`
}

func colNum(ref string) int {
	n := 0
	for _, ch := range ref {
		if ch >= 'A' && ch <= 'Z' {
			n = n*26 + int(ch-'A'+1)
		} else {
			break
		}
	}
	return n
}

func rowNum(ref string) int {
	i := strings.IndexFunc(ref, func(r rune) bool { return r >= '0' && r <= '9' })
	n, _ := strconv.Atoi(ref[i:])
	return n
}

var reCellRef = regexp.MustCompile(`<c r="([A-Z]+\d+)"`)

func setCell(sheet, ref string, c cell) string {
	re := regexp.MustCompile(`(?s)<c r="` + ref + `"(?:\s[^>]*?)?(?:/>|>.*?</c>)`)
	loc := re.FindStringIndex(sheet)
	if loc != nil {
		old := sheet[loc[0]:loc[1]]
		head := old
		if i := strings.Index(old, ">"); i >= 0 {
			head = old[:i]
		}
		style := ""
		if m := reStyle.FindStringSubmatch(head); m != nil {
			style = m[1]
		}
		return sheet[:loc[0]] + cellXML(ref, style, c) + sheet[loc[1]:]
	}
	// celula nu exista: o inseram in rand
	rn := rowNum(ref)
	reRow := regexp.MustCompile(`(?s)<row r="` + strconv.Itoa(rn) + `"[^>]*?(?:/>|>.*?</row>)`)
	rl := reRow.FindStringIndex(sheet)
	newCell := cellXML(ref, "", c)
	if rl == nil {
		// inseram randul in ordine
		rowXML := `<row r="` + strconv.Itoa(rn) + `">` + newCell + `</row>`
		reAll := regexp.MustCompile(`<row r="(\d+)"`)
		for _, m := range reAll.FindAllStringSubmatchIndex(sheet, -1) {
			n, _ := strconv.Atoi(sheet[m[2]:m[3]])
			if n > rn {
				return sheet[:m[0]] + rowXML + sheet[m[0]:]
			}
		}
		if i := strings.Index(sheet, "</sheetData>"); i >= 0 {
			return sheet[:i] + rowXML + sheet[i:]
		}
		return strings.Replace(sheet, "<sheetData/>", "<sheetData>"+rowXML+"</sheetData>", 1)
	}
	row := sheet[rl[0]:rl[1]]
	if strings.HasSuffix(row, "/>") && !strings.Contains(row, "<c ") {
		row = strings.TrimSuffix(row, "/>") + ">" + newCell + "</row>"
	} else {
		col := colNum(ref)
		inserted := false
		for _, m := range reCellRef.FindAllStringSubmatchIndex(row, -1) {
			if colNum(row[m[2]:m[3]]) > col {
				row = row[:m[0]] + newCell + row[m[0]:]
				inserted = true
				break
			}
		}
		if !inserted {
			row = strings.TrimSuffix(row, "</row>") + newCell + "</row>"
		}
	}
	return sheet[:rl[0]] + row + sheet[rl[1]:]
}

func excelDate(t time.Time) float64 {
	return float64(t.Sub(time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)).Hours() / 24)
}

func fmtRO(n float64) string {
	s := strconv.FormatFloat(n, 'f', 2, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	return strings.Replace(s, ".", sepZ(), 1)
}

// separatorul zecimal ales in program pentru textele din F10/G10
// C7 ca text fix, ca sa arate la fel in Excel si Google Sheets, indiferent de limba
func valoareC7(an, luna int) cell {
	f := "luna"
	if db != nil {
		f = db.Setari.FormatC7
	}
	switch f {
	case "data":
		return txt(fmt.Sprintf("01.%02d.%d", luna, an))
	case "excel":
		return num(excelDate(time.Date(an, time.Month(luna), 1, 0, 0, 0, 0, time.UTC)))
	}
	return txt(numeFoaie(an, luna))
}

func virgula2(n float64) string {
	return strings.Replace(strconv.FormatFloat(n, 'f', 2, 64), ".", ",", 1)
}

// numar: cu separator "," se scrie ca text cu virgula (arata la fel in orice Excel / Google Sheets)
func numSep(n float64) cell {
	n = float64(cents(n)) / 100
	if sepZ() == "," {
		return txt(strings.Replace(strconv.FormatFloat(n, 'f', -1, 64), ".", ",", 1))
	}
	return num(n)
}

var reIgnored = regexp.MustCompile(`(?s)<ignoredErrors>.*?</ignoredErrors>|<ignoredErrors/>`)

// ascunde triunghiul verde "numar stocat ca text" pentru D10:E22
func ignoraTextNumeric(sheet string) string {
	sheet = reIgnored.ReplaceAllString(sheet, "")
	el := `<ignoredErrors><ignoredError sqref="C4 D10:E22" numberStoredAsText="1"/></ignoredErrors>`
	for _, t := range []string{"<smartTags", "<drawing", "<legacyDrawing", "<legacyDrawingHF", "<drawingHF", "<picture", "<oleObjects", "<controls", "<webPublishItems", "<tableParts", "<extLst", "</worksheet>"} {
		if i := strings.Index(sheet, t); i >= 0 {
			return sheet[:i] + el + sheet[i:]
		}
	}
	return sheet
}

func sepZ() string {
	if db != nil && db.Setari.SeparatorZecimal == "." {
		return "."
	}
	return ","
}

type FoaieDate struct {
	Masina *Masina
	An     int
	Luna   int
	Bonuri []Bon
	Plan   *Plan
}

func fillSheet(p *pkg, sheet string, f FoaieDate) string {
	// F22 si G22 nu mai fac parte din celulele comasate ale bonurilor (F10:F21, G10:G21),
	// iar G nu se mai comaseaza cu H (G10:G21 doar pe verticala)
	sheet = reMerge22.ReplaceAllString(sheet, `<mergeCell ref="${1}10:${1}21"/>`)
	sheet = doarColoanaG(sheet)
	m := f.Masina
	c5 := m.NrInmatriculare
	if strings.TrimSpace(m.Categorie) != "" {
		c5 += " / " + m.Categorie
	}
	sheet = setCell(sheet, "C3", txt(m.Sofer))
	sheet = setCell(sheet, "C4", num(m.ValoareCard))
	sheet = setCell(sheet, "C5", txt(c5))
	sheet = setCell(sheet, "C6", txt(m.Combustibil))
	sheet = setCell(sheet, "C7", valoareC7(f.An, f.Luna))
	sheet = setCell(sheet, "C8", txt(m.Oras))
	var total float64
	for i := 0; i < 12; i++ {
		r := strconv.Itoa(10 + i)
		if i < len(f.Plan.Randuri) {
			x := f.Plan.Randuri[i]
			sheet = setCell(sheet, "A"+r, txt(x.Data))
			sheet = setCell(sheet, "B"+r, txt(x.Traseu))
			sheet = setCell(sheet, "C"+r, txt(x.Scop))
			sheet = setCell(sheet, "D"+r, numSep(x.Km))
			total += x.Km
		} else {
			for _, col := range []string{"A", "B", "C", "D"} {
				sheet = setCell(sheet, col+r, cell{})
			}
		}
	}
	var litri float64
	var fl, gl []string
	for _, b := range f.Bonuri {
		if b.Litri <= 0 {
			continue
		}
		litri += b.Litri
		d := b.Data
		if t, ok := parseData(b.Data); ok {
			d = t.Format("02.01.2006")
		}
		fl = append(fl, fmtRO(b.Litri)+" L\n"+d)
		gl = append(gl, strings.Replace(strconv.FormatFloat(b.Valoare, 'f', 2, 64), ".", sepZ(), 1))
	}
	litri = float64(cents(litri)) / 100
	sheet = setCell(sheet, "E10", numSep(litri))
	// G10: fiecare valoare pe acelasi rand cu litrii bonului din F10 (acelasi numar de randuri)
	g := strings.Join(gl, "\n\n\n")
	if len(gl) > 0 {
		g += "\n"
	}
	sheet = setCell(sheet, "F10", txt(strings.Join(fl, "\n\n")))
	sheet = setCell(sheet, "G10", txt(g))
	// E10:E21, F10:F21, G10:G21 centrate pe mijloc, cu chenar; F si G cu Wrap Text,
	// G cu acelasi font ca F ca valorile sa stea in dreptul litrilor
	fontF := fontId(p, cellStyle(sheet, "F10"))
	sheet = stilZona(p, sheet, "E", 10, 21, stilOpt{centru: true, chenar: true})
	sheet = stilZona(p, sheet, "F", 10, 21, stilOpt{wrap: true, centru: true, chenar: true})
	sheet = stilZona(p, sheet, "G", 10, 21, stilOpt{wrap: true, centru: true, chenar: true, font: fontF})
	sheet = stilZona(p, sheet, "F", 22, 22, stilOpt{chenar: true})
	sheet = stilZona(p, sheet, "G", 22, 22, stilOpt{chenar: true})
	sheet = stilZona(p, sheet, "G", 9, 9, stilOpt{wrap: true, centru: true}) // antetul incape in coloana G
	totD := float64(cents(total)) / 100
	totE := float64(cents(litri/m.Consum*100)) / 100
	if sepZ() == "," {
		// valorile sunt text cu virgula; formulele le citesc indiferent de setarile regionale
		// (MID(1/2,2,1) = separatorul zecimal al calculatorului) si afiseaza rezultatul tot cu virgula
		dec := `MID(1/2,2,1)`
		sumD := `SUMPRODUCT(--(0&SUBSTITUTE(D10:D21,",",` + dec + `)))`
		valE := `(--SUBSTITUTE(0&E10,",",` + dec + `))/` + fmtNum(m.Consum) + `*100`
		sheet = setCell(sheet, "D22", cell{kind: 4, s: `SUBSTITUTE(FIXED(` + sumD + `,2,TRUE),` + dec + `,",")`, v: virgula2(totD)})
		sheet = setCell(sheet, "E22", cell{kind: 4, s: `SUBSTITUTE(FIXED(` + valE + `,2,TRUE),` + dec + `,",")`, v: virgula2(totE)})
		sheet = ignoraTextNumeric(sheet)
	} else {
		sheet = setCell(sheet, "D22", fml("SUM(D10:D21)", totD))
		sheet = setCell(sheet, "E22", fml("E10/"+fmtNum(m.Consum)+"*100", totE))
	}
	return sheet
}

func numeFoaie(an, luna int) string { return luniRO[luna-1] + " " + strconv.Itoa(an) }

// ---------- workbook ----------

var reSheetEl = regexp.MustCompile(`<sheet\s[^>]*?/>`)
var reAttr = func(a string) *regexp.Regexp { return regexp.MustCompile(`\s` + a + `="([^"]*)"`) }
var reName, reSheetID, reRID = reAttr("name"), reAttr("sheetId"), reAttr("r:id")
var reRel = regexp.MustCompile(`<Relationship\s[^>]*?/>`)
var reId, reTarget, reType = reAttr("Id"), reAttr("Target"), reAttr("Type")

type sheetInfo struct{ Name, RID, Target string }

func attr(re *regexp.Regexp, s string) string {
	if m := re.FindStringSubmatch(s); m != nil {
		return html.UnescapeString(m[1])
	}
	return ""
}

func (p *pkg) sheets() []sheetInfo {
	rels := map[string]string{}
	for _, r := range reRel.FindAllString(string(p.files["xl/_rels/workbook.xml.rels"]), -1) {
		t := attr(reTarget, r)
		if strings.HasPrefix(t, "/") {
			t = strings.TrimPrefix(t, "/")
		} else {
			t = path.Join("xl", t)
		}
		rels[attr(reId, r)] = t
	}
	var out []sheetInfo
	for _, s := range reSheetEl.FindAllString(string(p.files["xl/workbook.xml"]), -1) {
		id := attr(reRID, s)
		out = append(out, sheetInfo{attr(reName, s), id, rels[id]})
	}
	return out
}

func relsPath(part string) string {
	return path.Join(path.Dir(part), "_rels", path.Base(part)+".rels")
}

func maxNum(p *pkg, prefix string) int {
	re := regexp.MustCompile("^" + regexp.QuoteMeta(prefix) + `(\d+)\.xml$`)
	mx := 0
	for n := range p.files {
		if m := re.FindStringSubmatch(n); m != nil {
			v, _ := strconv.Atoi(m[1])
			if v > mx {
				mx = v
			}
		}
	}
	return mx
}

func uniqueName(p *pkg, name string) string {
	ex := map[string]bool{}
	for _, s := range p.sheets() {
		ex[strings.ToLower(s.Name)] = true
	}
	if !ex[strings.ToLower(name)] {
		return name
	}
	for i := 2; ; i++ {
		n := fmt.Sprintf("%s (%d)", name, i)
		if !ex[strings.ToLower(n)] {
			return n
		}
	}
}

func addOverride(p *pkg, part, ctype string) {
	ct := string(p.files["[Content_Types].xml"])
	if strings.Contains(ct, `PartName="/`+part+`"`) {
		return
	}
	ct = strings.Replace(ct, "</Types>", `<Override PartName="/`+part+`" ContentType="`+ctype+`"/></Types>`, 1)
	p.files["[Content_Types].xml"] = []byte(ct)
}

const ctSheet = "application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"
const ctDrawing = "application/vnd.openxmlformats-officedocument.drawing+xml"
const relDrawing = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/drawing"

func setFullCalc(p *pkg) {
	wb := string(p.files["xl/workbook.xml"])
	if m := regexp.MustCompile(`<calcPr[^>]*?/?>`).FindStringIndex(wb); m != nil {
		el := wb[m[0]:m[1]]
		if !strings.Contains(el, "fullCalcOnLoad") {
			el2 := strings.Replace(el, "<calcPr", `<calcPr fullCalcOnLoad="1"`, 1)
			wb = wb[:m[0]] + el2 + wb[m[1]:]
		}
	} else {
		for _, after := range []string{"</definedNames>", "</externalReferences>", "</sheets>"} {
			if i := strings.Index(wb, after); i >= 0 {
				i += len(after)
				wb = wb[:i] + `<calcPr fullCalcOnLoad="1"/>` + wb[i:]
				break
			}
		}
	}
	p.files["xl/workbook.xml"] = []byte(wb)
	// calcChain se reface automat de Excel
	if _, ok := p.files["xl/calcChain.xml"]; ok {
		p.del("xl/calcChain.xml")
		ct := regexp.MustCompile(`<Override[^>]*calcChain[^>]*/>`).ReplaceAllString(string(p.files["[Content_Types].xml"]), "")
		p.files["[Content_Types].xml"] = []byte(ct)
		rels := regexp.MustCompile(`<Relationship[^>]*calcChain[^>]*/>`).ReplaceAllString(string(p.files["xl/_rels/workbook.xml.rels"]), "")
		p.files["xl/_rels/workbook.xml.rels"] = []byte(rels)
	}
}

// adauga o fila noua in registru, copiata dupa foaia model.
// Daca exista deja fila lunii si suprascrie=true, o inlocuieste pe loc (aceeasi pozitie).
func adaugaFoaie(p *pkg, model string, f FoaieDate, suprascrie bool) (string, error) {
	shs := p.sheets()
	if len(shs) == 0 {
		return "", fmt.Errorf("registrul nu are file")
	}
	src := shs[len(shs)-1]
	if model != "" {
		found := false
		for _, s := range shs {
			if s.Name == model {
				src, found = s, true
			}
		}
		if !found {
			return "", fmt.Errorf("fila model \"%s\" nu exista in fisier", model)
		}
	}
	data, ok := p.files[src.Target]
	if !ok {
		return "", fmt.Errorf("nu gasesc continutul filei \"%s\"", src.Name)
	}
	sheet := string(data)
	sheet = strings.Replace(sheet, ` tabSelected="1"`, "", -1)
	newN := maxNum(p, "xl/worksheets/sheet") + 1
	newPart := fmt.Sprintf("xl/worksheets/sheet%d.xml", newN)
	var existenta *sheetInfo
	if suprascrie {
		for _, s := range shs {
			if strings.EqualFold(strings.TrimSpace(s.Name), numeFoaie(f.An, f.Luna)) {
				s := s
				existenta = &s
				break
			}
		}
	}
	srcRels, hasRels := p.files[relsPath(src.Target)]
	if existenta != nil {
		newPart = existenta.Target
		p.del(relsPath(newPart)) // relatiile vechi ale filei inlocuite
	}

	// relatii: pastram doar desenul (imaginea/logo-ul)
	keep := map[string]bool{}
	if rb, ok := srcRels, hasRels; ok {
		var out []string
		for _, r := range reRel.FindAllString(string(rb), -1) {
			if attr(reType, r) != relDrawing {
				continue
			}
			tgt := path.Join(path.Dir(src.Target), attr(reTarget, r))
			dd, ok := p.files[tgt]
			if !ok {
				continue
			}
			dn := maxNum(p, "xl/drawings/drawing") + 1
			newD := fmt.Sprintf("xl/drawings/drawing%d.xml", dn)
			p.put(newD, dd)
			if drr, ok := p.files[relsPath(tgt)]; ok {
				p.put(relsPath(newD), drr)
			}
			addOverride(p, newD, ctDrawing)
			id := attr(reId, r)
			keep[id] = true
			out = append(out, fmt.Sprintf(`<Relationship Id="%s" Type="%s" Target="../drawings/drawing%d.xml"/>`, id, relDrawing, dn))
		}
		if len(out) > 0 {
			p.put(relsPath(newPart), []byte(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`+"\n"+`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`+strings.Join(out, "")+`</Relationships>`))
		}
	}
	// eliminam elementele care trimit la relatii necopiate (comentarii, linkuri, tabele)
	reRef := regexp.MustCompile(`(?s)<(legacyDrawing|legacyDrawingHF|drawing|picture|oleObjects|controls|tableParts)\b[^>]*?(?:/>|>.*?</(?:legacyDrawing|legacyDrawingHF|drawing|picture|oleObjects|controls|tableParts)>)`)
	sheet = reRef.ReplaceAllStringFunc(sheet, func(s string) string {
		if id := attr(reRID, s); id != "" && keep[id] && strings.HasPrefix(s, "<drawing") {
			return s
		}
		return ""
	})
	sheet = regexp.MustCompile(`(?s)<hyperlinks>.*?</hyperlinks>`).ReplaceAllString(sheet, "")

	sheet = fillSheet(p, sheet, f)
	p.put(newPart, []byte(sheet))
	addOverride(p, newPart, ctSheet)
	if existenta != nil {
		setFullCalc(p)
		return existenta.Name, nil
	}

	// workbook.xml + rels
	name := uniqueName(p, numeFoaie(f.An, f.Luna))
	rels := string(p.files["xl/_rels/workbook.xml.rels"])
	rid := "rIdFP1"
	for i := 1; strings.Contains(rels, `Id="`+rid+`"`); i++ {
		rid = fmt.Sprintf("rIdFP%d", i)
	}
	rels = strings.Replace(rels, "</Relationships>", `<Relationship Id="`+rid+`" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet`+strconv.Itoa(newN)+`.xml"/></Relationships>`, 1)
	p.files["xl/_rels/workbook.xml.rels"] = []byte(rels)
	wb := string(p.files["xl/workbook.xml"])
	maxID := 0
	for _, s := range reSheetEl.FindAllString(wb, -1) {
		v, _ := strconv.Atoi(attr(reSheetID, s))
		if v > maxID {
			maxID = v
		}
	}
	el := fmt.Sprintf(`<sheet name="%s" sheetId="%d" r:id="%s"/>`, html.EscapeString(name), maxID+1, rid)
	wb = strings.Replace(wb, "</sheets>", el+"</sheets>", 1)
	p.files["xl/workbook.xml"] = []byte(wb)
	setFullCalc(p)
	return name, nil
}

func scrieInRegistru(cale, model string, foi []FoaieDate, suprascrie bool) ([]string, error) {
	b, err := os.ReadFile(cale)
	if err != nil {
		return nil, fmt.Errorf("nu pot citi fisierul: %v", err)
	}
	p, err := readPkg(b)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, f := range foi {
		name, err := adaugaFoaie(p, model, f, suprascrie)
		if err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	out, err := p.bytes()
	if err != nil {
		return nil, err
	}
	// copie de siguranta
	bak := strings.TrimSuffix(cale, filepath.Ext(cale)) + " - backup.xlsx"
	_ = os.WriteFile(bak, b, 0644)
	tmp := cale + ".tmp"
	if err := os.WriteFile(tmp, out, 0644); err != nil {
		return nil, fmt.Errorf("nu pot scrie: %v", err)
	}
	if err := os.Rename(tmp, cale); err != nil {
		os.Remove(tmp)
		return nil, fmt.Errorf("nu pot salva fisierul (este deschis in Excel? inchide-l si incearca din nou): %v", err)
	}
	return names, nil
}

func scrieFisierNou(cale string, foi []FoaieDate) ([]string, error) {
	if len(foi) == 0 {
		return nil, fmt.Errorf("nimic de salvat")
	}
	p, err := readPkg(sablonXLSX)
	if err != nil {
		return nil, err
	}
	f := foi[0]
	sheet := fillSheet(p, string(p.files["xl/worksheets/sheet1.xml"]), f)
	p.files["xl/worksheets/sheet1.xml"] = []byte(sheet)
	first := numeFoaie(f.An, f.Luna)
	wb := strings.Replace(string(p.files["xl/workbook.xml"]), `name="Model"`, `name="`+html.EscapeString(first)+`"`, 1)
	p.files["xl/workbook.xml"] = []byte(wb)
	names := []string{first}
	for _, f := range foi[1:] {
		n, err := adaugaFoaie(p, first, f, false)
		if err != nil {
			return nil, err
		}
		names = append(names, n)
	}
	setFullCalc(p)
	out, err := p.bytes()
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(cale, out, 0644); err != nil {
		return nil, fmt.Errorf("nu pot salva fisierul (este deschis in Excel?): %v", err)
	}
	return names, nil
}

func listaFoi(cale string) ([]string, error) {
	b, err := os.ReadFile(cale)
	if err != nil {
		return nil, err
	}
	p, err := readPkg(b)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, s := range p.sheets() {
		out = append(out, s.Name)
	}
	return out, nil
}
