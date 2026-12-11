# Zahlenratespiel - Mehrere Versuche

Die Datei `main.go` enthält eine Variante, bei der das Einlesen und Prüfen
der Eingabe und die Überprüfung des Tipps in Funktionen ausgelagert worden sind.
Außerdem gibt es Tests, die diese Funktionalität überprüfen.

## Erläuterungen

- Es gibt eine zusätzliche Funktion `checkInput()`, die prüft, ob die Eingabe
  im Zahlenbereich liegt, und bei einer ungültigen Eingabe eine Fehlermeldung gibt.
  Die Grenzen bekommt sie als Parameter.
- Die innere Schleife aus `06-valid-input` steht jetzt in einer Funktion `getInput()`.
  Sie fragt so lange nach einem Tipp, bis `checkInput()` ihn akzeptiert,
  und gibt ihn dann mit `return` zurück. Weil `return` auch die Schleife beendet,
  ist kein `break` mehr nötig. `run` ruft `getInput(1, 100)` auf
  und enthält dadurch keine verschachtelte Schleife mehr.
- Es gibt eine zusätzliche Funktion `checkGuess()`,
  die die Benutzereingabe überprüft und eine Rückmeldung gibt.
- Außerdem gibt es in einer separaten Datei `main_test.go` Tests,
  die die Funktionalität überprüfen.
- Die Tests für `checkInput()` verwenden die Grenzen 1 und 100 und die Zahlen
  direkt daneben, 0 und 101. An solchen Grenzwerten fallen Fehler wie `>`
  statt `>=` auf, die bei Zahlen mitten im Bereich unbemerkt bleiben.

## Beobachtungen:

- Am Spiel selbst hat sich nichts geändert, dieses Beispiel dient dazu,
  zu zeigen, wie man Code automatisiert testen kann.
- Für `getInput()` gibt es keinen Test, weil sie von der Tastatur liest.
  Wie man auch eine solche Funktion testen kann, zeigt `09-read-lines`.
