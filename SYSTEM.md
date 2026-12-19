# Ortogenetyczne serwery Dawida — własny system, zero skromności

**Mały pendrive. Wielkie ambicje. Własny system harness.**

**32GB pendrive = better than 1TB RAM**

To nie jest kolejny nudny katalog ze skryptami. To ortogenetyczny serwer budowany warstwa po warstwie: nośnik 32 GB, automatyczny start, kontrola stanu, bezpieczna konfiguracja i twarda zasada — **żadnych sekretów w repozytorium**.

## Własny system harness

1. **Start** — [`harness/start.sh`](harness/start.sh) najpierw sprawdza gotowość, potem uruchamia lokalnie ustawioną usługę.
2. **Kontrola** — [`harness/healthcheck.sh`](harness/healthcheck.sh) pilnuje katalogu i wolnego miejsca.
3. **Konfiguracja** — [`harness/config.example.env`](harness/config.example.env) pokazuje kształt ustawień bez prawdziwych haseł i tokenów.
4. **Ochrona** — [`.gitignore`](.gitignore) blokuje lokalne sekrety, klucze, logi i kopie zapasowe przed przypadkowym commitem.
5. **Automat GitHub** — workflow w `.github/workflows/harness.yml` sprawdza skrypty przy zmianach.

## Metryki częściowe — tylko to, co da się udowodnić

- **Udowodnione w GitHub Actions:** workflow „Automat harness — ortogenetyczne serwery” ma 3 uruchomienia i wszystkie zakończyły się sukcesem: #1 — 19.12.2026, 15:51 CET, 12 s; #2 — 19.12.2026, 18:20 CET, 13 s; #3 — 19.12.2026, 18:20 CET, 11 s. Status i historia: [GitHub Actions](https://github.com/barbieluxybusiness-boop/serwer-z-pendrive-32gb/actions). To dowodzi działania automatu CI, a nie uptime'u fizycznego pendrive'a.
- **Deklaracja Dawida do weryfikacji:** serwery na pendrive mają być online cały czas. To deklaracja właściciela — repozytorium nie publikuje pełnych metryk serwera ani zmierzonego uptime'u.

## Sprzedaż: 6 € — ONLY FOR FIRST 20 developers

Pakiet startowy kosztuje **6 €**. Pełny plik odblokowujesz przez Revolut: **[Odblokuj pełny plik — Revolut, 6 €](https://checkout.revolut.com/pay/a2a33e8b-f727-4e41-a171-1216f43ce122)**. Szczegóły, zakres i kontakt: [`OFERTA.md`](OFERTA.md).

Licencja własnościowa: [`LICENSE`](LICENSE) — właściciel Dawid Wilczyński; odsprzedaż licencji dozwolona wyłącznie na warunkach w pliku LICENSE, dystrybucja kodu zabroniona.

Bez fizycznego pendrive'a, bez sekretów, bez danych z niedostępnego `D:\Barbie`. Za to z pomysłem, automatem i ambicją większą niż 32 GB.

## Ewaluator i model namnażania — architektura / deklaracja Dawida

- **Ewaluator:** workflow [`.github/workflows/evaluator.yml`](.github/workflows/evaluator.yml) co 6 godzin (cron) wykonuje healthcheck harness i nadpisuje wyróżniony plik [`METRICS.md`](METRICS.md) znacznikiem czasu i wynikiem. Metryka jest częściowa i pochodzi wyłącznie z GitHub Actions.
- **Serwery na pendrive:** instancja bazowa z nośnika USB 32 GB, automat startu, kontroli stanu i odzyskiwania.
- **Namnażanie instancji:** model powielania z odtwarzalnego wzorca (konfiguracja bez sekretów + harness). Nie udowodniono nielimitowanego namnażania; limity: sprzęt, sieć, miejsce i trwałość flash.
- **Dodatkowy system na PC:** węzeł wspierający obok pendrive'a, np. zapasowy punkt startu/odtworzenia, bez sekretów w repozytorium.
- **Charakter inteligentny:** ograniczone, regułowe decyzje automatu (healthcheck, restarty w limicie, raportowanie bez danych wrażliwych). Nie udowodniono inteligencji w sensie AI — to deklaracja kierunku rozwoju.
