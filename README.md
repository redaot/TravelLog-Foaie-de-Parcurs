<p align="center"><img src="assets/icon64.png" width="64" alt=""></p>

<h1 align="center">Foaie de parcurs · Travel log generator</h1>

<p align="center">
<b>🇷🇴 <a href="#romana">Română</a></b> · <b>🇬🇧 <a href="#english">English</a></b><br>
<sub>made by <b>REDAOT</b></sub>
</p>

<p align="center"><img src="docs/generare_ro.png" width="820" alt="Fereastra principala / Main window"></p>

---

<a id="romana"></a>
## 🇷🇴 Română

**Foaie de parcurs** este un program pentru Windows care completează automat foaia de parcurs lunară în Excel, pornind de la bonurile de alimentare. Din litrii alimentați și consumul mașinii calculează câți km trebuie să apară pe foaie, apoi propune deplasări dus-întors între orașul tău și locațiile pe care le vizitezi (agenții, filiale, clienți, puncte de lucru). Totalul km iese **exact** egal cu km posibili din litri (D22 = E22).

Un singur fișier `.exe`, fără instalare. Datele rămân pe calculatorul tău.

### Ce face

- **Calculul km:** km posibili = litri ÷ consum × 100, exact ca formula din foaie. Deplasările generate dau exact acest total.
- **Trasee:** propune trasee realiste: o deplasare principală după alimentare, alte drumuri dus-întors și deplasări locale între locațiile din orașul tău. Adaugă și km în plus (5, 10, 15...) când într-un oraș sunt mai multe locații.
- **Distanțe:** folosește **distanțe rutiere reale** prin OpenStreetMap (OSRM). Le poți suprascrie manual.
- **Zile:** doar zile lucrătoare, după data primului bon. Sărbătorile legale din România se exclud (opțional).
- **Mai multe luni:** bonurile din luni diferite produc **câte o filă pentru fiecare lună**.
- **Salvare în Excel:**
  - adaugă o filă nouă „Noiembrie 2026” în registrul tău, copiată după o filă model (cu o copie de siguranță `- backup.xlsx`);
  - sau suprascrie fila lunii, dacă există deja;
  - sau creează un fișier nou.
- **Mai multe mașini:** fiecare cu șofer, număr, combustibil, consum și valoare card.
- **Google Sheets:** separator zecimal `,` / `.` și butoane de copiere directă.
- **Interfață:** în română și engleză, temă întunecată sau luminoasă.

### Descărcare și pornire

1. Descarcă `FoaieParcurs.exe` din **Releases** și pune-l într-un folder al tău (ex. `Documente\FoaieParcurs`), **nu** în `Program Files`.
2. Pornește-l cu dublu-click. Se deschide o fereastră a programului, care folosește Microsoft Edge.
   *Dacă apare „Windows protected your PC”: More info → Run anyway (programul nu e semnat digital).*
3. La prima pornire completezi **orașul tău** și **prima mașină**: șofer, valoarea cardului, număr, combustibil și consum. Nu există valori predefinite, fiecare își pune datele lui.
   - **Combustibil:** Motorină, Benzină, Benzină + GPL, GPL, Hibrid (benzină), Hibrid (motorină).
   - **Categorie (opțional):** tipul vehiculului din certificatul de înmatriculare (talon), ex. *Autoturism* sau *Autoutilitară*. Apare în C5 după număr: `MM12ABC / Autoturism`. Dacă firma nu o cere, lași gol.

<p align="center"><img src="docs/bun_venit.png" width="640" alt="Prima pornire"></p>

### Folosire lunară

1. Fila **Generare**: alegi luna, anul și scopul deplasării.
2. Introduci **bonurile**: litri, data (`zz.ll.aaaa`, ex. `15.12.2026`) și valoarea. Butonul **Golește bonurile** le șterge pe toate.
3. **Generează foaia de parcurs**, apoi **Altă variantă** dacă vrei alte trasee. Orice rând se poate modifica de mână.
4. **Salvează în Excel**: alegi fișierul tău și fila model, sau creezi un fișier nou. Fișierul Excel trebuie să fie închis.

