//-*- coding: utf-8 -*-

package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shopspring/decimal" // MIT License
)

// tillSQLite konverterar GOTEST1.MDB till en SQLite-fil i en tillfällig katalog.
func tillSQLite(t *testing.T) (string, *sql.DB) {
	t.Helper()
	dir := t.TempDir()
	dbfil := filepath.Join(dir, "ut.db")
	if err := konvertera("GOTEST1.MDB", dbfil, true, false); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", dbfil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return dbfil, db
}

func mustExec(t *testing.T, db *sql.DB, stmts ...string) {
	t.Helper()
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
}

func belopp(t *testing.T, db *sql.DB, query string) decimal.Decimal {
	t.Helper()
	var b []byte
	if err := db.QueryRow(query).Scan(&b); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	d, ok := textbelopp(string(b))
	if !ok {
		t.Fatalf("%s: %q är inte ett belopp", query, b)
	}
	return d
}

// SQLite-filen får samma tabeller, kolumntyper och index som wHHEK skapar.
func TestSQLiteSomWHHEK(t *testing.T) {
	_, db := tillSQLite(t)
	for _, tb := range dbTabeller {
		rows, err := db.Query("SELECT name, type FROM pragma_table_info(?)", tb.Namn)
		if err != nil {
			t.Fatal(err)
		}
		var fick []string
		for rows.Next() {
			var n, typ string
			_ = rows.Scan(&n, &typ)
			fick = append(fick, n+" "+strings.ToUpper(typ))
		}
		rows.Close()
		var vill []string
		for _, k := range tb.Kolumner {
			typ := k.SQLite
			if typ == sqlitePK {
				typ = "INTEGER"
			}
			vill = append(vill, k.Namn+" "+strings.ToUpper(typ))
		}
		if strings.Join(fick, ", ") != strings.Join(vill, ", ") {
			t.Errorf("%s:\n fick %q\n vill %q", tb.Namn, fick, vill)
		}
	}
	for _, ix := range dbIndexLista {
		if len(ix.Kolumner) == 1 && ix.Kolumner[0] == "Löpnr" {
			continue
		}
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = ?", ix.sqliteIndexNamn()).Scan(&n); err != nil || n != 1 {
			t.Errorf("indexet %s saknas (%v)", ix.sqliteIndexNamn(), err)
		}
	}
	// Belopp sparas som tal, inte som text.
	var text int
	if err := db.QueryRow("SELECT COUNT(*) FROM Transaktioner WHERE typeof(Belopp) = 'text'").Scan(&text); err != nil || text != 0 {
		t.Errorf("%d belopp sparade som text (%v)", text, err)
	}
}

// Tillbaka till mdb: belopp som text med decimalkomma och NULL i kolumner som
// Hemeko inte klarar hanteras, och filen får Hogias index.
func TestTillMDB(t *testing.T) {
	dbfil, db := tillSQLite(t)
	mustExec(t, db,
		"UPDATE Transaktioner SET Belopp = '1 050,25' WHERE Löpnr = (SELECT MIN(Löpnr) FROM Transaktioner)",
		"UPDATE Konton SET SaldoArsskifte = NULL, StartSaldo = 12.5",
		"UPDATE Transaktioner SET [Text] = NULL",
	)
	db.Close()

	mdb := filepath.Join(t.TempDir(), "ut.mdb")
	if err := konvertera(mdb, dbfil, false, true); err != nil {
		t.Fatal(err)
	}
	m, err := openJet(mdb, true)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	if got := belopp(t, m, "SELECT Belopp FROM Transaktioner WHERE Löpnr = (SELECT MIN(Löpnr) FROM Transaktioner)"); !got.Equal(decimal.RequireFromString("1050.25")) {
		t.Errorf("belopp %s, förväntade 1050.25", got)
	}
	if got := belopp(t, m, "SELECT MIN(SaldoArsskifte) FROM Konton"); !got.Equal(decimal.RequireFromString("12.5")) {
		t.Errorf("SaldoArsskifte %s, förväntade StartSaldo 12.5", got)
	}
	var nullText, nullSaldo int
	_ = m.QueryRow("SELECT COUNT(*) FROM Transaktioner WHERE [Text] IS NULL").Scan(&nullText)
	_ = m.QueryRow("SELECT COUNT(*) FROM Transaktioner WHERE Saldo IS NULL").Scan(&nullSaldo)
	if nullText != 0 {
		t.Errorf("%d transaktioner med Text NULL", nullText)
	}
	if nullSaldo == 0 {
		t.Error("Transaktioner.Saldo ska vara NULL som i Hemeko")
	}
	// Hogias tomma databas är mallen: dess startdata är borta och indexen finns.
	var budget int
	_ = m.QueryRow("SELECT COUNT(*) FROM Budget").Scan(&budget)
	src, _ := sql.Open("sqlite3", dbfil)
	defer src.Close()
	var srcBudget int
	_ = src.QueryRow("SELECT COUNT(*) FROM Budget").Scan(&srcBudget)
	if budget != srcBudget {
		t.Errorf("Budget har %d rader, källan %d", budget, srcBudget)
	}
	m.Close()
	rw, err := openJet(mdb, false)
	if err != nil {
		t.Fatal(err)
	}
	defer rw.Close()
	if _, err := rw.Exec("CREATE UNIQUE INDEX [idxTyp] ON [Budget] ([Typ])"); !sqlStatsFel(err, "HYS11") {
		t.Errorf("indexet idxTyp på Budget ska redan finnas: %v", err)
	}
}

