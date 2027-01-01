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

Pakiet startowy kosztuje **6 €**. Zamiast płatności Revolut jest kontakt mailowy. Czekam na wiadomości od Was. Adres: [`KONTAKT.md`](KONTAKT.md). Szczegóły: [`OFERTA.md`](OFERTA.md), system: [`SYSTEM.md`](SYSTEM.md).

## Sprężenie flash — deklaracja Dawida

Sprężyłem flash równo 40 tysięcy razy. Wszystko zajmuje niecałe 97 MB, razem z plikami, które miałyby 15, nie mówiąc o GPU.

To deklaracja właściciela. Ten publiczny klon nie dokłada osobnego pomiaru tych liczb.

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

## Ewaluator — wyróżniony plik metryk

[![Ewaluator harness — metryki częściowe](https://github.com/barbieluxybusiness-boop/serwer-z-pendrive-32gb/actions/workflows/evaluator.yml/badge.svg)](https://github.com/barbieluxybusiness-boop/serwer-z-pendrive-32gb/actions/workflows/evaluator.yml)

### 📊 [`METRICS.md`](METRICS.md) — plik nadpisywany przez ewaluator

Ewaluator GitHub Actions ([`.github/workflows/evaluator.yml`](.github/workflows/evaluator.yml)) działa w harmonogramie **cron co 6 godzin** (`17 */6 * * *`, czas UTC; start może się opóźnić) oraz ręcznie przez `workflow_dispatch`. Przy każdym uruchomieniu wykonuje healthcheck harness i **nadpisuje [`METRICS.md`](METRICS.md)** znacznikiem czasu oraz wynikiem. To jedyna publikowana metryka: częściowa, tylko z GitHub Actions — nie jest to zmierzony uptime fizycznego pendrive'a.

## Model namnażania i system na PC — architektura / deklaracja Dawida

Poniższy model jest architekturą i deklaracją Dawida do weryfikacji, a nie udowodnionym twierdzeniem:

- **Serwery na pendrive:** instancja bazowa działa z nośnika USB 32 GB, z automatem startu, kontroli stanu i odzyskiwania (harness).
- **Namnażanie instancji:** model zakłada powielanie instancji z tego samego, odtwarzalnego wzorca (konfiguracja bez sekretów + harness), tak aby kolejne egzemplarze powstawały w przewidywalny sposób, a nie przez ręczne kopiowanie stanu. Nie twierdzimy, że udowodniono nielimitowane namnażanie — limity wyznaczają sprzęt, sieć, miejsce na nośniku i trwałość flash.
- **Dodatkowy system na PC:** obok pendrive'a przewidziany jest dodatkowy system na komputerze PC jako węzeł wspierający (np. zapasowy punkt startu/odtworzenia), przy zachowaniu zasady braku sekretów w repozytorium.
- **Charakter inteligentny:** automat ma podejmować ograniczone, regułowe decyzje (healthcheck, restarty w limicie, raportowanie bez danych wrażliwych). Nie twierdzimy, że udowodniono inteligencję systemu w sensie AI — to deklaracja kierunku rozwoju.
- **Platformy:** według deklaracji Dawida serwery działają na Windows, Linux, iPhone i Android; zakres na każdej platformie wymaga osobnej weryfikacji.

Udowodnione pozostaje wyłącznie to, co pokazuje ewaluator i GitHub Actions w [`METRICS.md`](METRICS.md).
