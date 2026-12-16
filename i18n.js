// ---- limba interfetei: romana (implicit) / engleza. Foaia Excel ramane in romana.
const EN={
'Foaie de parcurs':'Travel log',
'Generare':'Generate','Masini':'Cars','Scopuri':'Purposes','Locatii':'Locations','Distante':'Distances','Setari':'Settings',
'1. Date foaie':'1. Sheet data','Luna':'Month','Anul':'Year','Scopul deplasarii':'Trip purpose','Masina':'Car',
'2. Bonuri de alimentare (E10 total litri · F10 litri si data · G10 valoare)':'2. Fuel receipts (E10 total litres · F10 litres and date · G10 amount)',
'Litri':'Litres','Data alimentarii (zz.ll.aaaa)':'Fuelling date (dd.mm.yyyy)','Valoare bon (lei)':'Receipt amount (lei)',
'+ Adauga bon':'+ Add receipt','Goleste bonurile':'Clear receipts','Sterge toate bonurile introduse':'Delete all entered receipts',
'Total litri:':'Total litres:','Km posibili (E22):':'Possible km (E22):',
'3. Deplasari':'3. Trips','Genereaza foaia de parcurs':'Generate travel log','Alta varianta':'Another variant',
'Separator zecimal (Excel coloanele D, E, F, G si copiere):':'Decimal separator (Excel columns D, E, F, G and copying):',
'Comuta intre virgula si punct':'Switch between comma and dot',
'virgula (ex. 26,89) – D si E scrise cu virgula in Excel; Google Sheets in romana':'comma (e.g. 26,89) – D and E written with comma in Excel; Google Sheets in Romanian',
'punct (ex. 26.89) – numere Excel obisnuite, Google Sheets in engleza':'dot (e.g. 26.89) – regular Excel numbers, Google Sheets in English',
'Daca bonurile sunt din luni diferite, se genereaza cate o foaie separata pentru fiecare luna (dupa data bonului).':'If the receipts are from different months, a separate sheet is generated for each month (by receipt date).',
'Data':'Date','Locul deplasarii (traseul)':'Destination (route)','KM parcursi':'KM driven',
'+ Rand manual':'+ Manual row','Copiaza C3:C8':'Copy C3:C8','Copiaza A10:D21':'Copy A10:D21','Copiaza E10:G10':'Copy E10:G10',
'Lipesti in Google Sheets in celula C3':'Paste in Google Sheets at cell C3','Lipesti in Google Sheets in celula A10':'Paste in Google Sheets at cell A10','Lipesti in Google Sheets in celula E10':'Paste in Google Sheets at cell E10',
'Total KM parcursi (D22):':'Total KM driven (D22):','Total km posibil (E22):':'Total possible km (E22):','D22 = E22 ✓':'D22 = E22 ✓',
'4. Salvare in Excel':'4. Save to Excel','Adauga fila noua in registrul meu':'Add a new tab to my workbook','Creeaza fisier nou':'Create new file',
'Fisier Excel':'Excel file','Alege...':'Browse...','Fila model (aspect)':'Template tab (layout)','Salveaza in Excel':'Save to Excel',
'Deschide fisierul':'Open file','La adaugare se face automat o copie „- backup.xlsx” langa fisier.':'When adding, a „- backup.xlsx” copy is made automatically next to the file.',
'Masini (datele din C3–C8 si consumul pentru E22)':'Cars (data for C3–C8 and consumption for E22)',
'Nume sofer (C3)':'Driver name (C3)','Valoare card (C4)':'Card value (C4)','Nr. inmatriculare (C5)':'Plate number (C5)','Categorie':'Category',
'Combustibil (C6)':'Fuel (C6)','Consum L/100':'Consumption L/100','+ Adauga masina':'+ Add car','Salveaza':'Save',
'C7 (luna/anul) se completeaza automat din luna aleasa la generare. C8 (orasul) se seteaza o singura data, in fila „Distante”. Categorie = tipul vehiculului din talon (ex. Autoturism), apare in C5 dupa numar; optional.':'C7 (month/year) is filled automatically from the chosen month. C8 (city) is set once, in the „Distances” tab. Category = vehicle type from the registration certificate (e.g. Autoturism), written in C5 after the plate; optional.',
'optional':'optional','Stergi masina?':'Delete this car?',
'Implicit':'Default','Text':'Text','+ Adauga scop':'+ Add purpose',
'Cauta':'Search','localitate, judet sau adresa':'town, county or address',
'+ Adauga locatie':'+ Add location','Importa CSV...':'Import CSV...','Exporta CSV...':'Export CSV...','— alege —':'— choose —',
'Motorina':'Diesel','Benzina':'Petrol','Benzina + GPL':'Petrol + LPG','GPL':'LPG','Hibrid (benzina)':'Hybrid (petrol)','Hibrid (motorina)':'Hybrid (diesel)',
'Autoturism':'Passenger car','Autoutilitara':'Van / light commercial','Microbuz':'Minibus','Autocamion':'Truck','Motocicleta':'Motorcycle',
'Categorie = tipul vehiculului din certificatul de inmatriculare (talon), ex. Autoturism. Apare in C5 dupa numar: „MM12ABC / Autoturism”. Daca firma nu o cere, lasa gol.':'Category = vehicle type from the registration certificate, e.g. Autoturism (passenger car). It is written in C5 after the plate: „MM12ABC / Autoturism”. Leave it empty if not required.',
'ex. Baia Mare sau London, UK':'e.g. Baia Mare or London, UK','ex. Cluj-Napoca sau London, UK':'e.g. Cluj-Napoca or London, UK','Activa':'Active','Judet':'County','Localitate':'Town','Adresa':'Address',
'CSV cu separator „;” si antetul: judet;localitate;adresa;lat;lon (lat si lon sunt optionale). Locatiile inactive nu sunt folosite la generare.':'CSV with „;” separator and the header: judet;localitate;adresa;lat;lon (county;town;address;lat;lon – lat and lon are optional). Inactive locations are not used when generating.',
'Distante rutiere fata de orasul de activitate':'Road distances from your home city','Oras de baza (C8, de aici pleaca deplasarile)':'Home city (C8, trips start here)',
'Schimba orasul':'Change city','Recalculeaza distantele (OSRM)':'Recalculate distances (OSRM)','Se actualizeaza...':'Updating...','Se calculeaza...':'Calculating...',
'Km rutieri reali, prin serverul public OpenStreetMap (OSRM). E nevoie de internet; se salveaza in baza de date.':'Real road km, via the public OpenStreetMap server (OSRM). Needs internet; saved in the database.',
'Poti suprascrie manual orice distanta (ex. dupa':'You can override any distance manually (e.g. from','Km (un sens)':'Km (one way)','Sursa':'Source','Km manual':'Manual km',
'verifica':'check','estimat':'estimated','manual':'manual','osrm':'osrm',
'Setari generare':'Generation settings','Km in plus pentru fiecare locatie suplimentara din acelasi oras':'Extra km for each additional location in the same town',
'Numar maxim deplasari in alte localitati':'Max trips to other towns','Deplasare locala (in orasul de baza) min km':'Local trip (in home city) min km','max km':'max km',
'Distanta maxima (km, un sens; 0 = fara limita)':'Max distance (km, one way; 0 = no limit)','Format luna/anul in C7':'Month/year format in C7',
'Septembrie 2025 (text)':'Septembrie 2025 (text)','01.09.2025 (zi.luna.an, text)':'01.09.2025 (day.month.year, text)','data Excel, ca in fila model':'Excel date, as in the template tab',
'Permite deplasari in weekend / sarbatori':'Allow trips on weekends / holidays','Tine cont de sarbatorile legale din Romania':'Skip Romanian public holidays','Tara pentru cautarea oraselor (cod: ro, hu, md, de...; gol = oricare)':'Country for city search (code: ro, hu, md, de...; empty = any)',
'Permite trasee cu 2 localitati (ex. Baia Mare - Miercurea Ciuc - Odorheiu Secuiesc - Baia Mare)':'Allow routes with 2 towns (e.g. Baia Mare - Miercurea Ciuc - Odorheiu Secuiesc - Baia Mare)',
'Salveaza setarile':'Save settings','Cum se genereaza':'How it is generated',
'Km posibili = total litri / consum × 100 (exact formula din E22). Programul alege o deplasare principala lunga imediat dupa alimentare, apoi alte deplasari dus-intors catre localitati cu locatii (evitand pe cat posibil localitatile din ultimele 2 luni). Daca intr-o localitate sunt mai multe locatii, adauga km in plus (ex. 5, 10, 15) pentru drumul intre ele. Restul pana la total se completeaza cu deplasari locale intre locatiile din orasul de baza, astfel incat D22 = E22 la virgula. Zilele sunt zile lucratoare, dupa data primului bon. Bonurile din luni diferite produc foi separate, cate una pe luna, fiecare cu km din litrii ei. Poti modifica orice rand inainte de salvare.':'Possible km = total litres / consumption × 100 (the exact E22 formula). The program picks one long main trip right after fuelling, then other round trips to towns with locations (avoiding, where possible, towns used in the last 2 months). If a town has several locations, extra km are added (e.g. 5, 10, 15) for driving between them. The rest up to the total is filled with local trips between the locations in your home city, so that D22 = E22 to the decimal. Days are working days after the first receipt date. Receipts from different months produce separate sheets, one per month, each with km from its own litres. You can edit any row before saving.',
'Foaie de parcurs · baza de date:':'Travel log · database:','made by':'made by','Schimba tema':'Change theme',
'Bun venit! Hai sa configuram programul':'Welcome! Let\'s set up the program',
'Datele se salveaza langa program si le poti modifica oricand: orasul din fila „Distante”, masinile din fila „Masini”.':'Data is saved next to the program and can be changed anytime: the city in the „Distances” tab, cars in the „Cars” tab.',
'Orasul tau de activitate (C8)':'Your home city (C8)','Prima masina':'First car','Categorie (optional)':'Category (optional)','Consum L/100 km':'Consumption L/100 km',
'Salveaza si incepe':'Save and start','Se salveaza si se calculeaza distantele...':'Saving and calculating distances...',
'Adauga intai o masina':'Add a car first','Genereaza intai foaia':'Generate the sheet first','Foaia are doar 12 randuri (10–21)':'The sheet only has 12 rows (10–21)',
'Masini salvate':'Cars saved','Scopuri salvate':'Purposes saved','Locatii salvate':'Locations saved','Setari salvate':'Settings saved',
'Bonurile au fost golite':'Receipts cleared','Stergi toate bonurile introduse?':'Delete all entered receipts?','Distanta manuala stearsa':'Manual distance removed',
'Scrie numele orasului':'Type the city name','Scrie orasul':'Type the city','Consumul trebuie sa fie mai mare ca 0':'Consumption must be greater than 0',
'Completeaza numele soferului si numarul de inmatriculare':'Fill in the driver name and the plate number',
'Inlocuiesti lista actuala de locatii? (OK = inlocuieste, Cancel = adauga la lista)':'Replace the current location list? (OK = replace, Cancel = add to the list)',
'Scrie orasul de baza si apasa „Schimba orasul”.':'Type your home city and press „Change city”.',
'Adauga o masina in fila „Masini”.':'Add a car in the „Cars” tab.',
'Ianuarie':'January','Februarie':'February','Martie':'March','Aprilie':'April','Mai':'May','Iunie':'June','Iulie':'July','August':'August','Septembrie':'September','Octombrie':'October','Noiembrie':'November','Decembrie':'December',
};
const LUNI_EN={Ianuarie:'January',Februarie:'February',Martie:'March',Aprilie:'April',Mai:'May',Iunie:'June',Iulie:'July',August:'August',Septembrie:'September',Octombrie:'October',Noiembrie:'November',Decembrie:'December'};
const LRX='(Ianuarie|Februarie|Martie|Aprilie|Mai|Iunie|Iulie|August|Septembrie|Octombrie|Noiembrie|Decembrie)';
// texte cu valori variabile (mesaje, informatii, erori de la program)
const REGULI=[
 [new RegExp(LRX+' (\\d{4})','g'),(m,l,a)=>LUNI_EN[l]+' '+a],
 [/^Masina: (.*)$/,'Car: $1'],
 [/C8: \(seteaza orasul in fila Distante\)/,'C8: (set the city in the Distances tab)'],[/ · consum ([\d.,]+) L\/100km/,' · consumption $1 L/100km'],
 [/^([\d,.]+) L · (\d+) bonuri$/,'$1 L · $2 receipts'],[/^([\d,.]+) L · (\d+) bon$/,'$1 L · $2 receipt'],
 [/^Diferenta: (.*) km$/,'Difference: $1 km'],
 [/(\d+) locatii in oras · (\d+) alte localitati cu locatii/,'$1 locations in town · $2 other towns with locations'],
 [/ · (\d+) distante doar estimate – apasa „Recalculeaza distantele \(OSRM\)”/,' · $1 distances only estimated – press „Recalculate distances (OSRM)”'],
 [/^\((\d+) active din (\d+), (\d+) localitati\)$/,'($1 active of $2, $3 towns)'],
 [/^Oras de baza: (.*?)\. /,'Home city: $1. '],[/Distante actualizate prin OSRM \((\d+)\)\./,'Distances updated via OSRM ($1).'],
 [/^Calculate (\d+) distante rutiere/,'$1 road distances calculated'],
 [/nu ma pot conecta la serverul de rute OSRM \(verifica internetul\); raman distantele estimate/,'cannot reach the OSRM route server (check the internet); estimated distances are kept'],
 [/^Am generat (\d+) foi separate: /,'Generated $1 separate sheets: '],
 [/^Data "(.*)" nu e valida\. Scrie zz\.ll\.aaaa, ex\. (.*)$/,'Date "$1" is not valid. Use dd.mm.yyyy, e.g. $2'],
 [/^ex\. (.*)$/,'e.g. $1'],
 [/^Copiat antetul \(C3:C8\)\. In Google Sheets click pe C3 si Ctrl\+V\.$/,'Header copied (C3:C8). In Google Sheets click C3 and press Ctrl+V.'],
 [/^Copiat (.*): deplasarile\. In Google Sheets click pe A10 si Ctrl\+V\.$/,'Copied $1: trips. In Google Sheets click A10 and press Ctrl+V.'],
 [/^Copiat (.*): bonurile\. In Google Sheets click pe E10 si Ctrl\+V\.$/,'Copied $1: receipts. In Google Sheets click E10 and press Ctrl+V.'],
 [/^Separator zecimal: „(.)”$/,'Decimal separator: „$1”'],
 [/^Salvat \(suprascris\) (filele|fila) /,(m,x)=>'Saved (overwritten) '+(x==='filele'?'tabs ':'tab ')],[/^Salvat (filele|fila) /,(m,x)=>'Saved '+(x==='filele'?'tabs ':'tab ')],[/” in (\/|[A-Za-z]:)/,'” to $1'],
 [/^Importate (\d+) locatii$/,'Imported $1 locations'],
 [/^Distanta (.*) – (.*) = (.*) km \(manual\)$/,'Distance $1 – $2 = $3 km (manual)'],
 [/^La (.*) totalul km \(D22\) nu este egal cu km posibili \(E22\)\. Salvezi oricum\?$/,'For $1 the total km (D22) is not equal to the possible km (E22). Save anyway?'],
 [/^(Filele|Fila) (.*) exista deja in fisier\.\n\nOK = (le|o) suprascriu \(se pastreaza o copie „- backup\.xlsx”\)\nCancel = (le|o) adaug separat, ca „(.*)”$/,(m,a,b,c,d,e)=>`${b} already exist${a==='Fila'?'s':''} in the file.\n\nOK = overwrite (a „- backup.xlsx” copy is kept)\nCancel = add separately, as „${e}”`],
 [/^Nu pot citi fisierul: /,'Cannot read the file: '],
 [/Pe harta: /g,'On the map: '],
 [/^Exportate (\d+) locatii in (.*)$/,'Exported $1 locations to $2'],
 [/^Masina (\d+): /,'Car $1: '],
 [/Completeaza: (.*)$/,(m,l)=>'Fill in: '+l.replace('numele soferului','driver name').replace('valoarea cardului','card value').replace('numarul de inmatriculare','plate number').replace('combustibilul','fuel').replace('consumul','consumption')],
 [/nu ma pot conecta la serviciul de harti OpenStreetMap/,'cannot reach the OpenStreetMap map service'],
 [/^alege fisierul CSV$/,'choose the CSV file'],[/^nu pot salva fisierul: /,'cannot save the file: '],
 // erori si avertizari venite de la program
 [/^alege o masina$/,'choose a car'],[/^adauga cel putin un bon cu litri$/,'add at least one receipt with litres'],
 [/^consumul masinii \(L\/100km\) trebuie completat$/,'the car consumption (L/100km) must be filled in'],
 [/^seteaza orasul de baza in fila Distante$/,'set the home city in the Distances tab'],
 [/^luna sau anul invalid$/,'invalid month or year'],[/^alege fisierul Excel$/,'choose the Excel file'],
 [/^lipseste masina sau foaia generata$/,'missing car or generated sheet'],[/^scrie numele orasului$/,'type the city name'],
 [/nu pot salva fisierul \(este deschis in Excel\? inchide-l si incearca din nou\)/,'cannot save the file (is it open in Excel? close it and try again)'],
 [/nu pot salva fisierul \(este deschis in Excel\?\)/,'cannot save the file (is it open in Excel?)'],
 [/^nu pot citi fisierul: /,'cannot read the file: '],[/fisierul nu este un \.xlsx valid/,'the file is not a valid .xlsx'],
 [/^fila model "(.*)" nu exista in fisier$/,'template tab "$1" does not exist in the file'],
 [/data "(.*)" nu este valida \(foloseste zz\.ll\.aaaa, ex\. 15\.12\.2026\)/,'date "$1" is not valid (use dd.mm.yyyy, e.g. 15.12.2026)'],
 [/foaia are loc doar pentru 12 randuri \(10-21\)/,'the sheet only has room for 12 rows (10-21)'],
 [/^nu gasesc orasul "(.*)" \(verifica scrierea sau conexiunea la internet\)/,'cannot find the city "$1" (check the spelling or the internet connection)'],
 [/nu am gasit locatii in alte localitati, cu distante cunoscute fata de (.*) \(adauga locatii in fila Locatii\)$/,'no locations in other towns with known distances from $1 (add locations in the Locations tab)'],
 [/localitatea "(.*)" nu a fost gasita pe harta/,'town "$1" was not found on the map'],
 [/^Nu am gasit pe harta: (.*)\. Verifica scrierea in fila Locatii sau adauga coordonatele \(lat;lon\) prin import CSV\.$/,'Not found on the map: $1. Check the spelling in the Locations tab or add the coordinates (lat;lon) via CSV import.'],
 [/^Unele distante sunt estimate .*$/,'Some distances are estimated (straight line x 1.3). Press "Recalculate distances (OSRM)" in the Distances tab for real road km.'],
 [/^Prea putine zile dupa data alimentarii; am folosit si zile de la inceputul lunii\.$/,'Too few days after the fuelling date; days from the start of the month were used too.'],
 [/^Data bonului este dupa luna selectata\.$/,'The receipt date is after the selected month.'],
 [/^fereastra de alegere a fisierului exista doar pe Windows; scrie calea manual$/,'the file picker only exists on Windows; type the path manually'],
];
let LIMBA='ro';
function T(s){
  if(LIMBA!=='en'||s==null) return s;
  s=String(s); const k=s.trim();
  if(EN[k]!==undefined) return s.replace(k,EN[k]);
  let o=s; for(const [re,to] of REGULI) o=o.replace(re,to);
  return o;
}
const ATR=['placeholder','title'];
let traducere=false;
function traduNod(n){
  if(n.nodeType===3){
    if(!n.parentNode||/^(SCRIPT|STYLE|TEXTAREA)$/.test(n.parentNode.nodeName)) return;
    if(n._en!==undefined&&n.nodeValue!==n._en&&n.nodeValue!==n._ro) n._ro=n.nodeValue; // text schimbat din cod
    if(n._ro===undefined) n._ro=n.nodeValue;
    const v=LIMBA==='en'?T(n._ro):n._ro; n._en=v; if(n.nodeValue!==v) n.nodeValue=v;
  }else if(n.nodeType===1){
    if(n.closest&&n.closest('[data-nt]')) return;
    for(const a of ATR){ if(!n.hasAttribute(a)) continue;
      const cur=n.getAttribute(a), k='_ro_'+a, ke='_en_'+a;
      if(n[ke]!==undefined&&cur!==n[ke]&&cur!==n[k]) n[k]=cur;
      if(n[k]===undefined) n[k]=cur;
      const v=LIMBA==='en'?T(n[k]):n[k]; n[ke]=v; if(cur!==v) n.setAttribute(a,v);
    }
    for(const c of n.childNodes) traduNod(c);
  }
}
function traduTot(){traducere=true;traduNod(document.body);document.title=LIMBA==='en'?'Travel log':'Foaie de parcurs';traducere=false}
new MutationObserver(ms=>{ if(traducere) return; traducere=true;
  for(const m of ms){ if(m.type==='characterData') traduNod(m.target); else if(m.type==='attributes') traduNod(m.target); else m.addedNodes.forEach(traduNod); }
  traducere=false;
}).observe(document.documentElement,{subtree:true,childList:true,characterData:true,attributes:true,attributeFilter:ATR});
function setLimba(l,salveaza=true){
  LIMBA=l==='en'?'en':'ro';
  document.documentElement.lang=LIMBA;
  document.querySelectorAll('.limba button').forEach(b=>b.classList.toggle('on',b.dataset.l===LIMBA));
  try{localStorage.setItem('fp_limba',LIMBA)}catch(e){}
  traduTot(); if(typeof aplicaBrand==='function'&&typeof D!=='undefined') aplicaBrand();
  if(salveaza&&typeof D!=='undefined'&&D.setari){D.setari.limba=LIMBA;fetch('/api/save/setari',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(D.setari)}).catch(()=>{})}
}
const _confirm=window.confirm.bind(window); window.confirm=m=>_confirm(T(m));
try{const l=localStorage.getItem('fp_limba');if(l==='en')setLimba('en',false)}catch(e){}