// Dubbletter i SQLite-filen ger ett begripligt fel, och ingen halvfärdig mdb-fil.
func TestTillMDBDubblett(t *testing.T) {
	dbfil, db := tillSQLite(t)
	mustExec(t, db,
		"DROP INDEX idxPlatserNamn",
		"INSERT INTO Platser (Namn) SELECT Namn FROM Platser LIMIT 1",
	)
	db.Close()

	mdb := filepath.Join(t.TempDir(), "ut.mdb")
	err := konvertera(mdb, dbfil, false, true)
	if err == nil || !strings.Contains(err.Error(), "dubbletter") || !strings.Contains(err.Error(), "Platser") {
		t.Errorf("förväntade fel om dubbletter i Platser: %v", err)
	}
	if _, err := os.Stat(mdb); !os.IsNotExist(err) {
		t.Error("den halvfärdiga mdb-filen togs inte bort")
	}
}

// Rader i tabellerna som är tomma i GOTEST1.MDB (lån, fasta överföringar,
// betalningar) klarar en tur till mdb och tillbaka oförändrade.
func TestAllaTabellerTurOchRetur(t *testing.T) {
	dbfil, db := tillSQLite(t)
	mustExec(t, db,
		`INSERT INTO LÅN (Langivare, EgenBeskrivn, LanNummer, TotLanebelopp, StartDatum, AktLaneskuld, FastRanta, RorligRanta, HurOfta, Ranta, Vem, FrånKonto, Anteckningar, BudgetRanta)
		 VALUES ('Banken', 'Huslån', '123-45', 1500000.5, '2020-01-01', 1234567.25, 3.25, 4.5, '1', 2500.75, 'Gemensamt', 'Lönekonto', 'Räntebindning 3 år, åäö €', 'Räntor')`,
		`INSERT INTO Överföringar (FrånKonto, TillKonto, Belopp, Datum, HurOfta, Vad, Vem, Kontrollnr, TillDatum, Rakning)
		 VALUES ('Lönekonto', 'Sparkonto', 1000.1, '2021-02-25', 'Månadsvis', '---', 'Gemensamt', 7, '2030-12-25', 'N')`,
		`INSERT INTO Betalningar (FrånKonto, TillPlats, Typ, Datum, Vad, Vem, Belopp, [Text], Ranta, FastAmort, RorligAmort, OvrUtg, LanLopnr, Grey)
		 VALUES ('Lönekonto', 'Banken', 'Inköp', '2021-03-01', 'Räntor', 'Gemensamt', 4321.09, 'Avi', 2500.75, 1000, 0.5, 19, 1, 'N')`,
		`INSERT INTO BetalKonton (Konto, Kontonummer, Kundnummer, Sigillnummer) VALUES ('Lönekonto', '1234-5', '42', '9')`,
	)
	läs := func(db *sql.DB) []string {
		var ut []string
		for _, q := range []string{
			"SELECT Langivare, EgenBeskrivn, TotLanebelopp, AktLaneskuld, FastRanta, RorligRanta, Ranta, Anteckningar FROM LÅN",
			"SELECT FrånKonto, TillKonto, Belopp, HurOfta, Kontrollnr, TillDatum, Rakning FROM Överföringar",
			"SELECT TillPlats, Belopp, [Text], Ranta, FastAmort, RorligAmort, OvrUtg, LanLopnr FROM Betalningar",
			"SELECT Konto, Kontonummer, Kundnummer, Sigillnummer FROM BetalKonton",
		} {
			rows, err := db.Query(q)
			if err != nil {
				t.Fatal(q, err)
			}
			cols, _ := rows.Columns()
			v := make([]any, len(cols))
			p := make([]any, len(cols))
			for i := range v {
				p[i] = &v[i]
			}
			for rows.Next() {
				_ = rows.Scan(p...)
				var rad []string
				for _, x := range v {
					s := ""
					switch y := x.(type) {
					case []byte:
						s = toUtf8(y)
					case float64:
						s = decimal.NewFromFloat(y).String()
					default:
						s = fmt.Sprint(y)
					}
					if d, ok := textbelopp(s); ok && s != "" && strings.ContainsAny(s, "0123456789") && !strings.ContainsAny(s, "-") {
						s = d.String()
					}
					rad = append(rad, s)
				}
				ut = append(ut, strings.Join(rad, "|"))
			}
			rows.Close()
		}
		return ut
	}
	före := läs(db)
	db.Close()

	dir := t.TempDir()
	mdb := filepath.Join(dir, "ut.mdb")
	if err := konvertera(mdb, dbfil, false, true); err != nil {
		t.Fatal(err)
	}
	db2fil := filepath.Join(dir, "igen.db")
	if err := konvertera(mdb, db2fil, true, false); err != nil {
		t.Fatal(err)
	}
	revopt = true
	db2, err := sql.Open("sqlite3", db2fil)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	efter := läs(db2)
	if strings.Join(före, "\n") != strings.Join(efter, "\n") {
		t.Errorf("raderna ändrades:\nföre  %q\nefter %q", före, efter)
	}
	if len(efter) != 4 {
		t.Errorf("förväntade 4 rader, fick %d", len(efter))
	}
}
