package main

import (
	"bytes"
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

//go:embed assets/localitati.csv
var seedLocalitati []byte

// Brand: textele care difera intre variantele programului (vezi brand_*.go)
type Brand struct {
	Subtitlu   string `json:"subtitlu"`
	SubtitluEN string `json:"subtitluEN"`
	LocTitlu   string `json:"locTitlu"`
	LocTitluEN string `json:"locTitluEN"`
	LocNota    string `json:"locNota"`
	LocNotaEN  string `json:"locNotaEN"`
	Scopuri    []Scop `json:"-"`
}

type Masina struct {
	ID              int     `json:"id"`
	Sofer           string  `json:"sofer"`           // C3
	ValoareCard     float64 `json:"valoareCard"`     // C4
	NrInmatriculare string  `json:"nrInmatriculare"` // C5
	Categorie       string  `json:"categorie"`       // C5 (optional, dupa "/")
	Combustibil     string  `json:"combustibil"`     // C6
	Oras            string  `json:"oras"`            // C8
	Consum          float64 `json:"consum"`          // L/100km -> E22
	Fisier          string  `json:"fisier"`          // ultimul fisier Excel folosit
}

type Scop struct {
	Text     string `json:"text"`
	Implicit bool   `json:"implicit"`
}

type Agentie struct {
	ID         int    `json:"id"`
	Judet      string `json:"judet"`
	Localitate string `json:"localitate"`
	Adresa     string `json:"adresa"`
	Activ      bool   `json:"activ"`
}

type Coord struct {
	Lat   float64 `json:"lat"`
	Lon   float64 `json:"lon"`
	Sursa string  `json:"sursa"`
	Loc   string  `json:"loc,omitempty"` // ce a gasit harta (ex. London, England, United Kingdom)
}

type Dist struct {
	Km    float64 `json:"km"`
	Sursa string  `json:"sursa"` // osrm | manual
}

type Setari struct {
	KmPerAgentie     float64 `json:"kmPerAgentie"`
	MaxDeplasari     int     `json:"maxDeplasari"`
	LocalMin         float64 `json:"localMin"`
	LocalMax         float64 `json:"localMax"`
	Weekend          bool    `json:"weekend"`
	Circuite         bool    `json:"circuite"`
	DistantaMaxim    float64 `json:"distantaMaxima"`   // km dus, 0 = fara limita
	SeparatorZecimal string  `json:"separatorZecimal"` // "," sau "."
	FormatC7         string  `json:"formatC7"`         // "luna" = Septembrie 2025, "data" = 01.09.2025, "excel" = data Excel
	OrasBaza         string  `json:"orasBaza"`         // orasul de activitate (C8) si punctul de plecare al deplasarilor
	Limba            string  `json:"limba"`            // ro | en (doar interfata)
	Tara             string  `json:"tara"`             // cod ISO pentru cautarea oraselor (ro, hu, de...); gol = orice tara
	FaraSarbatoriRO  bool    `json:"faraSarbatoriRO"`  // nu exclude sarbatorile legale din Romania
	Versiune         int     `json:"versiune"`
}

type Istoric struct {
	MasinaID   int      `json:"masinaId"`
	Luna       string   `json:"luna"` // 2025-09
	Localitati []string `json:"localitati"`
}

type Bon struct {
	Litri   float64 `json:"litri"`
	Data    string  `json:"data"` // yyyy-mm-dd
	Valoare float64 `json:"valoare"`
}

type DB struct {
	Masini     []Masina         `json:"masini"`
	Scopuri    []Scop           `json:"scopuri"`
	Agentii    []Agentie        `json:"agentii"`
	Localitati map[string]Coord `json:"localitati"`
	Distante   map[string]Dist  `json:"distante"`
	Setari     Setari           `json:"setari"`
	Istoric    []Istoric        `json:"istoric"`
	Bonuri     map[string][]Bon `json:"bonuri"`
	mu         sync.Mutex
	path       string
}

var db *DB

func dataDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

func loadDB() *DB {
	d := &DB{path: filepath.Join(dataDir(), "foaie_parcurs_date.json")}
	b, err := os.ReadFile(d.path)
	if err == nil {
		_ = json.Unmarshal(b, d)
	}
	if d.Localitati == nil {
		d.Localitati = map[string]Coord{}
	}
	if d.Distante == nil {
		d.Distante = map[string]Dist{}
	}
	if d.Bonuri == nil {
		d.Bonuri = map[string][]Bon{}
	}
	if len(d.Agentii) == 0 && err != nil {
		d.seed()
	}
	if d.Setari.KmPerAgentie == 0 && d.Setari.MaxDeplasari == 0 {
		d.Setari = Setari{KmPerAgentie: 5, MaxDeplasari: 8, LocalMin: 8, LocalMax: 35, Circuite: true}
	}
	if d.Setari.OrasBaza == "" {
		for _, m := range d.Masini {
			if strings.TrimSpace(m.Oras) != "" {
				d.Setari.OrasBaza = strings.TrimSpace(m.Oras)
				break
			}
		}
	}
	if d.Setari.Versiune < 2 {
		// de la v2 orasele se cauta implicit in orice tara (programul poate fi folosit de oricine)
		d.Setari.Tara = ""
		d.Setari.Versiune = 2
	}
	if d.Setari.FormatC7 == "" {
		d.Setari.FormatC7 = "luna"
	}
	if d.Setari.SeparatorZecimal == "" {
		d.Setari.SeparatorZecimal = ","
	}
	// coordonate implicite pentru localitatile cunoscute (completeaza ce lipseste)
	for _, r := range readCSV(seedLocalitati) {
		if len(r) < 3 {
			continue
		}
		lat, _ := strconv.ParseFloat(r[1], 64)
		lon, _ := strconv.ParseFloat(r[2], 64)
		if _, ok := d.findLoc(r[0]); !ok {
			d.Localitati[r[0]] = Coord{Lat: lat, Lon: lon, Sursa: "implicit"}
		}
	}
	d.save()
	return d
}

func readCSV(b []byte) [][]string {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	r := csv.NewReader(bytes.NewReader(b))
	r.Comma = ';'
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	var out [][]string
	first := true
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		if first {
			first = false
			if len(rec) > 0 && esteAntet(rec[0]) {
				continue
			}
		}
		for i := range rec {
			rec[i] = strings.TrimSpace(rec[i])
		}
		out = append(out, rec)
	}
	return out
}

