# Ortogenetyczne serwery Dawida — własny system, zero skromności

**Mały pendrive. Wielkie ambicje. Własny system harness.**

To nie jest kolejny nudny katalog ze skryptami. To ortogenetyczny serwer budowany warstwa po warstwie: nośnik 32 GB, automatyczny start, kontrola stanu, bezpieczna konfiguracja i twarda zasada — **żadnych sekretów w repozytorium**.

## Własny system harness

1. **Start** — [`harness/start.sh`](harness/start.sh) najpierw sprawdza gotowość, potem uruchamia lokalnie ustawioną usługę.
2. **Kontrola** — [`harness/healthcheck.sh`](harness/healthcheck.sh) pilnuje katalogu i wolnego miejsca.
3. **Konfiguracja** — [`harness/config.example.env`](harness/config.example.env) pokazuje kształt ustawień bez prawdziwych haseł i tokenów.
4. **Ochrona** — [`.gitignore`](.gitignore) blokuje lokalne sekrety, klucze, logi i kopie zapasowe przed przypadkowym commitem.
5. **Automat GitHub** — workflow w `.github/workflows/harness.yml` sprawdza skrypty przy zmianach.

## Sprzedaż: 5 USD

Pakiet startowy kosztuje **5 USD**. Szczegóły, zakres i kontakt: [`OFERTA.md`](OFERTA.md).

Bez fizycznego pendrive'a, bez sekretów, bez danych z niedostępnego `D:\Barbie`. Za to z pomysłem, automatem i ambicją większą niż 32 GB.