Dacă ai mai multe mașini, alegi mașina lângă butonul de generare.

### Linux (Wine)

Programul merge și pe Linux, cu [Wine](https://www.winehq.org/): `wine FoaieParcurs.exe`.
- Interfața se deschide în browserul tău obișnuit (Edge nu e necesar).
- Butonul **Alege...** nu funcționează sub Wine. Scrii calea fișierului de mână, cu litera de unitate `Z:`, ex. `Z:\home\ion\Documente\Foi de parcurs.xlsx`.
- Baza de date se salvează lângă exe, ca pe Windows.

### Ce se completează în foaie

| Celulă | Conținut |
|---|---|
| C3 | Nume șofer |
| C4 | Valoarea atribuită cardului |
| C5 | Număr de înmatriculare / categorie |
| C6 | Combustibil |
| C7 | Luna / anul (format ales în Setări) |
| C8 | Orașul de activitate |
| A10:D21 | Data, traseul, scopul, km (max. 12 rânduri) |
| E10 | Total litri |
| F10 | Litri și data fiecărui bon |
| G10 | Valoarea fiecărui bon (lei) |
| D22 | Total km parcurși (formulă) |
| E22 | Total km posibili = E10 ÷ consum × 100 (formulă) |

<p align="center"><img src="docs/foaie_excel.png" width="760" alt="Foaie generata"></p>

### Import locații (CSV)

Fișier text cu separator `;`, codare UTF-8, cu acest **antet**:

```csv
judet;localitate;adresa;lat;lon
Cluj;Cluj-Napoca;Str. Exemplu nr. 1;;
Cluj;Cluj-Napoca;Bd. Exemplu nr. 20;;
Cluj;Turda;Str. Exemplu nr. 3;;
Brasov;Brasov;Str. Exemplu nr. 5;45.6427;25.5887
```

- `judet`: județul sau regiunea (informativ);
- `localitate`: **obligatoriu**, numele orașului sau comunei;
- `adresa`: informativ;
- `lat`, `lon`: **opționale**, coordonatele localității (utile în afara României sau fără internet).

Un model gata făcut e în [`import_location_model.csv`](import_location_model.csv). Se importă din fila **Locații → Importă CSV...**. Cu **Exportă CSV...** salvezi lista curentă în același format, cu tot cu coordonate, ca s-o poți da altcuiva sau s-o editezi în Excel. Fiecare rând înseamnă o locație. Mai multe rânduri în aceeași localitate înseamnă mai multe locații acolo, deci și km în plus pentru drumul dintre ele.

### Distanțe

- **Distanțe reale:** la prima generare și la fiecare schimbare a orașului de bază, programul calculează distanțele rutiere reale prin serverul public **OSRM** (OpenStreetMap). E nevoie de internet.
- **Fără internet:** folosește estimări (linie dreaptă × 1,3) și te avertizează.
- **Manual:** în fila **Distanțe** poți verifica fiecare distanță pe hartă și o poți suprascrie manual, de exemplu după [distanta-rutiera.ro](https://www.distanta-rutiera.ro/).

### Se pot folosi orice orașe?

**Da.**
- **Orașul de bază** poate fi orice localitate din orice țară. Dacă nu e deja în listă, programul îl caută pe hartă (OpenStreetMap / Nominatim) și îți arată ce a găsit, de exemplu „Pe hartă: London, England, United Kingdom”. Pentru nume ambigue scrie și țara: `London, UK` sau `Roman, Romania`. În foaie (C8) se scrie doar orașul.
- **Destinațiile** sunt localitățile din lista ta de locații. Poți adăuga orice oraș sau comună. Coordonatele se caută automat sau le dai tu în CSV (`lat;lon`).
- **Alte țări:** implicit căutarea se face în orice țară. În **Setări → Țara pentru căutarea orașelor** o poți limita la o țară (`ro`, `md`, `hu`, `de`...). Rutele OSRM acoperă toată lumea. Debifează și „Ține cont de sărbătorile legale din România”, dacă nu ești în România.
- **Limitare:** programul nu inventează destinații. Trimite deplasări doar spre localitățile din lista ta.

### Google Sheets

Comutatorul **„,” / „.”** din fila Generare alege separatorul zecimal.

- **Cu virgulă:** km și litrii se scriu în Excel cu virgulă, iar formulele D22 și E22 funcționează pe orice calculator.
- **Copiere directă:** butoanele **Copiază C3:C8 / A10:D21 / E10:G10** pun datele în clipboard, gata de lipit în Google Sheets.

### Fișiere create lângă program

- `foaie_parcurs_date.json` este baza de date: mașini, scopuri, locații, distanțe, bonuri, istoric și setări.
- `foaie_parcurs.log` este jurnalul de erori.

Programul trimite pe internet doar numele orașelor (către Nominatim) și coordonatele (către OSRM), pentru calculul distanțelor.

### Compilare din sursă

Ai nevoie de [Go 1.22+](https://go.dev/dl/). Nu ai nevoie de alte biblioteci, pentru că se folosește doar biblioteca standard Go.

```bat
build.bat
```
sau, de pe Linux/macOS:
```sh
./build.sh
```

| Fișier | Rol |
|---|---|
| `main.go` | server local, API, pornirea ferestrei |
| `gen.go` | generarea deplasărilor, sărbători legale |
| `xlsx.go` | scrierea în Excel (copiere filă model, stiluri, formule) |
| `dist.go` | distanțe OSRM, geocodare Nominatim |
| `db.go` | baza de date JSON |
| `ui.html`, `i18n.js` | interfața și traducerea RO/EN |
| `assets/general/sablon.xlsx` | șablonul foii pentru „fișier nou” |
| `brand_general.go` | textele variantei publice |

### Responsabilitate

Deplasările generate sunt **propuneri**. Verifică și corectează fiecare rând astfel încât foaia să corespundă deplasărilor reale. Răspunderea pentru corectitudinea documentului aparține utilizatorului.

### Mulțumiri

- Date de hartă © [OpenStreetMap](https://www.openstreetmap.org/copyright) contributors (ODbL).
- Rute: [OSRM](https://project-osrm.org/) (server demo public, folosire ocazională).
- Geocodare: [Nominatim](https://nominatim.org/), cu cel mult o cerere pe secundă.

---

<a id="english"></a>
## 🇬🇧 English

**Foaie de parcurs** (*travel log*) is a Windows program that fills in the monthly vehicle travel log in Excel automatically, starting from your fuel receipts. From the litres fuelled and the car's consumption it works out how many km the log must show. It then proposes round trips between your home city and the locations you visit: branches, offices, clients, work sites. The km total comes out **exactly** equal to the possible km from the litres (D22 = E22).

It is a single `.exe` with no installation, and your data stays on your computer.

### Features

- **Km calculation:** possible km = litres ÷ consumption × 100, exactly like the sheet formula. The generated trips add up to exactly this total.
- **Routes:** realistic routes: one main trip right after fuelling, other round trips, and local trips between the locations in your city. Extra km (5, 10, 15...) are added when a town has several locations.
- **Distances:** **real road distances** via OpenStreetMap (OSRM). You can override them manually.
- **Days:** working days only, after the first receipt date. Romanian public holidays are skipped (optional).
- **Several months:** receipts from different months produce **one tab per month**.
- **Saving to Excel:**
  - adds a new tab such as „Noiembrie 2026” to your workbook, copied from a template tab (with a `- backup.xlsx` safety copy);
  - or overwrites that month's tab, if it already exists;
  - or creates a new file.
- **Several cars:** each with its own driver, plate, fuel, consumption and card value.
- **Google Sheets:** `,` / `.` decimal separator and one-click copy buttons.
- **Interface:** Romanian and English, dark or light theme. The Excel sheet itself stays in Romanian.

### Download and run

1. Download `FoaieParcurs.exe` from **Releases** and put it in a folder of your own (e.g. `Documents\FoaieParcurs`), **not** in `Program Files`.
2. Double-click it. The program opens in its own window, which uses Microsoft Edge.
   *If you see „Windows protected your PC”: More info → Run anyway (the program is not code-signed).*
3. On first start, enter **your home city** and **your first car**: driver, card value, plate, fuel and consumption. There are no preset values; everyone enters their own. Use the **RO / EN** switch to change the language.
   - **Fuel:** Diesel, Petrol, Petrol + LPG, LPG, Hybrid (petrol), Hybrid (diesel). The sheet always gets the Romanian name.
   - **Category (optional):** the vehicle type from the registration certificate, e.g. *Autoturism* (passenger car). It is written in C5 after the plate: `MM12ABC / Autoturism`. Leave it empty if not required.

<p align="center"><img src="docs/distances_en.png" width="760" alt="Distances tab in English"></p>

### Linux (Wine)

The program also runs on Linux with [Wine](https://www.winehq.org/): `wine FoaieParcurs.exe`.
- The interface opens in your regular browser (Edge is not needed).
- The **Browse...** button does not work under Wine. Type the file path by hand, using the `Z:` drive, e.g. `Z:\home\john\Documents\Travel logs.xlsx`.
- The database is saved next to the exe, as on Windows.

### Monthly use

1. **Generate** tab: choose the month, year and trip purpose.
2. Enter the **fuel receipts**: litres, date (`dd.mm.yyyy`) and amount. **Clear receipts** removes them all.
3. **Generate travel log**, then **Another variant** for different routes. Every row can be edited by hand.
4. **Save to Excel**: choose your workbook and template tab, or create a new file. The Excel file must be closed.

### Cells filled in

| Cell | Content |
|---|---|
| C3 | Driver name |
| C4 | Fuel card value |
| C5 | Plate number / category |
| C6 | Fuel type |
| C7 | Month / year (format chosen in Settings) |
| C8 | Home city |
| A10:D21 | Date, route, purpose, km (max. 12 rows) |
| E10 | Total litres |
| F10 | Litres and date of each receipt |
| G10 | Amount of each receipt (lei) |
| D22 | Total km driven (formula) |
| E22 | Total possible km = E10 ÷ consumption × 100 (formula) |

### Importing locations (CSV)

A text file using `;` as separator, UTF-8 encoded, with this **header**:

```csv
judet;localitate;adresa;lat;lon
```

- `judet`: county or region (informative);
- `localitate`: town, **required**;
- `adresa`: address (informative);
- `lat`, `lon`: **optional** coordinates of the town (useful outside Romania or offline).

A ready-made example is in [`import_location_model.csv`](import_location_model.csv). Import it from **Locations → Import CSV...**. **Export CSV...** saves the current list in the same format, including coordinates, so you can share it or edit it in Excel. Each row is one location. Several rows in the same town mean several locations there, and therefore extra km for driving between them.

### Can any city be used?

**Yes.**
- **Home city:** it can be any town in any country. If it isn't already in the list, the program looks it up on the map (OpenStreetMap / Nominatim) and shows what it found, e.g. „On the map: London, England, United Kingdom”. For ambiguous names add the country: `London, UK`. Only the city name is written in C8.
- **Destinations:** these are the towns in your location list. You can add any town; its coordinates are looked up automatically, or you can give them in the CSV (`lat;lon`).
- **Other countries:** by default the search covers every country. **Settings → Country for city search** can limit it to one country (`ro`, `md`, `hu`, `de`...). OSRM routing covers the whole world. Untick „Skip Romanian public holidays” if you are not in Romania.
- **Limitation:** the program never invents destinations. It only sends trips to the towns in your list.

### Building from source

Requires [Go 1.22+](https://go.dev/dl/). No other libraries are needed, because only the Go standard library is used. Run `build.bat` on Windows, or `./build.sh` to cross-compile from Linux/macOS. The icon and file details live in `rsrc_windows_amd64.syso`, generated from `app.rc`.

### Disclaimer

The generated trips are **proposals**. Check and correct every row so that the log matches the trips actually made. The user is responsible for the accuracy of the document.

### Credits

- Map data © [OpenStreetMap](https://www.openstreetmap.org/copyright) contributors (ODbL).
- Routing: [OSRM](https://project-osrm.org/) (public demo server, occasional use).
- Geocoding: [Nominatim](https://nominatim.org/), at most one request per second.

<p align="center"><sub>made by <b>REDAOT</b></sub></p>
