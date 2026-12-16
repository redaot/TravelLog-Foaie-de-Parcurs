package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

//go:embed ui.html
var uiHTML []byte

//go:embed assets/icon64.png
var iconPNG []byte

//go:embed i18n.js
var i18nJS []byte

const port = 47821

var lastPing atomic.Int64
var byeAt atomic.Int64
var osrmIncercat = map[string]bool{}

func main() {
	logf, _ := os.OpenFile(filepath.Join(dataDir(), "foaie_parcurs.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if logf != nil {
		log.SetOutput(logf)
	}
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	url := "http://" + addr + "/"
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		// deja pornit: doar deschidem fereastra
		openApp(url)
		return
	}
	db = loadDB()
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(uiHTML)
	})
	mux.HandleFunc("/i18n.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write(i18nJS)
	})
	mux.HandleFunc("/favicon.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write(iconPNG)
	})
	api(mux)
	lastPing.Store(time.Now().Unix())
	go func() {
		for {
			time.Sleep(2 * time.Second)
			now := time.Now().Unix()
			if b := byeAt.Load(); b > 0 && now-b > 4 && lastPing.Load() < b {
				os.Exit(0)
			}
			if now-lastPing.Load() > 600 {
				os.Exit(0)
			}
		}
	}()
	if os.Getenv("FP_NOBROWSER") == "" {
		go func() { time.Sleep(300 * time.Millisecond); openApp(url) }()
	}
	log.Fatal(http.Serve(ln, mux))
}

