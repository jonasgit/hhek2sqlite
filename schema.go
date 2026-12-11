//-*- coding: utf-8 -*-

package main

// Databasens struktur, kopierad från wHHEK (schema.go) så att konverteringen
// ger samma tabeller och index som wHHEK skapar och kontrollerar. Ändras
// strukturen i wHHEK ska den ändras här också.
//
// Access-typerna och indexen följer Hogias mdb-fil (schema.jet). SQLite-typerna
// och kolumnordningen är de som wHHEK använder.

import (
	"strings"

	"github.com/shopspring/decimal" // MIT License
)

// dbKolumn är en kolumn med sin typ i SQLite och i Access.
type dbKolumn struct {
	Namn   string
	SQLite string // tom: ingen typ
	Jet    string
}

// dbTabell är en tabell. Startdata läggs in när tabellen skapas. MinstEnRad
// betyder att Startdata också läggs in om tabellen finns men är tom.
type dbTabell struct {
	Namn       string
	Kolumner   []dbKolumn
	Startdata  []string
	MinstEnRad bool
}

// dbIndex är ett index. Namn är namnet i Access, där indexnamn gäller per
// tabell. I SQLite gäller namnen hela databasen, se sqliteIndexNamn.
type dbIndex struct {
	Tabell   string
	Namn     string
	Kolumner []string
	Unik     bool
	Primär   bool // WITH PRIMARY i Access
}

// sqlitePK är Löpnr i SQLite. I Access är det COUNTER med ett primärindex.
const sqlitePK = "integer not null primary key AUTOINCREMENT"

