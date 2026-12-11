//-*- coding: utf-8 -*-

// About: A converter from MS Access/Jet database created by
// Hogia Hemekonomi (mid 1990's) to SQLite database for wHHEK, and back.

// System Requirements: Windows 10 (any), or Wine with mdac28 and jet40.
// Must be built for 32-bit Windows (GOARCH=386): the Access/Jet driver is 32-bit.

// Build: go build
// Build release: go build -ldflags="-s -w"
// Run: ./hhek2sqlite.exe -help
// Run: ./hhek2sqlite.exe -optin=hemekonomi.mdb -optout ekonomi.db
// Run: ./hhek2sqlite.exe -backa -optin=ny.mdb -optout ekonomi.db

// Schema of mdb-file can be found using jet-tool by himselfv
// https://github.com/himselfv/jet-tool/releases/tag/0.6b
// \tmp\Jet.exe schema -f foo.mdb >schema.txt
// \tmp\Jet.exe dump -f foo.mdb >dump.txt

// Or https://sourceforge.net/projects/jetsqlconsole/
// More tools may be available via
// https://en.wikibooks.org/wiki/JET_Database/Manipulation_tools

package main

import (
	"database/sql"
	_ "embed"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/shopspring/decimal" // MIT License
	"golang.org/x/text/encoding/charmap"

	_ "github.com/alexbrainman/odbc" // BSD-3-Clause License
	_ "github.com/mattn/go-sqlite3"
)

// TOMDB.MDB är Hogias tomma databas (samma fil som i wHHEK). Den är mallen när
// en mdb-fil skapas: då får filen Hogias format, tabeller och index, så att
// Hemeko kan öppna den.
//
//go:embed TOMDB.MDB
var tomdb []byte

// revopt är sant när källan är SQLite. Används av toUtf8.
var revopt bool

// toUtf8 gör om text från databasen till UTF-8. Text från mdb-filen är
// Windows-1252, text från SQLite är redan UTF-8.
func toUtf8(inBuf []byte) string {
	if revopt {
		return string(inBuf)
	}
	buf, _ := charmap.Windows1252.NewDecoder().Bytes(inBuf)
	return string(buf)
}

func main() {
	optinPtr := flag.String("optin", "", "Hogia Hemekonomi database filename (*.mdb)")
	optoutPtr := flag.String("optout", "", "sqlite3 database filename (*.db)")
	readonlyoptPtr := flag.Bool("readonly", true, "Öppna mdb skrivskyddat.")
	backaPtr := flag.Bool("backa", false, "Konvertera från sqlite till mdb.")

	flag.Parse()

	if *optinPtr == "" || *optoutPtr == "" {
		flag.Usage()
		os.Exit(1)
	}
	if *backaPtr {
		fmt.Println("Konverterar från sqlite till MDB")
	} else {
		fmt.Println("Konverterar från MDB till sqlite")
	}

	if err := konvertera(*optinPtr, *optoutPtr, *readonlyoptPtr, *backaPtr); err != nil {
		fmt.Fprintln(os.Stderr, "Konverteringen misslyckades:", err)
		os.Exit(2)
	}
	fmt.Println("Klar.")
}

// konvertera kopierar mdbfilename till dbfilename, eller med backa
// dbfilename till en ny mdbfilename. Misslyckas konverteringen tas den
// halvfärdiga utfilen bort.
func konvertera(mdbfilename string, dbfilename string, readonly bool, backa bool) error {
	revopt = backa

	var in, out *sql.DB
	var utfil string
	var err error

	if backa {
		if !fileExists(dbfilename) {
			return fmt.Errorf("%s finns inte", dbfilename)
		}
		if fileExists(mdbfilename) {
			return fmt.Errorf("%s finns redan", mdbfilename)
		}
		if err := os.WriteFile(mdbfilename, tomdb, 0o644); err != nil {
			return fmt.Errorf("kunde inte skapa %s: %w", mdbfilename, err)
		}
		utfil = mdbfilename
		if in, err = sql.Open("sqlite3", dbfilename); err == nil {
			out, err = openJet(mdbfilename, false)
		}
	} else {
		if !fileExists(mdbfilename) {
			return fmt.Errorf("%s finns inte", mdbfilename)
		}
		if err := os.Remove(dbfilename); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("kunde inte ta bort %s: %w", dbfilename, err)
		}
		utfil = dbfilename
		if in, err = openJet(mdbfilename, readonly); err == nil {
			out, err = sql.Open("sqlite3", dbfilename)
		}
	}
	if err == nil {
		err = kopieraAllt(in, out, backa)
	}
	if in != nil {
		in.Close()
	}
	if out != nil {
		out.Close()
	}
	if err != nil {
		_ = os.Remove(utfil)
		return err
	}
	return nil
}

