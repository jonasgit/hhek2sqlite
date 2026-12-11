# hhek2sqlite
Convert Hogia Hemekonomi database to sqlite-format

I mitten av 90-talet fanns ett program som hette Hogia Hemekonomi. Det sparar data i en mdb-fil. Det här är ett program för att konvertera den filen till ett modernare format kallat Sqlite. Det nya filformatet används av https://github.com/jonasgit/wHHEK

Det här programmet fungerar i Windows 10, 11 och Wine (Linux m.m.).  Åtminstone versioner aktuella i skrivande stund. För Wine behövs:
winetricks mdac28 jet40

Användning:

    hhek2sqlite.exe -optin hemekonomi.mdb -optout ekonomi.db
    hhek2sqlite.exe -backa -optin ny.mdb -optout ekonomi.db

Med `-backa` konverteras en sqlite-fil från wHHEK tillbaka till en ny mdb-fil som Hogia Hemekonomi kan öppna.

Sqlite-filen får samma tabeller och index som wHHEK skapar (se schema.go, som är en kopia av wHHEK:s). En mdb-fil skapas från Hogias tomma databas (TOMDB.MDB, samma som i wHHEK), så att den får Hogias format, tabeller och index. Belopp skrivs som tal, så Windows decimaltecken spelar ingen roll. Kolumner där Hemeko inte klarar NULL får samma värden som wHHEK ger dem. Har sqlite-filen dubbletter som Hemeko inte tillåter (t.ex. två konton med samma namn) avbryts konverteringen med ett felmeddelande, och ingen halvfärdig fil lämnas kvar.

Kolla om det finns en färdig under releases/assests

Status: Ganska komplett men se till att ha kopia/backup att återgå till vid eventuella problem.
