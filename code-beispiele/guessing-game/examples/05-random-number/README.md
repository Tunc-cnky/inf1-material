# Zahlenratespiel - Mehrere Versuche

Die Datei `main.go` enthält eine verbesserte Version des Spiels,
bei der die zu erratende Zahl nun zufällig gewählt wird.

## Erläuterungen

- In der `main`-Funktion wird die zu erratende Zahl nun mit der
  Funktion `rand.Intn(100)` erzeugt.
  
## Beobachtungen:

- Das Spiel ist damit "feature-complete": Die Grundfunktionalität
ist gegeben und es gibt keine offensichtlichen Einschränkungen mehr.
- Tipps außerhalb des Zahlenbereichs, z. B. 0 oder 500, werden aber noch
angenommen und kosten einen Versuch (siehe Beispiel `06-valid-input`).
- Als mögliche Erweiterung könnte man nun noch die Anzahl der Versuche
oder den Zahlenbereich variabel gestalten (siehe Beispiel `08-settings`).