func openJet(filename string, readonly bool) (*sql.DB, error) {
	ro := ""
	if readonly {
		ro = "READONLY;"
	}
	// ODBC options: https://docs.microsoft.com/en-us/sql/odbc/microsoft/setting-options-programmatically-for-the-access-driver
	return sql.Open("odbc", "Driver={Microsoft Access Driver (*.mdb)};"+ro+"DBQ="+filename)
}

// kopieraAllt skapar tabellerna i utdatabasen och kopierar alla rader.
// SQLite får wHHEK:s tabeller, och indexen skapas efter att raderna kopierats.
// En mdb-fil skapas från Hogias tomma databas, som redan har tabeller och
// index; dess startdata tas bort först.
func kopieraAllt(in, out *sql.DB, tillJet bool) error {
	for _, t := range dbTabeller {
		var stmt string
		if tillJet {
			stmt = "DELETE FROM [" + t.Namn + "]"
		} else {
			defs := make([]string, len(t.Kolumner))
			for i, k := range t.Kolumner {
				defs[i] = k.definition(false)
			}
			stmt = "CREATE TABLE [" + t.Namn + "] (" + strings.Join(defs, ", ") + ")"
		}
		if _, err := out.Exec(stmt); err != nil {
			return fmt.Errorf("%s: %w", stmt, err)
		}
	}

	for _, t := range dbTabeller {
		antal, err := kopieraTabell(in, out, t, tillJet)
		if err != nil {
			return fmt.Errorf("tabellen %s: %w", t.Namn, err)
		}
		fmt.Printf("%s: %d rader.\n", t.Namn, antal)
	}

	if !tillJet {
		for _, ix := range dbIndexLista {
			if len(ix.Kolumner) == 1 && ix.Kolumner[0] == "Löpnr" {
				continue // redan primärnyckel i SQLite
			}
			if _, err := out.Exec(ix.createSQL(false)); err != nil {
				// Händer bara om mdb-filen saknade sitt unika index och har dubbletter.
				// wHHEK visar samma varning när databasen öppnas.
				fmt.Printf("Varning: indexet %s kunde inte skapas: %v\n", ix.sqliteIndexNamn(), err)
			}
		}
	}
	return nil
}

// kolumnerIKällan ger kolumnnamnen i tabellen, med små bokstäver.
func kolumnerIKällan(db *sql.DB, table string) (map[string]bool, error) {
	rows, err := db.Query("SELECT * FROM [" + table + "] WHERE 1=0")
	if err != nil {
		if strings.Contains(err.Error(), "no such table") || sqlStatsFel(err, "42S02") {
			return map[string]bool{}, nil // tabellen saknas: inga rader att kopiera
		}
		return nil, err
	}
	defer rows.Close()
	namn, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	finns := map[string]bool{}
	for _, n := range namn {
		finns[strings.ToLower(n)] = true
	}
	return finns, nil
}

