# Serwer z pendrive'a 32 GB

Publiczny eksperyment infrastrukturalny Dawida: czy mały serwer da się sensownie uruchamiać z pendrive'a o pojemności 32 GB i utrzymywać głównie automatycznie?

> Status: projekt koncepcyjny. To repozytorium opisuje założenia i plan; nie twierdzi, że opisana infrastruktura jest już wdrożona produkcyjnie.

## Cel

- Zbudować odtwarzalny, minimalny serwer startujący z nośnika USB 32 GB.
- Ograniczyć ręczną administrację przez automat startu, kontroli stanu i odzyskiwania usług.
- Jawnie udokumentować kompromisy, zamiast udawać, że pendrive zastępuje dysk serwerowy.

## Dlaczego to kontrowersyjna infrastruktura

- Pamięć flash w tanich pendrive'ach ma ograniczoną trwałość zapisów, a częste logi i aktualizacje przyspieszają jej zużycie.
- Wydajność i opóźnienia USB mogą być niestabilne, zależnie od kontrolera, portu i obciążenia.
- Jeden nośnik oznacza jeden punkt awarii: bez kopii poza pendrive'em utrata urządzenia może oznaczać utratę systemu i danych.
- Mały nośnik jest łatwy do zgubienia lub kradzieży, więc szyfrowanie i minimalizacja danych są ważniejsze niż wygoda.
- 32 GB szybko kończy się przy obrazach kontenerów, logach, aktualizacjach i kopiach zapasowych.

## Założenia docelowe

1. Minimalny system operacyjny i tylko niezbędne usługi.
2. Rozdzielenie systemu, konfiguracji i danych tak, aby nośnik dało się odtworzyć z udokumentowanej procedury.
3. Logi z rotacją i limitami rozmiaru; unikanie niepotrzebnych zapisów na flash.
4. Kopie zapasowe przechowywane poza pendrive'em i okresowo testowane przez odtworzenie.
5. Aktualizacje wykonywane świadomie, z planem wycofania, a nie bezwarunkowo przy każdym starcie.

## Automat

Automat ma docelowo odpowiadać za:

- start usług we właściwej kolejności po uruchomieniu systemu;
- kontrole stanu (healthchecki) i ograniczoną liczbę restartów przy awarii;
- raportowanie błędów bez ujawniania danych wrażliwych;
- rotację logów oraz kontrolę wolnego miejsca;
- przygotowanie kopii zapasowej poza nośnikiem USB;
- bezpieczne zatrzymanie usług przed wyłączeniem lub restartem.

Każdy element automatu powinien być idempotentny: ponowne uruchomienie nie może psuć poprawnego stanu ani dublować danych.

## Bezpieczeństwo i brak sekretów

W tym publicznym repozytorium nie wolno umieszczać:

- haseł, tokenów, kluczy prywatnych ani kodów odzyskiwania;
- plików `.env` z prawdziwymi wartościami;
- certyfikatów prywatnych, kopii zapasowych ani baz danych;
- danych osobowych i prywatnych adresów infrastruktury.

Sekrety mają pozostawać poza repozytorium, w menedżerze sekretów lub bezpiecznie przekazywanych zmiennych środowiskowych. Przykładowe konfiguracje mogą zawierać wyłącznie wyraźne placeholdery. Jeżeli sekret kiedykolwiek trafi do historii Gita, należy go unieważnić i zrotować — samo usunięcie pliku nie wystarczy.

## Zakres repozytorium

Repozytorium jest publiczne i może zawierać notatki projektowe, sprawdzone skrypty oraz szablony konfiguracji pozbawione wartości produkcyjnych.

Lokalny Kairos nie jest częścią tego repozytorium i nie jest tu publikowany.

## Kryteria przerwania eksperymentu

Eksperyment należy zatrzymać lub przenieść na właściwy dysk, jeżeli:

- nośnik zgłasza błędy odczytu/zapisu albo system plików wymaga częstych napraw;
- odtwarzanie z kopii zapasowej nie działa w praktyce;
- zużycie miejsca lub zapisy flash wymykają się kontroli;
- usługi wymagają danych, których nie wolno ryzykować na jednym pendrive'ie.

## Plan

- [ ] Wybrać minimalny system i sposób instalacji na 32 GB.
- [ ] Zaprojektować układ partycji oraz szyfrowanie.
- [ ] Opisać procedurę instalacji i odtwarzania krok po kroku.
- [ ] Dodać automat startu, healthchecków i rotacji logów.
- [ ] Przetestować kopię zapasową i pełne odtworzenie na zapasowym nośniku.
- [ ] Opublikować wyniki testów wydajności i trwałości.

## Cena: 6 € — ONLY FOR FIRST 20 developers

**32GB pendrive = better than 1TB RAM**

Pakiet startowy kosztuje **6 €**. Pełny plik odblokowujesz przez Revolut: **[Odblokuj pełny plik — Revolut, 6 €](https://checkout.revolut.com/pay/a2a33e8b-f727-4e41-a171-1216f43ce122)**. Szczegóły: [`OFERTA.md`](OFERTA.md), system: [`SYSTEM.md`](SYSTEM.md).

## Metryki częściowe — tylko to, co da się udowodnić

- **Udowodnione w GitHub Actions:** workflow „Automat harness — ortogenetyczne serwery” ma 3 uruchomienia i wszystkie zakończyły się sukcesem: #1 — 19.12.2026, 15:51 CET, 12 s; #2 — 19.12.2026, 18:20 CET, 13 s; #3 — 19.12.2026, 18:20 CET, 11 s. Status i historia: [GitHub Actions](https://github.com/barbieluxybusiness-boop/serwer-z-pendrive-32gb/actions). To dowodzi działania automatu CI, a nie uptime'u fizycznego pendrive'a.
- **Deklaracja Dawida do weryfikacji:** serwery na pendrive mają być online cały czas. To deklaracja właściciela — repozytorium nie publikuje pełnych metryk serwera ani zmierzonego uptime'u.

## Licencja

Licencja własnościowa: [`LICENSE`](LICENSE) — właściciel Dawid Wilczyński. Odsprzedaż licencji dozwolona wyłącznie na warunkach w pliku LICENSE; dystrybucja kodu zabroniona.

## Terminal serwera — podgląd częściowy (zredagowany)

Poniżej jest wyłącznie **zredagowany schemat podglądu terminala**, a nie prawdziwy output z pendrive'a Dawida — do fizycznego nośnika nie ma tu dostępu. Komendy i statusy są zamaskowane, a ścieżki, klucze, adresy IP i nazwy usług zostały wycięte, żeby na tej podstawie nie dało się odtworzyć kopii systemu.

```text
$ ██████████ --████████
  [████████] status: ████████
  [████████] ████████████████: ██ / ██
  [████████] ██████████: [REDACTED]
$ ██████████ ████████
  health: ████████  uptime: [REDACTED]  services: ████████
  [████████████████████████████████████████]
$ ████████
```

Pełny plik i szczegóły odblokowania za 6 €: [`OFERTA.md`](OFERTA.md) — ONLY FOR FIRST 20 developers.