func (d *DB) seed() {
	d.Scopuri = append([]Scop{}, brand.Scopuri...)
	// nicio masina predefinita: se adauga la prima pornire
	id := 1
	for _, r := range readCSV(seedAgentii) {
		if len(r) < 3 {
			continue
		}
		d.Agentii = append(d.Agentii, Agentie{ID: id, Judet: r[0], Localitate: r[1], Adresa: r[2], Activ: true})
		id++
	}
}

func (d *DB) save() error {
	b, err := json.MarshalIndent(d, "", " ")
	if err != nil {
		return err
	}
	tmp := d.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, d.path)
}

var diac = strings.NewReplacer("ă", "a", "â", "a", "î", "i", "ș", "s", "ş", "s", "ț", "t", "ţ", "t",
	"Ă", "a", "Â", "a", "Î", "i", "Ș", "s", "Ş", "s", "Ț", "t", "Ţ", "t", "-", " ", ".", " ")

func norm(s string) string {
	s = strings.ToLower(diac.Replace(strings.TrimSpace(s)))
	return strings.Join(strings.Fields(s), " ")
}

func (d *DB) findLoc(name string) (string, bool) {
	n := norm(name)
	for k := range d.Localitati {
		if norm(k) == n {
			return k, true
		}
	}
	return name, false
}

// localitate -> numar agentii active
func (d *DB) agentiiPeLocalitate() map[string]int {
	m := map[string]int{}
	names := map[string]string{}
	for _, a := range d.Agentii {
		if !a.Activ || a.Localitate == "" {
			continue
		}
		n := norm(a.Localitate)
		if _, ok := names[n]; !ok {
			names[n] = a.Localitate
		}
		m[names[n]]++
	}
	return m
}

func (d *DB) localitatiCuAgentii() []string {
	m := d.agentiiPeLocalitate()
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func distKey(a, b string) string { return norm(a) + "|" + norm(b) }

func (d *DB) masina(id int) *Masina {
	for i := range d.Masini {
		if d.Masini[i].ID == id {
			return &d.Masini[i]
		}
	}
	return nil
}

// copie a masinii cu orasul de baza al programului (C8 si plecarea deplasarilor)
func (d *DB) masinaCuOras(id int) *Masina {
	m := d.masina(id)
	if m == nil {
		return nil
	}
	c := *m
	if o := strings.TrimSpace(d.Setari.OrasBaza); o != "" {
		c.Oras = o
	}
	return &c
}

func esteAntet(c string) bool {
	switch norm(c) {
	case "judet", "localitate", "county", "region", "regiune", "town", "city", "oras", "locality":
		return true
	}
	return false
}