var dbTabeller = []dbTabell{
	{
		Namn: "Personer",
		Kolumner: []dbKolumn{
			{"Löpnr", sqlitePK, "COUNTER"},
			{"Namn", "TEXT", "TEXT(50)"},
			{"Född", "INTEGER", "TEXT(4)"},
			{"Kön", "TEXT", "TEXT(10)"},
		},
		Startdata: []string{
			`INSERT INTO [Personer] ([Namn],[Född],[Kön],[Löpnr]) VALUES ('Gemensamt','0','Gemensamt',1)`,
		},
	},
	{
		Namn: "Transaktioner",
		Kolumner: []dbKolumn{
			{"Löpnr", sqlitePK, "COUNTER"},
			{"FrånKonto", "TEXT", "TEXT(40)"},
			{"TillKonto", "TEXT", "TEXT(40)"},
			{"Typ", "TEXT", "TEXT(40)"},
			{"Datum", "TEXT", "TEXT(10)"},
			{"Vad", "TEXT", "TEXT(40)"},
			{"Vem", "TEXT", "TEXT(50)"},
			{"Belopp", "DECIMAL(19,4)", "CURRENCY"},
			{"Saldo", "DECIMAL(19,4)", "CURRENCY"},
			{"Fastöverföring", "BOOLEAN", "BIT"},
			{"Text", "TEXT", "TEXT(60)"},
		},
	},
	{
		Namn: "DtbVer",
		Kolumner: []dbKolumn{
			{"VerNum", "TEXT", "TEXT(4)"},
			{"Benämning", "TEXT", "TEXT(80)"},
			{"Losenord", "TEXT", "TEXT(8)"},
		},
		Startdata: []string{
			`INSERT INTO [DtbVer] ([VerNum],[Benämning],[Losenord]) VALUES ('3.01','Databas med stöd för betalning till Postgirot',' ')`,
		},
		MinstEnRad: true,
	},
	{
		Namn: "BetalKonton",
		Kolumner: []dbKolumn{
			{"Löpnr", sqlitePK, "COUNTER"},
			{"Konto", "TEXT", "TEXT(40)"},
			{"Kontonummer", "TEXT", "TEXT(40)"},
			{"Kundnummer", "TEXT", "TEXT(40)"},
			{"Sigillnummer", "TEXT", "TEXT(40)"},
		},
	},
	{
		Namn: "Betalningar",
		Kolumner: []dbKolumn{
			{"Löpnr", sqlitePK, "COUNTER"},
			{"FrånKonto", "TEXT", "TEXT(40)"},
			{"TillPlats", "TEXT", "TEXT(40)"},
			{"Typ", "TEXT", "TEXT(40)"},
			{"Datum", "TEXT", "TEXT(10)"},
			{"Vad", "TEXT", "TEXT(40)"},
			{"Vem", "TEXT", "TEXT(50)"},
			{"Belopp", "DECIMAL(19,4)", "CURRENCY"},
			{"Text", "TEXT", "TEXT(60)"},
			{"Ranta", "DECIMAL(19,4)", "CURRENCY"},
			{"FastAmort", "DECIMAL(19,4)", "CURRENCY"},
			{"RorligAmort", "DECIMAL(19,4)", "CURRENCY"},
			{"OvrUtg", "DECIMAL(19,4)", "CURRENCY"},
			{"LanLopnr", "INTEGER", "LONG"},
			{"Grey", "TEXT", "TEXT(2)"},
		},
	},
	{
		Namn: "Överföringar",
		Kolumner: []dbKolumn{
			{"Löpnr", sqlitePK, "COUNTER"},
			{"FrånKonto", "TEXT", "TEXT(40)"},
			{"TillKonto", "TEXT", "TEXT(40)"},
			{"Belopp", "DECIMAL(19,4)", "CURRENCY"},
			{"Datum", "TEXT", "TEXT(10)"},
			{"HurOfta", "TEXT", "TEXT(15)"},
			{"Vad", "TEXT", "TEXT(40)"},
			{"Vem", "TEXT", "TEXT(40)"},
			{"Kontrollnr", "INTEGER", "LONG"},
			{"TillDatum", "TEXT", "TEXT(10)"},
			{"Rakning", "TEXT", "TEXT(1)"},
		},
	},
	{
		Namn: "Konton",
		Kolumner: []dbKolumn{
			{"Löpnr", sqlitePK, "COUNTER"},
			{"KontoNummer", "TEXT", "TEXT(20)"},
			{"Benämning", "TEXT", "TEXT(40)"},
			{"Saldo", "DECIMAL(19,4)", "CURRENCY"},
			{"StartSaldo", "DECIMAL(19,4)", "CURRENCY"},
			{"StartManad", "TEXT", "TEXT(10)"},
			{"SaldoArsskifte", "DECIMAL(19,4)", "CURRENCY"},
			{"ArsskifteManad", "TEXT", "TEXT(10)"},
		},
		Startdata: []string{
			`INSERT INTO [Konton] ([KontoNummer],[Benämning],[Saldo],[StartSaldo],[StartManad],[Löpnr],[SaldoArsskifte],[ArsskifteManad]) VALUES ('0','Plånboken',0,0,'Jan',1,0,'Jan')`,
		},
	},
	{
		Namn: "LÅN",
		Kolumner: []dbKolumn{
			{"Löpnr", sqlitePK, "COUNTER"},
			{"Langivare", "TEXT", "TEXT(40)"},
			{"EgenBeskrivn", "TEXT", "TEXT(40)"},
			{"LanNummer", "TEXT", "TEXT(25)"},
			{"TotLanebelopp", "DECIMAL(19,4)", "CURRENCY"},
			{"StartDatum", "TEXT", "TEXT(10)"},
			{"RegDatum", "TEXT", "TEXT(10)"},
			{"RantJustDatum", "TEXT", "TEXT(10)"},
			{"SlutBetDatum", "TEXT", "TEXT(10)"},
			{"AktLaneskuld", "DECIMAL(19,4)", "CURRENCY"},
			{"RorligDel", "DECIMAL(19,4)", "CURRENCY"},
			{"FastDel", "DECIMAL(19,4)", "CURRENCY"},
			{"FastRanta", "REAL", "SINGLE"},
			{"RorligRanta", "REAL", "SINGLE"},
			{"HurOfta", "TEXT", "TEXT(2)"},
			{"Ranta", "DECIMAL(19,4)", "CURRENCY"},
			{"FastAmort", "DECIMAL(19,4)", "CURRENCY"},
			{"RorligAmort", "DECIMAL(19,4)", "CURRENCY"},
			{"OvrUtg", "DECIMAL(19,4)", "CURRENCY"},
			{"Rakning", "TEXT", "TEXT(1)"},
			{"Vem", "TEXT", "TEXT(40)"},
			{"FrånKonto", "TEXT", "TEXT(40)"},
			{"Grey", "TEXT", "TEXT(2)"},
			{"Anteckningar", "TEXT", "MEMO"},
			{"BudgetRanta", "TEXT", "TEXT(40)"},
			{"BudgetAmort", "TEXT", "TEXT(40)"},
			{"BudgetOvriga", "TEXT", "TEXT(40)"},
		},
	},
	{
		Namn: "Platser",
		Kolumner: []dbKolumn{
			{"Löpnr", sqlitePK, "COUNTER"},
			{"Namn", "TEXT", "TEXT(40)"},
			{"Gironummer", "TEXT", "TEXT(20)"},
			{"Typ", "TEXT", "TEXT(2)"},
			{"RefKonto", "", "TEXT(40)"},
		},
	},
	{
		Namn: "Budget",
		Kolumner: []dbKolumn{
			{"Löpnr", sqlitePK, "COUNTER"},
			{"Typ", "TEXT", "TEXT(40)"},
			{"Inkomst", "TEXT", "TEXT(1)"},
			{"HurOfta", "INTEGER", "SHORT"},
			{"StartMånad", "TEXT", "TEXT(10)"},
			{"Jan", "DECIMAL(19,4)", "CURRENCY"},
			{"Feb", "DECIMAL(19,4)", "CURRENCY"},
			{"Mar", "DECIMAL(19,4)", "CURRENCY"},
			{"Apr", "DECIMAL(19,4)", "CURRENCY"},
			{"Maj", "DECIMAL(19,4)", "CURRENCY"},
			{"Jun", "DECIMAL(19,4)", "CURRENCY"},
			{"Jul", "DECIMAL(19,4)", "CURRENCY"},
			{"Aug", "DECIMAL(19,4)", "CURRENCY"},
			{"Sep", "DECIMAL(19,4)", "CURRENCY"},
			{"Okt", "DECIMAL(19,4)", "CURRENCY"},
			{"Nov", "DECIMAL(19,4)", "CURRENCY"},
			{"Dec", "DECIMAL(19,4)", "CURRENCY"},
			{"Kontrollnr", "INTEGER", "LONG"},
		},
		Startdata: []string{
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Lön efter skatt','J',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,1)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Barnbidrag','J',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,2)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Underhållsbidrag','J',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,3)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Bidragsförskott','J',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,4)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Bostadsbidrag','J',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,5)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Studiestöd','J',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,6)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Utbildningsbidrag','J',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,7)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Arbetslöshetsersättning','J',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,8)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Pension','J',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,9)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Sjukpenning','J',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,10)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Föräldrapenning','J',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,11)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Övriga inkomster','J',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,12)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Arbetslunch','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,13)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Bostad/hyra utan lån och ränta','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,14)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Bostadslån och ränta','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,15)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Kollektiva resor','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,16)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Bil','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,17)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Fackavgifter','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,18)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Läkare/tandläkare/medicin','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,19)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Barnomsorg','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,20)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Underhåll till barn','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,21)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Amorteringar','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,22)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Räntor','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,23)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Övriga utg.-lån','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,24)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Övriga utgifter','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,25)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Dagstidning, Tel, TV-licens','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,26)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Förbrukn.varor','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,27)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Hemförsäkring','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,28)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Hushålls-el','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,29)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Hygien','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,30)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Kläder och skor','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,31)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Lek och fritid','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,32)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Livsmedel','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,33)`,
			`INSERT INTO [Budget] ([Typ],[Inkomst],[HurOfta],[StartMånad],[Jan],[Feb],[Mar],[Apr],[Maj],[Jun],[Jul],[Aug],[Sep],[Okt],[Nov],[Dec],[Kontrollnr],[Löpnr]) VALUES ('Möbler, husgeråd, TV, radio','N',1,'1',0,0,0,0,0,0,0,0,0,0,0,0,NULL,34)`,
		},
	},
}

// dbIndexLista är indexen i Hogias mdb-fil.
var dbIndexLista = []dbIndex{
	{"DtbVer", "idxVerNum", []string{"VerNum"}, true, true},
	{"Personer", "idxNamn", []string{"Namn"}, false, false},
	{"Personer", "idxLöpnr", []string{"Löpnr"}, true, true},
	{"Konton", "idxBenämning", []string{"Benämning"}, true, false},
	{"Konton", "idxLöpnr", []string{"Löpnr"}, true, true},
	{"Platser", "idxNamn", []string{"Namn"}, true, false},
	{"Platser", "idxLöpnr", []string{"Löpnr"}, true, true},
	{"Transaktioner", "idxDatum", []string{"Datum"}, false, false},
	{"Transaktioner", "idxFrånKonto", []string{"FrånKonto"}, false, false},
	{"Transaktioner", "idxTillKonto", []string{"TillKonto"}, false, false},
	{"Transaktioner", "idxLöpnr", []string{"Löpnr"}, true, true},
	{"Överföringar", "idxFrånKontoTillKonto", []string{"FrånKonto", "TillKonto"}, false, false},
	{"Överföringar", "idxLöpnr", []string{"Löpnr"}, true, true},
	{"Överföringar", "idxDatum", []string{"Datum"}, false, false},
	{"Budget", "idxInkomst", []string{"Inkomst"}, false, false},
	{"Budget", "idxTyp", []string{"Typ"}, true, false},
	{"Budget", "idxLöpnr", []string{"Löpnr"}, true, true},
	{"Budget", "idxInkomstTyp", []string{"Inkomst", "Typ"}, false, false},
	{"Budget", "idxKontrollnr", []string{"Kontrollnr"}, false, false},
	{"BetalKonton", "idxKonto", []string{"Konto"}, true, false},
	{"BetalKonton", "idxLöpnr", []string{"Löpnr"}, true, true},
	{"Betalningar", "idxFrånKonto", []string{"FrånKonto"}, false, false},
	{"Betalningar", "idxTillPlats", []string{"TillPlats"}, false, false},
	{"Betalningar", "idxDatum", []string{"Datum"}, false, false},
	{"Betalningar", "idxLöpnr", []string{"Löpnr"}, true, true},
	{"Betalningar", "idxLanLopnr", []string{"LanLopnr"}, false, false},
	{"LÅN", "idxLangiv", []string{"Langivare"}, false, false},
	{"LÅN", "idxLöpnr", []string{"Löpnr"}, true, true},
}

// kolumnStandard är värdet i befintliga rader för kolumner där standardvärdet
// inte stämmer. Kontona får samma värden som addKonto ger ett nytt konto.
// Tom sträng: raderna behåller NULL, eftersom Hemeko själv lämnar NULL i de
// kolumnerna (så ser det ut i Hogias HEKref.mdb).
var kolumnStandard = map[string]string{
	"Konton.SaldoArsskifte": "[StartSaldo]",
	"Konton.ArsskifteManad": "[StartManad]",
	"Konton.StartManad":     "'Jan'",
	"Budget.Kontrollnr":     "",
	"Transaktioner.Saldo":   "",
	"Platser.Typ":           "",
}

// standardvärde är ett SQL-uttryck för värdet i befintliga rader när
// kolumnen läggs till i en tabell. Hemeko klarar inte NULL i sina kolumner
// ("Invalid use of Null"), så tal blir 0 och text ' ', som Hogia själv
// använder för tom text. Löpnr (COUNTER) räknas upp av Access.
func (k dbKolumn) standardvärde(table string) string {
	if v, ok := kolumnStandard[table+"."+k.Namn]; ok {
		return v
	}
	switch {
	case k.Jet == "COUNTER":
		return ""
	case strings.HasPrefix(k.Jet, "TEXT"), k.Jet == "MEMO":
		return "' '"
	default: // CURRENCY, LONG, SHORT, SINGLE, BIT
		return "0"
	}
}

func (k dbKolumn) definition(jet bool) string {
	typ := k.SQLite
	if jet {
		typ = k.Jet
	}
	return strings.TrimSpace("[" + k.Namn + "] " + typ)
}

// sqliteIndexNamn är indexets namn i SQLite, där namnet måste vara unikt i
// hela databasen, t.ex. idxKontonBenämning.
func (ix dbIndex) sqliteIndexNamn() string {
	return "idx" + ix.Tabell + strings.Join(ix.Kolumner, "")
}

func (ix dbIndex) createSQL(jet bool) string {
	unik := ""
	if ix.Unik {
		unik = "UNIQUE "
	}
	namn := ix.sqliteIndexNamn()
	if jet {
		namn = ix.Namn
	}
	sql := "CREATE " + unik + "INDEX [" + namn + "] ON [" + ix.Tabell + "] ([" + strings.Join(ix.Kolumner, "], [") + "])"
	if jet && ix.Primär {
		sql += " WITH PRIMARY"
	}
	return sql
}

// sqlStatsFel ger true om felet från ODBC-drivrutinen har SQLSTATE state.
// SQLSTATE beror inte på Windows språk, det gör felmeddelandet.
func sqlStatsFel(err error, state string) bool {
	return err != nil && strings.Contains(err.Error(), "{"+state+"}")
}

// textbelopp tolkar ett belopp som sparats som text, t.ex. "50,25" eller
// "1 000,25". Tom text blir 0. ok=false om texten inte är ett tal.
func textbelopp(s string) (decimal.Decimal, bool) {
	s = strings.NewReplacer(" ", "", "\u00a0", "", ",", ".").Replace(strings.TrimSpace(s))
	if s == "" {
		return decimal.Zero, true
	}
	d, err := decimal.NewFromString(s)
	return d, err == nil
}
