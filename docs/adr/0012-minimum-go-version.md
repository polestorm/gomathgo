# ADR 0012: najniższa wersja Go: 1.26

Stan: przyjęty (właściciel, 2026-11-27, decyzja dla całej rodziny go*go; zapisana tu 2026-12-02).

## Kontekst

Do tej pory moduł główny wymagał Go 1.22 (`go.mod`, README, `.claude/CLAUDE.md`), a `tools/compare`
Go 1.23.3. CI testowało na `["1.22", "stable"]`. Właściciel ustalił dla wszystkich repozytoriów rodziny jedną
najniższą wersję: Go 1.26; starszych nie wspieramy.

## Decyzje

1. **Każdy `go.mod` w repozytorium ma `go 1.26`**: moduł główny i `tools/compare` (polecenie `cmd/gomathgo`
   i pozostałe narzędzia leżą w module głównym). Moduł główny nadal nie ma sekcji `require`.
2. **CI testuje na `["1.26", "stable"]`** i używa akcji na Node.js 24 (`actions/checkout@v7`,
   `actions/setup-go@v7`).
3. **Pierwsze wydanie `v0.1.0` wymaga już Go 1.26.** Zmiana zapada przed tagiem, więc nie ma wydanej wersji
   dla starszego Go; tagów nie przesuwamy.
4. **Licznik fuzzingu się nie zeruje.** Zmiana `go.mod` nie dotyka kodu biblioteki, więc kampania przed
   `v0.1.0` (ADR 0009, punkt 8) biegnie dalej i liczy się dla kandydata do wydania.

## Skutki

Dokumenty, które podawały Go 1.22 (README, `docs/coverage.md`, `docs/methodology.md`, `.claude/CLAUDE.md`),
podają Go 1.26. Wpisy datowane w `docs/testing.md` (np. sprawdzenie na Go 1.22.12 z 2026-11-29) zostają, jak
są: opisują pomiar z tamtego dnia.
