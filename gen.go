package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
	"time"
)

type Rand struct {
	Data   string  `json:"data"` // dd.mm.yyyy
	Traseu string  `json:"traseu"`
	Scop   string  `json:"scop"`
	Km     float64 `json:"km"`
}

type Plan struct {
	Randuri    []Rand   `json:"randuri"`
	TintaKm    float64  `json:"tintaKm"`
	TotalKm    float64  `json:"totalKm"`
	Litri      float64  `json:"litri"`
	Avertizari []string `json:"avertizari"`
}

var luniRO = []string{"Ianuarie", "Februarie", "Martie", "Aprilie", "Mai", "Iunie", "Iulie", "August", "Septembrie", "Octombrie", "Noiembrie", "Decembrie"}

func orthodoxEaster(y int) time.Time {
	a, b, c := y%4, y%7, y%19
	d := (19*c + 15) % 30
	e := (2*a + 4*b - d + 34) % 7
	month := (d + e + 114) / 31
	day := (d+e+114)%31 + 1
	// calendar iulian -> gregorian (+13 zile pentru 1900-2099)
	return time.Date(y, time.Month(month), day, 0, 0, 0, 0, time.UTC).AddDate(0, 0, 13)
}

func sarbatori(y int) map[string]bool {
	m := map[string]bool{}
	add := func(t time.Time) { m[t.Format("2006-01-02")] = true }
	for _, md := range [][2]int{{1, 1}, {1, 2}, {1, 6}, {1, 7}, {1, 24}, {5, 1}, {6, 1}, {8, 15}, {11, 30}, {12, 1}, {12, 25}, {12, 26}} {
		add(time.Date(y, time.Month(md[0]), md[1], 0, 0, 0, 0, time.UTC))
	}
	p := orthodoxEaster(y)
	for _, off := range []int{-2, 0, 1, 49, 50} {
		add(p.AddDate(0, 0, off))
	}
	return m
}

func cents(x float64) int64 { return int64(math.Round(x * 100)) }

type cand struct {
	traseu  []string // localitati intermediare
	km      int64    // cents, dus-intors
	agentii int
}