func jsonOut(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func jsonErr(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(400)
	json.NewEncoder(w).Encode(map[string]string{"eroare": err.Error()})
}

func readJSON(r *http.Request, v any) error {
	return json.NewDecoder(r.Body).Decode(v)
}

type genReq struct {
	MasinaID   int     `json:"masinaId"`
	An         int     `json:"an"`
	Luna       int     `json:"luna"`
	Bonuri     []Bon   `json:"bonuri"`
	Scop       string  `json:"scop"`
	Seed       int64   `json:"seed"`
	Plan       *Plan   `json:"plan"`
	Mod        string  `json:"mod"` // adauga | nou
	Fisier     string  `json:"fisier"`
	Model      string  `json:"model"`
	Foi        []Foaie `json:"foi"`
	Suprascrie bool    `json:"suprascrie"`
}

type Foaie struct {
	An     int   `json:"an"`
	Luna   int   `json:"luna"`
	Bonuri []Bon `json:"bonuri"`
	Plan   *Plan `json:"plan"`
}

func api(mux *http.ServeMux) {
	mux.HandleFunc("/api/ping", func(w http.ResponseWriter, r *http.Request) {
		lastPing.Store(time.Now().Unix())
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("/api/bye", func(w http.ResponseWriter, r *http.Request) {
		byeAt.Store(time.Now().Unix())
	})
	mux.HandleFunc("/api/db", func(w http.ResponseWriter, r *http.Request) {
		db.mu.Lock()
		defer db.mu.Unlock()
		if db.Masini == nil {
			db.Masini = []Masina{}
		}
		if db.Scopuri == nil {
			db.Scopuri = []Scop{}
		}
		if db.Agentii == nil {
			db.Agentii = []Agentie{}
		}
		jsonOut(w, map[string]any{
			"masini": db.Masini, "scopuri": db.Scopuri, "agentii": db.Agentii, "setari": db.Setari, "brand": brand,
			"bonuri": db.Bonuri, "fisierDate": db.path,
		})
	})
	save := func(name string, fn func(r *http.Request) error) {
		mux.HandleFunc("/api/save/"+name, func(w http.ResponseWriter, r *http.Request) {
			db.mu.Lock()
			defer db.mu.Unlock()
			if err := fn(r); err != nil {
				jsonErr(w, err)
				return
			}
			if err := db.save(); err != nil {
				jsonErr(w, err)
				return
			}
			jsonOut(w, map[string]bool{"ok": true})
		})
	}
	save("masini", func(r *http.Request) error {
		var v []Masina
		if err := readJSON(r, &v); err != nil {
			return err
		}
		mx := 0
		for _, m := range v {
			if m.ID > mx {
				mx = m.ID
			}
		}
		for i := range v {
			if v[i].ID == 0 {
				mx++
				v[i].ID = mx
			}
		}
		db.Masini = v
		return nil
	})
	save("scopuri", func(r *http.Request) error {
		var v []Scop
		if err := readJSON(r, &v); err != nil {
			return err
		}
		db.Scopuri = v
		return nil
	})
	save("setari", func(r *http.Request) error {
		return readJSON(r, &db.Setari)
	})
	save("agentii", func(r *http.Request) error {
		var v []Agentie
		if err := readJSON(r, &v); err != nil {
			return err
		}
		mx := 0
		for _, a := range v {
			if a.ID > mx {
				mx = a.ID
			}
		}
		for i := range v {
			if v[i].ID == 0 {
				mx++
				v[i].ID = mx
			}
		}
		db.Agentii = v
		return nil
	})
	mux.HandleFunc("/api/agentii/import", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Cale     string `json:"cale"`
			Inlocuie bool   `json:"inlocuieste"`
		}
		if err := readJSON(r, &q); err != nil {
			jsonErr(w, err)
			return
		}
		b, err := os.ReadFile(q.Cale)
		if err != nil {
			jsonErr(w, err)
			return
		}
		db.mu.Lock()
		defer db.mu.Unlock()
		if q.Inlocuie {
			db.Agentii = nil
		}
		mx := 0
		for _, a := range db.Agentii {
			if a.ID > mx {
				mx = a.ID
			}
		}
		n := 0
		for _, rec := range readCSV(b) {
			var a Agentie
			switch {
			case len(rec) >= 3:
				a = Agentie{Judet: rec[0], Localitate: rec[1], Adresa: rec[2]}
				// coloanele optionale 4-5: latitudine;longitudine (utile in afara Romaniei sau fara internet)
				if len(rec) >= 5 && rec[1] != "" {
					lat, e1 := strconv.ParseFloat(strings.Replace(rec[3], ",", ".", 1), 64)
					lon, e2 := strconv.ParseFloat(strings.Replace(rec[4], ",", ".", 1), 64)
					if e1 == nil && e2 == nil && lat != 0 && lon != 0 {
						if k, ok := db.findLoc(rec[1]); ok {
							delete(db.Localitati, k)
						}
						db.Localitati[rec[1]] = Coord{Lat: lat, Lon: lon, Sursa: "import"}
					}
				}
			case len(rec) == 2:
				a = Agentie{Localitate: rec[0], Adresa: rec[1]}
			case len(rec) == 1 && rec[0] != "":
				a = Agentie{Localitate: rec[0]}
			default:
				continue
			}
			mx++
			a.ID, a.Activ = mx, true
			db.Agentii = append(db.Agentii, a)
			n++
		}
		db.save()
		jsonOut(w, map[string]int{"importate": n})
	})
	mux.HandleFunc("/api/agentii/export", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Cale string `json:"cale"`
		}
		if err := readJSON(r, &q); err != nil || strings.TrimSpace(q.Cale) == "" {
			jsonErr(w, fmt.Errorf("alege fisierul CSV"))
			return
		}
		cale := strings.Trim(strings.TrimSpace(q.Cale), `"`)
		if !strings.HasSuffix(strings.ToLower(cale), ".csv") {
			cale += ".csv"
		}
		db.mu.Lock()
		defer db.mu.Unlock()
		var b strings.Builder
		b.WriteString("\ufeffjudet;localitate;adresa;lat;lon\r\n")
		curat := func(s string) string { return strings.NewReplacer(";", ",", "\r", " ", "\n", " ").Replace(s) }
		n := 0
		for _, a := range db.Agentii {
			lat, lon := "", ""
			if k, ok := db.findLoc(a.Localitate); ok {
				c := db.Localitati[k]
				lat, lon = strconv.FormatFloat(c.Lat, 'f', 5, 64), strconv.FormatFloat(c.Lon, 'f', 5, 64)
			}
			b.WriteString(curat(a.Judet) + ";" + curat(a.Localitate) + ";" + curat(a.Adresa) + ";" + lat + ";" + lon + "\r\n")
			n++
		}
		if err := os.WriteFile(cale, []byte(b.String()), 0644); err != nil {
			jsonErr(w, fmt.Errorf("nu pot salva fisierul: %v", err))
			return
		}
		jsonOut(w, map[string]any{"exportate": n, "cale": cale})
	})
	mux.HandleFunc("/api/genereaza", func(w http.ResponseWriter, r *http.Request) {
		var q genReq
		if err := readJSON(r, &q); err != nil {
			jsonErr(w, err)
			return
		}
		db.mu.Lock()
		defer db.mu.Unlock()
		if q.An < 2000 || q.An > 2100 || q.Luna < 1 || q.Luna > 12 {
			jsonErr(w, fmt.Errorf("luna sau anul invalid"))
			return
		}
		m := db.masinaCuOras(q.MasinaID)
		if m != nil && strings.TrimSpace(m.Oras) == "" {
			jsonErr(w, fmt.Errorf("seteaza orasul de baza in fila Distante"))
			return
		}
		// prima data pentru acest oras: incearca automat distantele rutiere reale
		// si oricand exista locatii noi, fara coordonate (altfel n-ar aparea in trasee)
		if m != nil {
			incercat := osrmIncercat[norm(m.Oras)]
			osrmIncercat[norm(m.Oras)] = true
			for _, l := range db.localitatiCuAgentii() {
				if _, s := db.dist(m.Oras, l); s == "necunoscut" || (s == "estimat" && !incercat) {
					if _, err := db.calcOSRM(m.Oras); err != nil {
						log.Println("osrm:", err)
					}
					break
				}
			}
		}
		if q.Seed == 0 {
			q.Seed = time.Now().UnixNano()
		}
		// bonurile se grupeaza pe luna alimentarii; fiecare luna are foaia ei
		grup := map[[2]int][]Bon{}
		for _, b := range q.Bonuri {
			if b.Litri <= 0 {
				continue
			}
			an, luna := q.An, q.Luna
			if strings.TrimSpace(b.Data) != "" {
				t, ok := parseData(b.Data)
				if !ok {
					jsonErr(w, fmt.Errorf("data \"%s\" nu este valida (foloseste zz.ll.aaaa, ex. 15.12.2026)", b.Data))
					return
				}
				an, luna = t.Year(), int(t.Month())
			}
			grup[[2]int{an, luna}] = append(grup[[2]int{an, luna}], b)
		}
		if len(grup) == 0 {
			jsonErr(w, fmt.Errorf("adauga cel putin un bon cu litri"))
			return
		}
		var luni [][2]int
		for k := range grup {
			luni = append(luni, k)
		}
		sort.Slice(luni, func(i, j int) bool { return luni[i][0]*12+luni[i][1] < luni[j][0]*12+luni[j][1] })
		var foi []Foaie
		var evita []string
		for i, k := range luni {
			p, err := Genereaza(db, m, k[0], k[1], grup[k], q.Scop, q.Seed+int64(i)*7919, evita)
			if err != nil {
				jsonErr(w, fmt.Errorf("%s: %v", numeFoaie(k[0], k[1]), err))
				return
			}
			evita = append(evita, localitatiDinPlan(p, m.Oras)...)
			foi = append(foi, Foaie{k[0], k[1], grup[k], p})
		}
		db.Bonuri[fmt.Sprintf("%d|%04d-%02d", q.MasinaID, q.An, q.Luna)] = q.Bonuri
		db.save()
		jsonOut(w, map[string]any{"foi": foi})
	})
	mux.HandleFunc("/api/salveaza", func(w http.ResponseWriter, r *http.Request) {
		var q genReq
		if err := readJSON(r, &q); err != nil {
			jsonErr(w, err)
			return
		}
		db.mu.Lock()
		defer db.mu.Unlock()
		m := db.masinaCuOras(q.MasinaID)
		if m == nil || len(q.Foi) == 0 {
			jsonErr(w, fmt.Errorf("lipseste masina sau foaia generata"))
			return
		}
		var foi []FoaieDate
		for _, f := range q.Foi {
			if f.Plan == nil {
				continue
			}
			if len(f.Plan.Randuri) > 12 {
				jsonErr(w, fmt.Errorf("%s: foaia are loc doar pentru 12 randuri (10-21)", numeFoaie(f.An, f.Luna)))
				return
			}
			foi = append(foi, FoaieDate{Masina: m, An: f.An, Luna: f.Luna, Bonuri: f.Bonuri, Plan: f.Plan})
		}
		var names []string
		var err error
		cale := strings.Trim(strings.TrimSpace(q.Fisier), `"`)
		if cale == "" {
			jsonErr(w, fmt.Errorf("alege fisierul Excel"))
			return
		}
		if q.Mod == "nou" {
			if !strings.HasSuffix(strings.ToLower(cale), ".xlsx") {
				cale += ".xlsx"
			}
			names, err = scrieFisierNou(cale, foi)
		} else {
			names, err = scrieInRegistru(cale, q.Model, foi, q.Suprascrie)
			if err == nil {
				if orig := db.masina(m.ID); orig != nil {
					orig.Fisier = cale
				}
			}
		}
		if err != nil {
			jsonErr(w, err)
			return
		}
		for _, f := range foi {
			luna := fmt.Sprintf("%04d-%02d", f.An, f.Luna)
			var ist []Istoric
			for _, h := range db.Istoric {
				if !(h.MasinaID == m.ID && h.Luna == luna) {
					ist = append(ist, h)
				}
			}
			db.Istoric = append(ist, Istoric{m.ID, luna, localitatiDinPlan(f.Plan, m.Oras)})
		}
		db.save()
		jsonOut(w, map[string]any{"foi": names, "cale": cale})
	})
	mux.HandleFunc("/api/foi", func(w http.ResponseWriter, r *http.Request) {
		l, err := listaFoi(strings.Trim(r.URL.Query().Get("cale"), `"`))
		if err != nil {
			jsonErr(w, err)
			return
		}
		jsonOut(w, l)
	})
	mux.HandleFunc("/api/alege", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Tip    string `json:"tip"`
			Nume   string `json:"nume"`
			Filtru string `json:"filtru"`
		}
		readJSON(r, &q)
		p, err := fileDialog(q.Tip == "save", q.Nume, q.Filtru)
		if err != nil {
			jsonErr(w, err)
			return
		}
		jsonOut(w, map[string]string{"cale": p})
	})
	mux.HandleFunc("/api/deschide", func(w http.ResponseWriter, r *http.Request) {
		var q struct{ Cale string }
		readJSON(r, &q)
		openFile(q.Cale)
		jsonOut(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("/api/link", func(w http.ResponseWriter, r *http.Request) {
		var q struct{ URL string }
		readJSON(r, &q)
		if strings.HasPrefix(q.URL, "https://") {
			openFile(q.URL)
		}
		jsonOut(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("/api/distante", func(w http.ResponseWriter, r *http.Request) {
		db.mu.Lock()
		defer db.mu.Unlock()
		base := r.URL.Query().Get("oras")
		type row struct {
			Localitate string  `json:"localitate"`
			Agentii    int     `json:"agentii"`
			Km         float64 `json:"km"`
			Sursa      string  `json:"sursa"`
		}
		var out []row
		cnt := db.agentiiPeLocalitate()
		for l, n := range cnt {
			if norm(l) == norm(base) {
				continue
			}
			km, s := db.dist(base, l)
			out = append(out, row{l, n, km, s})
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Km < out[j].Km })
		locBaza := ""
		if k, ok := db.findLoc(base); ok {
			locBaza = db.Localitati[k].Loc
		}
		jsonOut(w, map[string]any{"randuri": out, "loc": locBaza, "agentiiLocale": cnt[func() string {
			for l := range cnt {
				if norm(l) == norm(base) {
					return l
				}
			}
			return base
		}()]})
	})
	mux.HandleFunc("/api/oras", func(w http.ResponseWriter, r *http.Request) {
		var q struct{ Oras string }
		readJSON(r, &q)
		cautare := strings.Join(strings.Fields(q.Oras), " ")
		if cautare == "" {
			jsonErr(w, fmt.Errorf("scrie numele orasului"))
			return
		}
		// "Oras, Tara" -> in foaie (C8) se scrie doar orasul, pe harta se cauta tot textul
		oras := strings.TrimSpace(strings.SplitN(cautare, ",", 2)[0])
		db.mu.Lock()
		defer db.mu.Unlock()
		k, ok := db.findLoc(oras)
		dinLista := ok && !strings.Contains(cautare, ",") && (db.Localitati[k].Sursa == "implicit" || db.Localitati[k].Sursa == "import")
		if dinLista {
			oras = k // aceeasi scriere ca in lista de localitati
		} else {
			tara := db.Setari.Tara
			if strings.Contains(cautare, ",") {
				tara = "" // tara e scrisa in cautare
			}
			c, err := geocode(cautare, tara)
			if err != nil {
				jsonErr(w, fmt.Errorf("nu gasesc orasul \"%s\" (verifica scrierea sau conexiunea la internet): %v", cautare, err))
				return
			}
			if ok {
				delete(db.Localitati, k)
			}
			db.Localitati[oras] = c
			// distantele vechi fata de acest oras nu mai sunt valabile
			for key, v := range db.Distante {
				if v.Sursa != "manual" && (strings.HasPrefix(key, norm(oras)+"|") || strings.HasSuffix(key, "|"+norm(oras))) {
					delete(db.Distante, key)
				}
			}
		}
		db.Setari.OrasBaza = oras
		for i := range db.Masini {
			db.Masini[i].Oras = oras
		}
		osrmIncercat[norm(oras)] = true
		n, err := db.calcOSRM(oras)
		db.save()
		msg := ""
		if err != nil {
			msg = err.Error()
		}
		jsonOut(w, map[string]any{"oras": oras, "loc": db.Localitati[oras].Loc, "calculate": n, "mesaj": msg})
	})
	mux.HandleFunc("/api/distante/osrm", func(w http.ResponseWriter, r *http.Request) {
		var q struct{ Oras string }
		readJSON(r, &q)
		db.mu.Lock()
		defer db.mu.Unlock()
		n, err := db.calcOSRM(q.Oras)
		db.save()
		if err != nil && n == 0 {
			jsonErr(w, err)
			return
		}
		msg := ""
		if err != nil {
			msg = err.Error()
		}
		jsonOut(w, map[string]any{"calculate": n, "mesaj": msg})
	})
	mux.HandleFunc("/api/distante/manual", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			A, B string
			Km   string
		}
		readJSON(r, &q)
		db.mu.Lock()
		defer db.mu.Unlock()
		if strings.TrimSpace(q.Km) == "" {
			delete(db.Distante, distKey(q.A, q.B))
			delete(db.Distante, distKey(q.B, q.A))
		} else {
			km, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(q.Km), ",", ".", 1), 64)
			if err != nil || km < 0 {
				jsonErr(w, fmt.Errorf("km invalid"))
				return
			}
			db.Distante[distKey(q.A, q.B)] = Dist{km, "manual"}
			db.Distante[distKey(q.B, q.A)] = Dist{km, "manual"}
		}
		db.save()
		jsonOut(w, map[string]bool{"ok": true})
	})
}
