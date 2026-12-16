//go:build !bsg

package main

import _ "embed"

// Varianta generala (publica): fara lista de locatii predefinita si cu sablon fara logo.

var seedAgentii []byte // lista de locatii se importa din CSV sau se adauga manual

//go:embed assets/general/sablon.xlsx
var sablonXLSX []byte

var brand = Brand{
	Subtitlu: "generator automat de deplasari", SubtitluEN: "automatic trip generator",
	LocTitlu: "Locatii de vizitat", LocTitluEN: "Locations to visit",
	LocNota:   "Adauga locatiile manual sau importa-le din CSV (vezi import_location_model.csv).",
	LocNotaEN: "Add the locations manually or import them from CSV (see import_location_model.csv).",
	Scopuri:   []Scop{{"Deplasare in interes de serviciu", true}},
}