// kopieraTabell kopierar alla rader i en tabell, med Löpnr. Kolumner som
// saknas i källan får samma värden som wHHEK ger en kolumn som läggs till.
// Till en mdb-fil ersätts också NULL med dessa värden, utom i kolumner där
// Hemeko själv har NULL, eftersom Hemeko avbryts med "Invalid use of Null".
func kopieraTabell(in, out *sql.DB, t dbTabell, tillJet bool) (int, error) {
	finns, err := kolumnerIKällan(in, t.Namn)
	if err != nil {
		return 0, err
	}
	var kolumner []dbKolumn
	var saknas []dbKolumn
	for _, k := range t.Kolumner {
		if finns[strings.ToLower(k.Namn)] {
			kolumner = append(kolumner, k)
		} else {
			saknas = append(saknas, k)
		}
	}

	antal := 0
	if len(kolumner) > 0 {
		namn := make([]string, len(kolumner))
		frågor := make([]string, len(kolumner))
		for i, k := range kolumner {
			namn[i] = "[" + k.Namn + "]"
			frågor[i] = "?"
		}
		rows, err := in.Query("SELECT " + strings.Join(namn, ", ") + " FROM [" + t.Namn + "]")
		if err != nil {
			return 0, err
		}
		defer rows.Close()

		tx, err := out.Begin()
		if err != nil {
			return 0, err
		}
		defer func() { _ = tx.Rollback() }()
		insert := "INSERT INTO [" + t.Namn + "] (" + strings.Join(namn, ", ") + ") VALUES (" + strings.Join(frågor, ", ") + ")"

		värden := make([]any, len(kolumner))
		pekare := make([]any, len(kolumner))
		for i := range värden {
			pekare[i] = &värden[i]
		}
		for rows.Next() {
			if err := rows.Scan(pekare...); err != nil {
				return antal, err
			}
			args := make([]any, len(kolumner))
			for i, k := range kolumner {
				v, err := konverteraVärde(värden[i], k, tillJet)
				if err != nil {
					return antal, fmt.Errorf("rad %d, kolumnen %s: %w", antal+1, k.Namn, err)
				}
				args[i] = v
			}
			if _, err := tx.Exec(insert, args...); err != nil {
				if sqlStatsFel(err, "23000") {
					return antal, fmt.Errorf("raden med %s finns redan: databasen har dubbletter som Hemeko inte tillåter. Rätta dem i wHHEK och försök igen (%w)", radBeskrivning(kolumner, args), err)
				}
				return antal, fmt.Errorf("rad %d: %w", antal+1, err)
			}
			antal++
		}
		if err := rows.Err(); err != nil {
			return antal, err
		}
		if err := tx.Commit(); err != nil {
			return antal, err
		}
	}

	fyllI := saknas
	if tillJet {
		fyllI = t.Kolumner
	}
	for _, k := range fyllI {
		if v := k.standardvärde(t.Namn); v != "" {
			if _, err := out.Exec("UPDATE [" + t.Namn + "] SET [" + k.Namn + "] = " + v + " WHERE [" + k.Namn + "] IS NULL"); err != nil {
				return antal, fmt.Errorf("kolumnen %s: %w", k.Namn, err)
			}
		}
	}
	return antal, nil
}

// radBeskrivning beskriver en rad med de textvärden som kan ge dubbletter.
func radBeskrivning(kolumner []dbKolumn, args []any) string {
	var delar []string
	for i, k := range kolumner {
		if s, ok := args[i].(string); ok && strings.HasPrefix(k.Jet, "TEXT") && strings.TrimSpace(s) != "" {
			delar = append(delar, k.Namn+" = '"+s+"'")
		}
	}
	return strings.Join(delar, ", ")
}

// konverteraVärde gör om ett värde från källan till rätt typ för kolumnen i
// utdatabasen. Belopp till mdb-filen skickas som tal och inte som text, så
// att Windows decimaltecken inte spelar någon roll.
func konverteraVärde(v any, k dbKolumn, tillJet bool) (any, error) {
	if v == nil {
		return nil, nil
	}
	switch {
	case strings.HasPrefix(k.Jet, "TEXT"), k.Jet == "MEMO":
		switch x := v.(type) {
		case []byte:
			return toUtf8(x), nil
		case string:
			return x, nil
		default:
			return fmt.Sprint(x), nil
		}

	case k.Jet == "CURRENCY", k.Jet == "SINGLE":
		var d decimal.Decimal
		switch x := v.(type) {
		case float64:
			d = decimal.NewFromFloat(x)
		case int64:
			d = decimal.NewFromInt(x)
		case []byte, string:
			s := fmt.Sprintf("%s", x)
			var ok bool
			if d, ok = textbelopp(s); !ok {
				return nil, fmt.Errorf("%q är inte ett belopp", s)
			}
		default:
			return nil, fmt.Errorf("oväntad typ %T", v)
		}
		if tillJet {
			f, _ := d.Float64()
			return f, nil
		}
		return d.String(), nil

	case k.Jet == "BIT":
		switch x := v.(type) {
		case bool:
			return x, nil
		case int64:
			return x != 0, nil
		case []byte, string:
			s := strings.ToLower(strings.TrimSpace(fmt.Sprintf("%s", x)))
			return s != "" && s != "0" && s != "false", nil
		default:
			return nil, fmt.Errorf("oväntad typ %T", v)
		}

	default: // COUNTER, LONG, SHORT
		switch x := v.(type) {
		case int64:
			return x, nil
		case int32:
			return int64(x), nil
		case int16:
			return int64(x), nil
		case float64:
			return int64(x), nil
		case []byte, string:
			s := strings.TrimSpace(fmt.Sprintf("%s", x))
			if s == "" {
				return nil, nil
			}
			n, err := strconv.ParseInt(s, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("%q är inte ett heltal", s)
			}
			return n, nil
		default:
			return nil, fmt.Errorf("oväntad typ %T", v)
		}
	}
}

// fileExists checks if a file exists and is not a directory before we
// try using it to prevent further errors.
func fileExists(filename string) bool {
	info, err := os.Stat(filename)
	if os.IsNotExist(err) {
		return false
	}
	return err == nil && !info.IsDir()
}
