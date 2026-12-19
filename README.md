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
