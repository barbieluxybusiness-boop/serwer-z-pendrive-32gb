# Harness — ortogenetyczny serwer na pendrive

Minimalny, bezpieczny harness startowy dla serwera uruchamianego z pendrive'a 32 GB. Cena pakietu: **5 USD** — szczegóły w [`../OFERTA.md`](../OFERTA.md).

## Zawartość

| Plik | Rola |
| --- | --- |
| `healthcheck.sh` | Kontrola katalogu roboczego i wolnego miejsca; nie zmienia danych. |
| `start.sh` | Start po kontroli stanu; bez ustawionej komendy usługi tylko raportuje gotowość. |
| `config.example.env` | Szablon konfiguracji wyłącznie z wartościami przykładowymi — bez sekretów. |

## Użycie (Linux / POSIX sh)

```sh
cp harness/config.example.env harness/config.env
# Edytuj harness/config.env lokalnie. Nie commituj tego pliku.
sh harness/healthcheck.sh
sh harness/start.sh
```

## Zasady bezpieczeństwa

- Nigdy nie commituj `config.env`, plików `.env`, haseł, tokenów ani kluczy prywatnych.
- Sekrety trzymaj poza repozytorium, np. w menedżerze sekretów.
- Kopie zapasowe trzymaj poza pendrive'em i testuj odtwarzanie.
- Harness nie formatuje nośnika, nie usuwa danych i nie pobiera kodu z sieci.
- `D:\Barbie` jest niedostępne i nie jest częścią tego pakietu.
