# Zahlenratespiel - Eingaben zeilenweise lesen

Diese Ausbaustufe liest jeden Tipp als ganze Zeile und prüft selbst,
ob er eine ganze Zahl ist. Die Einstellungen werden wie in `08-settings`
aus der Datei `settings.txt` gelesen.

Bisher hat `fmt.Scan` die Eingabe in einzelne Wörter zerlegt und daraus Zahlen gelesen.
Dabei sind Eingaben, die keine ganzen Zahlen sind, nicht sinnvoll behandelt worden:

- `abc` erzeugt mehrere Fehlermeldungen, eine für jeden Buchstaben.
- `12abc` zählt als Tipp 12, danach folgen weitere Fehlermeldungen.
- `3.7` zählt als zwei Tipps, 3 und 7, ebenso `5 7`.
- Strg+D (Ende der Eingabe) beendet das Spiel nicht.
  Kommt die Eingabe aus einer Datei, die zu Ende ist, entstehen endlos viele Fehlermeldungen.

## Erläuterungen

- `bufio.NewScanner(os.Stdin)` erzeugt einen Scanner, der die Eingabe zeilenweise liest.
  `scanner.Scan()` liest die nächste Zeile, `scanner.Text()` liefert sie als Text
  ohne den Zeilenumbruch.
- `scanner.Scan()` liefert `false`, wenn die Eingabe zu Ende ist,
  z. B. nach Strg+D in der Konsole.
- `getInput` liest jetzt mit dem Scanner und fragt wie bisher so lange nach,
  bis eine gültige Zeile eingegeben wird. Neu ist ein zweiter Rückgabewert:
  `getInput` liefert die Zahl und `true`, oder `0` und `false`, wenn die Eingabe zu Ende ist.
  Dann bricht `run` das Spiel ab und verrät die gesuchte Zahl. Ansonsten ändert sich
  an `run` nur, dass es den Scanner erzeugt und an `getInput` übergibt.
- Der Scanner wird nur einmal am Anfang von `run` erzeugt und an `getInput` übergeben,
  statt für jeden Tipp einen neuen zu erzeugen. Ein Scanner kann nämlich schon mehrere
  Zeilen auf einmal gelesen haben, z. B. wenn die Eingabe aus einer Datei kommt.
  Mit einem neuen Scanner gingen diese verloren.
  Der Typ des Parameters, `*bufio.Scanner`, ist der Typ, den `bufio.NewScanner` liefert.
- `checkInput` bekommt jetzt die Zeile als Text. `strings.TrimSpace` entfernt Leerzeichen
  am Anfang und am Ende, `strconv.Atoi` wandelt den Text in eine Zahl um.
  Wie in `readSettings` zeigt ein Fehlerwert `err != nil` an, dass das nicht geklappt hat,
  z. B. bei `abc`, `3.7` oder einer leeren Zeile.
- `checkInput` liefert zwei Werte: die Zahl und ob die Eingabe gültig ist.
  Bei einer ungültigen Eingabe ist die Zahl 0 und wird nicht verwendet.

## Beobachtungen

- Jede Zeile ist genau ein Tipp. Eine ungültige Zeile erzeugt genau eine Fehlermeldung
  und kostet keinen Versuch.
- Weil `checkInput` die Eingabe als Text bekommt, lassen sich nun auch Eingaben testen,
  die keine ganzen Zahlen sind. Die Tests in `main_test.go` prüfen neben den Grenzen
  z. B. `abc`, `3.7` und eine leere Zeile.
- Weil `getInput` den Scanner als Parameter bekommt, lässt sich auch das Nachfragen testen:
  Die Tests übergeben einen Scanner, der mit `strings.NewReader` aus einem Text liest
  statt von der Tastatur. In `07-tests` und `08-settings` war das nicht möglich,
  weil `getInput` dort direkt von der Tastatur liest.