// parseData accepta 15.12.2026, 15/12/2026, 15-12-2026, 15.12.26 si 2026-12-15
func parseData(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	for _, f := range []string{"02.01.2006", "2.1.2006", "02/01/2006", "2/1/2006", "02-01-2006", "2-1-2006", "02.01.06", "2.1.06", "2006-01-02"} {
		if t, err := time.Parse(f, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func Genereaza(d *DB, m *Masina, an, luna int, bonuri []Bon, scop string, seed int64, evita []string) (*Plan, error) {
	if m == nil {
		return nil, fmt.Errorf("alege o masina")
	}
	if m.Consum <= 0 {
		return nil, fmt.Errorf("consumul masinii (L/100km) trebuie completat")
	}
	var litri float64
	var primaData time.Time
	for _, b := range bonuri {
		if b.Litri <= 0 {
			continue
		}
		litri += b.Litri
		if t, ok := parseData(b.Data); ok {
			if primaData.IsZero() || t.Before(primaData) {
				primaData = t
			}
		}
	}
	if litri <= 0 {
		return nil, fmt.Errorf("adauga cel putin un bon cu litri")
	}
	r := rand.New(rand.NewSource(seed))
	st := d.Setari
	tinta := cents(litri / m.Consum * 100)
	base := m.Oras
	plan := &Plan{Litri: litri, TintaKm: float64(tinta) / 100}

	// zile disponibile
	start := time.Date(an, time.Month(luna), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, -1)
	hol := map[string]bool{}
	if !st.FaraSarbatoriRO {
		hol = sarbatori(an)
	}
	zile := func(from time.Time, weekend bool) []time.Time {
		var z []time.Time
		for t := from; !t.After(end); t = t.AddDate(0, 0, 1) {
			if !weekend && (t.Weekday() == time.Saturday || t.Weekday() == time.Sunday || hol[t.Format("2006-01-02")]) {
				continue
			}
			z = append(z, t)
		}
		return z
	}
	from := start
	if !primaData.IsZero() && primaData.Year() == an && int(primaData.Month()) == luna {
		from = primaData
	} else if !primaData.IsZero() && primaData.After(end) {
		plan.Avertizari = append(plan.Avertizari, "Data bonului este dupa luna selectata.")
	}
	disp := zile(from, st.Weekend)
	if len(disp) < 3 {
		disp = zile(from, true)
	}
	if len(disp) < 3 {
		disp = zile(start, st.Weekend)
		plan.Avertizari = append(plan.Avertizari, "Prea putine zile dupa data alimentarii; am folosit si zile de la inceputul lunii.")
	}
	maxRanduri := 12
	if len(disp) < maxRanduri {
		maxRanduri = len(disp)
	}

	// candidati
	agCount := d.agentiiPeLocalitate()
	nBase := 0
	for l, n := range agCount {
		if norm(l) == norm(base) {
			nBase = n
		}
	}
	recent := map[string]bool{}
	luniTrecute := map[string]bool{}
	for i := 1; i <= 2; i++ {
		luniTrecute[start.AddDate(0, -i, 0).Format("2006-01")] = true
	}
	for _, h := range d.Istoric {
		if h.MasinaID == m.ID && luniTrecute[h.Luna] {
			for _, l := range h.Localitati {
				recent[norm(l)] = true
			}
		}
	}
	for _, l := range evita {
		recent[norm(l)] = true
	}
	estimate := false
	var negasite []string
	var cands []cand
	var locs []string
	for l := range agCount {
		if norm(l) == norm(base) {
			continue
		}
		dus, s1 := d.dist(base, l)
		intors, s2 := d.dist(l, base)
		if dus < 0 || intors < 0 {
			negasite = append(negasite, l)
			continue
		}
		if st.DistantaMaxim > 0 && dus > st.DistantaMaxim {
			continue
		}
		if s1 == "estimat" || s2 == "estimat" {
			estimate = true
		}
		locs = append(locs, l)
		cands = append(cands, cand{[]string{l}, cents(math.Round(dus + intors)), agCount[l]})
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].traseu[0] < cands[j].traseu[0] })
	if len(cands) == 0 {
		return nil, fmt.Errorf("nu am gasit locatii in alte localitati, cu distante cunoscute fata de %s (adauga locatii in fila Locatii)", base)
	}
	if len(negasite) > 0 {
		sort.Strings(negasite)
		plan.Avertizari = append(plan.Avertizari, "Nu am gasit pe harta: "+strings.Join(negasite, ", ")+". Verifica scrierea in fila Locatii sau adauga coordonatele (lat;lon) prin import CSV.")
	}
	if estimate {
		plan.Avertizari = append(plan.Avertizari, "Unele distante sunt estimate (linie dreapta x 1,3). Apasa \"Recalculeaza distantele (OSRM)\" in fila Distante pentru km rutieri reali.")
	}

	extraKm := cents(st.KmPerAgentie)
	localMin, localMax := cents(st.LocalMin), cents(st.LocalMax)
	if localMax < localMin {
		localMax = localMin
	}
	rezerva := int64(0)
	if nBase > 0 {
		rezerva = localMin
	}
	maxDepl := st.MaxDeplasari
	if maxDepl <= 0 {
		maxDepl = 8
	}
	if maxDepl > maxRanduri-1 {
		maxDepl = maxRanduri - 1
	}

	type trip struct {
		traseu []string
		km     int64
		major  bool
		local  bool
	}
	var trips []trip
	folosit := map[string]bool{}
	rest := tinta

	pick := func(list []cand) cand {
		// preferinta pentru localitati nefolosite in ultimele 2 luni
		w := make([]float64, len(list))
		tot := 0.0
		for i, c := range list {
			w[i] = 1
			if recent[norm(c.traseu[0])] {
				w[i] = 0.3
			}
			tot += w[i]
		}
		x := r.Float64() * tot
		for i := range list {
			x -= w[i]
			if x <= 0 {
				return list[i]
			}
		}
		return list[len(list)-1]
	}
	extra := func(c cand, lim int64) int64 {
		if c.agentii <= 1 || extraKm == 0 {
			return 0
		}
		k := 1 + r.Intn(minInt(c.agentii, 4)) // cate agentii vizitate in oras
		e := extraKm * int64(k-1)
		for e > 0 && c.km+e > lim {
			e -= extraKm
		}
		return e
	}
	add := func(c cand, major bool) {
		e := extra(c, rest-rezerva)
		trips = append(trips, trip{c.traseu, c.km + e, major, false})
		rest -= c.km + e
		for _, l := range c.traseu {
			folosit[norm(l)] = true
		}
	}

	// 1. o deplasare principala (lunga), ca in foile anterioare
	var mari []cand
	for _, c := range cands {
		if float64(c.km) >= 0.3*float64(tinta) && float64(c.km) <= 0.7*float64(tinta) {
			mari = append(mari, c)
		}
	}
	if len(mari) > 0 && maxDepl > 0 {
		add(pick(mari), true)
	}
	// 2. completare cu alte deplasari
	for len(trips) < maxDepl {
		lim := rest - rezerva
		var fit []cand
		for _, c := range cands {
			if c.km <= lim && !folosit[norm(c.traseu[0])] {
				fit = append(fit, c)
			}
		}
		// circuit cu doua localitati apropiate
		if st.Circuite && len(fit) > 1 && r.Float64() < 0.25 {
			a := pick(fit)
			var bs []cand
			for _, b := range fit {
				if b.traseu[0] == a.traseu[0] {
					continue
				}
				ab, _ := d.dist(a.traseu[0], b.traseu[0])
				da, _ := d.dist(base, a.traseu[0])
				db_, _ := d.dist(b.traseu[0], base)
				if ab > 0 && ab < 0.6*da {
					tot := cents(math.Round(da + ab + db_))
					if tot <= lim {
						bs = append(bs, cand{[]string{a.traseu[0], b.traseu[0]}, tot, a.agentii})
					}
				}
			}
			if len(bs) > 0 {
				add(bs[r.Intn(len(bs))], false)
				continue
			}
		}
		if len(fit) == 0 {
			// se permite repetarea localitatilor apropiate
			for _, c := range cands {
				if c.km <= lim {
					fit = append(fit, c)
				}
			}
		}
		if len(fit) == 0 {
			break
		}
		// sa nu ramana prea mult de umplut cu deplasari locale
		add(pick(fit), false)
		if rest <= localMax*2 {
			break
		}
	}

	// 3. restul de km: deplasari locale intre agentiile din orasul de baza
	randuriLibere := maxRanduri - len(trips)
	if rest > 0 {
		if nBase == 0 || randuriLibere <= 0 || rest < cents(3) {
			// adaug restul la deplasarile existente
			if len(trips) == 0 {
				trips = append(trips, trip{nil, 0, false, true})
			}
			trips[len(trips)-1].km += rest
			rest = 0
		} else {
			n := int((rest + localMax - 1) / localMax)
			if n < 1 {
				n = 1
			}
			if n > randuriLibere {
				n = randuriLibere
			}
			parts := make([]int64, n)
			ramas := rest
			for i := 0; i < n-1; i++ {
				medie := ramas / int64(n-i)
				lo, hi := maxI64(localMin, medie-cents(6)), minI64(localMax, medie+cents(6))
				if hi < lo {
					hi = lo
				}
				v := lo + r.Int63n(hi-lo+1)
				v = v / 100 * 100 // km intregi
				if v > ramas-localMin {
					v = maxI64(0, ramas-localMin)
				}
				parts[i] = v
				ramas -= v
			}
			parts[n-1] = ramas
			for _, p := range parts {
				if p > 0 {
					trips = append(trips, trip{nil, p, false, true})
				}
			}
			rest = 0
		}
	}

	// ordine: deplasarea principala prima, apoi amestecat
	var ord []trip
	for _, t := range trips {
		if t.major {
			ord = append(ord, t)
		}
	}
	var others []trip
	for _, t := range trips {
		if !t.major {
			others = append(others, t)
		}
	}
	r.Shuffle(len(others), func(i, j int) { others[i], others[j] = others[j], others[i] })
	ord = append(ord, others...)

	// date: primele zile dupa alimentare pentru deplasarea principala, restul distribuite
	idx := r.Perm(len(disp))
	if len(ord) > len(disp) {
		return nil, fmt.Errorf("prea multe deplasari pentru zilele disponibile")
	}
	sel := idx[:len(ord)]
	sort.Ints(sel)
	if len(ord) > 0 && ord[0].major {
		// deplasarea lunga in primele 1-3 zile disponibile
		k := r.Intn(minInt(3, len(disp)))
		sel[0] = minInt(k, sel[0])
		sort.Ints(sel)
	}
	var istoric []string
	var total int64
	for i, t := range ord {
		var tr string
		if t.local {
			tr = base + " - " + base
		} else {
			tr = base + " - " + strings.Join(t.traseu, " - ") + " - " + base
			istoric = append(istoric, t.traseu...)
		}
		plan.Randuri = append(plan.Randuri, Rand{Data: disp[sel[i]].Format("02.01.2006"), Traseu: tr, Scop: scop, Km: float64(t.km) / 100})
		total += t.km
	}
	// ordonare cronologica
	sort.SliceStable(plan.Randuri, func(i, j int) bool {
		a, _ := time.Parse("02.01.2006", plan.Randuri[i].Data)
		b, _ := time.Parse("02.01.2006", plan.Randuri[j].Data)
		return a.Before(b)
	})
	plan.TotalKm = float64(total) / 100
	if total != tinta {
		plan.Avertizari = append(plan.Avertizari, fmt.Sprintf("Totalul (%.2f) difera de tinta (%.2f).", plan.TotalKm, plan.TintaKm))
	}
	_ = istoric
	return plan, nil
}

func localitatiDinPlan(p *Plan, base string) []string {
	var out []string
	for _, r := range p.Randuri {
		for _, part := range strings.Split(r.Traseu, " - ") {
			part = strings.TrimSpace(part)
			if part != "" && norm(part) != norm(base) {
				out = append(out, part)
			}
		}
	}
	return out
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func minI64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
func maxI64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
