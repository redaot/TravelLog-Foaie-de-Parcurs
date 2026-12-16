package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var httpc = &http.Client{Timeout: 40 * time.Second}

const userAgent = "FoaieParcurs/1.0 (made by REDAOT)"

func haversine(a, b Coord) float64 {
	const R = 6371.0
	la1, la2 := a.Lat*math.Pi/180, b.Lat*math.Pi/180
	dla := la2 - la1
	dlo := (b.Lon - a.Lon) * math.Pi / 180
	h := math.Sin(dla/2)*math.Sin(dla/2) + math.Cos(la1)*math.Cos(la2)*math.Sin(dlo/2)*math.Sin(dlo/2)
	return 2 * R * math.Asin(math.Sqrt(h))
}

// distanta rutiera intr-un sens; ok=false inseamna estimare (linie dreapta x 1.3)
func (d *DB) dist(a, b string) (km float64, sursa string) {
	if norm(a) == norm(b) {
		return 0, "osrm"
	}
	if v, ok := d.Distante[distKey(a, b)]; ok {
		return v.Km, v.Sursa
	}
	if v, ok := d.Distante[distKey(b, a)]; ok {
		return v.Km, v.Sursa
	}
	ka, ok1 := d.findLoc(a)
	kb, ok2 := d.findLoc(b)
	if ok1 && ok2 {
		return math.Round(haversine(d.Localitati[ka], d.Localitati[kb]) * 1.3), "estimat"
	}
	return -1, "necunoscut"
}

func geocode(name, tara string) (Coord, error) {
	// intai doar localitati (orase, comune, sate), apoi orice rezultat
	for _, doarLocalitati := range []bool{true, false} {
		q := url.Values{"format": {"jsonv2"}, "limit": {"1"}, "q": {name}, "accept-language": {"ro,en"}}
		if doarLocalitati {
			q.Set("featureType", "settlement")
		}
		if t := strings.ToLower(strings.TrimSpace(tara)); t != "" {
			q.Set("countrycodes", t)
		}
		req, _ := http.NewRequest("GET", "https://nominatim.openstreetmap.org/search?"+q.Encode(), nil)
		req.Header.Set("User-Agent", userAgent)
		resp, err := httpc.Do(req)
		if err != nil {
			log.Println("nominatim:", err)
			return Coord{}, fmt.Errorf("nu ma pot conecta la serviciul de harti OpenStreetMap")
		}
		var r []struct {
			Lat         string `json:"lat"`
			Lon         string `json:"lon"`
			DisplayName string `json:"display_name"`
		}
		err = json.NewDecoder(resp.Body).Decode(&r)
		resp.Body.Close()
		if err != nil {
			return Coord{}, err
		}
		if len(r) == 0 {
			continue
		}
		var c Coord
		fmt.Sscan(r[0].Lat, &c.Lat)
		fmt.Sscan(r[0].Lon, &c.Lon)
		c.Sursa = "nominatim"
		c.Loc = r[0].DisplayName
		return c, nil
	}
	return Coord{}, fmt.Errorf("localitatea \"%s\" nu a fost gasita pe harta", name)
}

// se asigura ca localitatea are coordonate (geocodare daca lipseste)
func (d *DB) ensureCoord(name string) error {
	if _, ok := d.findLoc(name); ok {
		return nil
	}
	c, err := geocode(name, d.Setari.Tara)
	if err != nil {
		return err
	}
	d.Localitati[name] = c
	time.Sleep(1100 * time.Millisecond) // politica Nominatim: 1 cerere/secunda
	return nil
}

// calculeaza cu OSRM (OpenStreetMap) matricea de distante rutiere intre orasul de baza si toate localitatile cu locatii
func (d *DB) calcOSRM(base string) (int, error) {
	locs := d.localitatiCuAgentii()
	has := false
	for _, l := range locs {
		if norm(l) == norm(base) {
			has = true
		}
	}
	if !has && base != "" {
		locs = append([]string{base}, locs...)
	}
	var names []string
	var coords []string
	var errs []string
	for _, l := range locs {
		if err := d.ensureCoord(l); err != nil {
			errs = append(errs, err.Error())
			continue
		}
		k, _ := d.findLoc(l)
		c := d.Localitati[k]
		names = append(names, l)
		coords = append(coords, fmt.Sprintf("%.5f,%.5f", c.Lon, c.Lat))
	}
	if len(names) < 2 {
		return 0, fmt.Errorf("prea putine localitati cu coordonate")
	}
	u := "https://router.project-osrm.org/table/v1/driving/" + strings.Join(coords, ";") + "?annotations=distance"
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("User-Agent", userAgent)
	resp, err := httpc.Do(req)
	if err != nil {
		log.Println("osrm:", err)
		return 0, fmt.Errorf("nu ma pot conecta la serverul de rute OSRM (verifica internetul); raman distantele estimate")
	}
	defer resp.Body.Close()
	var r struct {
		Code      string       `json:"code"`
		Message   string       `json:"message"`
		Distances [][]*float64 `json:"distances"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return 0, fmt.Errorf("raspuns OSRM invalid: %v", err)
	}
	if r.Code != "Ok" {
		return 0, fmt.Errorf("OSRM: %s %s", r.Code, r.Message)
	}
	n := 0
	for i := range names {
		for j := range names {
			if i == j || r.Distances[i][j] == nil {
				continue
			}
			k := distKey(names[i], names[j])
			if old, ok := d.Distante[k]; ok && old.Sursa == "manual" {
				continue
			}
			d.Distante[k] = Dist{Km: math.Round(*r.Distances[i][j]/100) / 10, Sursa: "osrm"}
			n++
		}
	}
	if len(errs) > 0 {
		return n, fmt.Errorf("calculat %d distante; probleme: %s", n, strings.Join(errs, "; "))
	}
	return n, nil
}
