# Zahlenratespiel - Gültige Eingaben

Die Datei `main.go` enthält eine verbesserte Version des Spiels,
bei der Tipps außerhalb des Zahlenbereichs abgewiesen werden.
Der Spieler wird so lange erneut gefragt, bis er eine Zahl
zwischen 1 und 100 eingibt.

Das Beispiel zeigt eine Schleife ohne Bedingung, die mit `break` verlassen wird,
und eine Schleife innerhalb einer anderen Schleife.

## Erläuterungen

- Eingabe und Abfrage stehen nun in einer inneren Schleife `for { ... }`.
  Eine `for`-Schleife ohne Bedingung wird immer wieder ausgeführt,
  bis sie mit `break` verlassen wird.
- Die Bedingung `guess < 1 || guess > 100` ist erfüllt,
  wenn mindestens einer der beiden Vergleiche zutrifft (`||` bedeutet "oder").
  Dann ist die Eingabe ungültig und es gibt eine Fehlermeldung.
- Bei einer gültigen Eingabe verlässt `break` nur die innere Schleife.
  Danach wird der Tipp wie bisher mit der gesuchten Zahl verglichen.
  `return` beendet dagegen die ganze Funktion.
- Eine ungültige Eingabe zählt nicht als Versuch,
  denn die äußere Schleife geht erst nach einer gültigen Eingabe weiter.

## Beobachtungen

- Die Grenzen 1 und 100 stehen jetzt an drei Stellen: bei der Zufallszahl,
  in der Eingabeaufforderung und in der Prüfung. Wer den Zahlenbereich ändern will,
  muss alle drei Stellen anpassen. In `08-settings` werden daraus Variablen.
- Ob die Eingabe überhaupt eine ganze Zahl ist, wird weiterhin nicht geprüft
  (siehe Beispiel `09-read-lines`).
