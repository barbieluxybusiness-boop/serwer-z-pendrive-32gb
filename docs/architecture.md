# PENDRIVE FABRIC

## Cel

Zbudować przenośny, oszczędny kontroler, który scala wiele komputerów w jeden
logiczny klaster usług. Pendrive przenosi konfigurację i uruchamia kontroler;
nie udaje, że sam jest setkami komputerów, pamięcią RAM ani szybkim dyskiem.

Projekt jest inspirowany istniejącymi systemami orkiestracji i edge computing.
Nie deklaruje, że rozwiązuje problem, którego nikt wcześniej nie rozwiązał.
Jego wyróżnikiem ma być przenośny, tani kontroler, lokalne wykonanie, mały
narzut oraz jawne zasady kosztu, bezpieczeństwa i awarii.

## Status implementacji

Repozytorium zawiera pierwszy prototyp: kontroler Go, agenta telemetrycznego
dla Windows/Linux, heartbeat'y uwierzytelniane osobnym tokenem hosta, listę
żywych węzłów i planowanie zasobów w trybie dry-run. Nie wdraża aplikacji na
węzły, nie jest HA i nie ma ogólnego modelu AI.

Przy skali setek hostów docelowa architektura powinna dzielić flotę na
niezależne komórki (np. lokalizacja/region), z replikowanym kontrolerem i
trwałym schedulerem w każdej komórce. Globalny poziom powinien przenosić
polityki i stan pożądany, a nie tunelować każde zadanie przez pendrive.
Pendrive pozostaje bootstrapem awaryjnym, nie jedynym węzłem sterującym.

## Model: jeden klaster, wiele hostów

```text
                  D:\Serwer32GB (USB)
          bootstrap + podpisany manifest + UI
                            |
                 Fabric Controller
           katalog, scheduler, health state
               /            |           \
       agent host A    agent host B    agent host N
       usługi/API       cache/worker    usługi/API
               \            |           /
          lokalna sieć prywatna / VPN mesh
```

### Pendrive

- Przechowuje mały kontroler, publiczne manifesty, wersjonowane konfiguracje
  oraz narzędzia diagnostyczne.
- Nie przechowuje haseł, kluczy prywatnych, danych klientów ani jedynej kopii
  trwałych danych.
- Po starcie kontroler działa z RAM; zapisy stanu są porcjowane i trafiają na
  trwały magazyn hosta lub do jawnie wybranego zewnętrznego backupu.
- Odłączenie USB nie zatrzymuje już uruchomionych usług na hostach. USB służy
  do bootstrapu, naprawy i przeniesienia konfiguracji.

### Hosty

Każda maszyna w klastrze uruchamia małego agenta bez modelu AI. Agent zgłasza
heartbeat, zasoby i stan usług, a wykonuje wyłącznie wersjonowane zadania
z dozwolonego katalogu operacji. Połączenia agentów wychodzą do kontrolera;
nie wymaga się wystawiania hostów na publiczny Internet.

Każdy agent zgłasza `SERVER_CELL_ID`. Kontroler grupuje zasoby w komórki,
udostępnia sumaryczną pojemność RAM żywych hostów i może ograniczyć wybór
hosta do konkretnej komórki. Pierwsza polityka jest ryzykoświadomym bin-pack:
preferuje host o większym użyciu pamięci, ale tylko poniżej 85% i przy
wystarczającym wolnym RAM. To wskazanie w dry-run, nie uruchomienie pracy ani
udowodniona oszczędność energii.

„1 TB przenośnego RAM” może oznaczać tylko sumę pamięci wielu aktywnych hostów.
Nie jest to pamięć w pendrivie ani bezpośrednio adresowalny RAM dla dowolnej
aplikacji; opóźnienie i dostępność zależą od sieci i hostów. Agent ogranicza
swój Go runtime do jednego wątku i 48 MiB limitu pamięci, ale ten limit nie
obejmuje całego procesu/systemu operacyjnego.

Hosty dołącza się jawnie: operator uruchamia agenta, zatwierdza jego
jednorazowy kod dołączenia i przypisuje mu etykiety oraz limity. Nie ma
automatycznego skanowania cudzych sieci ani domyślnego SSH z roota.

## Planowanie pracy

Kontroler wybiera hosta według:

1. zdrowia i zgodności wersji agenta;
2. dostępnego RAM, CPU, miejsca i limitów operatora;
3. etykiet usługi, lokalizacji danych i wymaganej architektury;
4. opóźnienia do zależności oraz kosztu pracy hosta;
5. reguły rezerwowej: ograniczona kolejka na kontrolerze, bez niejawnego
   uruchamiania nieznanych poleceń.

Zadanie opisuje pożądany stan, wersję artefaktu, limity, timeout i politykę
wycofania. Scheduler może przenieść zadanie na inny host, gdy heartbeat
zniknie. Zadania zapisujące dane wymagają idempotency key albo jawnego
mechanizmu uzgadniania, żeby retry nie dublował płatności czy danych.

## Agent AI: opcjonalny planer, nie root

System działa bez AI. Agent AI jest wymiennym planerem, który może:

- odczytać metryki i dokumentację dozwolonych usług;
- zaproponować manifest lub zmianę konfiguracji;
- uruchomić zatwierdzone, ograniczone diagnostyki;
- uczyć się z wyników zadań i zatwierdzeń człowieka, zapisując wersjonowane
  obserwacje, a nie zmieniając samodzielnie własnego kodu ani uprawnień.

Wykonanie jest oddzielone od planowania. Bezpłatne modele mogą mieć limity,
warunki użycia i zmienną dostępność; model lokalny zużywa RAM/CPU hosta.
Nie obiecujemy nieograniczonego, bezpłatnego ani niezawodnego agenta.

## Bezpieczniki prototypu

1. Planowanie jest wyłączone domyślnie i wymaga jawnego `SERVER_SCHEDULING_ENABLED=true`.
2. API wymaga `dry_run:true`; nie wykonuje ani nie wysyła poleceń do hostów.
3. Wybiera tylko heartbeat'y młodsze niż 35 s, węzły poniżej 85% raportowanego
   użycia RAM, z wymaganym wolnym RAM/CPU. Odrzuca heartbeat'y częstsze niż co
   2 s i nie rejestruje więcej niż 2000 hostów.

Kontroler wymaga HTTPS dla zdalnego nasłuchu, a agenty odmawiają zdalnego HTTP.
Tokeny hostów mogą być różne i wiązane z konkretnym ID węzła. Jest to nadal
prototyp: przed wdrożeniem produkcyjnym potrzebne są krótkotrwałe certyfikaty
klientów/mTLS, odwoływanie tożsamości, HA i trwały storage.

Agent może samodzielnie wykonywać tylko wcześniej dopuszczone, odwracalne
operacje w budżecie i limitach operatora. Kasowanie danych, zmiany firewall,
publikowanie usług, rotacja sekretów, wydatki i dostęp do zewnętrznych kont
wymagają zatwierdzenia. Model nie otrzymuje klucza administratora.

## Tożsamość i bezpieczeństwo

- Każdy host dostaje osobną tożsamość o ograniczonym zakresie i rotowalnym
  certyfikacie; prywatny klucz nie trafia na USB.
- Manifesty oraz artefakty są wersjonowane i weryfikowane przed uruchomieniem.
- Interfejs wiąże się domyślnie tylko z loopback; dostęp zdalny wymaga
  prywatnej sieci i uwierzytelnionego proxy/VPN.
- Logi są ograniczone i rotowane. Sekrety i treści użytkowników są redagowane.
- Dziennik audytowy zawiera autora, zatwierdzenie, host, wersję manifestu,
  wynik i identyfikator zadania.
- Ograniczenia CPU, pamięci, liczby zadań i miejsca są egzekwowane na każdym
  hoście, nie tylko przez prompt agenta.

## Odporność i ekonomia

- Brak aktywnej pracy oznacza brak niepotrzebnych cykli modelu i workerów.
- Scheduler preferuje istniejące hosty, a nie tworzy maszyn lub usług sam.
- Kontroler może być odtworzony z podpisanego manifestu; stan klastra jest
  replikowany/backupowany poza pojedynczym pendrivem.
- Węzły kontynuują zadania już uruchomione według lokalnej polityki podczas
  krótkiej utraty kontrolera. Nowe zlecenia oczekują na powrót kontrolera.
- USB jest nośnikiem bootstrapu, nie współdzielonym dyskiem klastra. Bazy
  i pliki wymagające spójnego współdzielenia muszą mieć osobny magazyn.

## Etapy wdrożenia

### Etap 1 — bezpieczny prototyp

Jeden kontroler, jawnie dodane hosty, heartbeat, status zasobów, ograniczony
job runner i dashboard. Bez AI i bez zdalnego wykonywania dowolnych komend.

### Etap 2 — odporność

Podpisane manifesty, kolejka z idempotencją, retry z limitami, drain hosta,
wycofanie wdrożenia, backup/restore testowane na osobnym urządzeniu.

### Etap 3 — planer AI

Model jako opcjonalny klient API planowania, narzędzia tylko z allowlisty,
limity tokenów/kosztu i zapis proponowanych zmian do przeglądu.

### Etap 4 — pomiary

Testy na prawdziwych hostach: p50/p95 latencji, narzut RAM/CPU agenta,
przepustowość sieci i pamięci, zachowanie po awarii kontrolera oraz koszt
obsłużonego zadania. Nie porównywać USB do RAM jako równoważnych zasobów.

## Bounded civilization simulation

The controller seeds a local logical root and autonomously grows its tree at
most once per minute. Growth stops at 31 branches, depth 4, or two children
per branch. Each branch receives a stable `ORTEKK/1/<branch-id>` language ID and its own
deterministic command-token vocabulary, persisted in `civilizations.json` and
audited. Parent and child exchange an ORTEKK greeting/acknowledgment in the
local simulation when a branch is created. Status output includes a simulated
self-state model but makes no claim of phenomenal consciousness. Branches are
logical simulation records, not operating-system processes or deployed servers.

The dashboard terminal accepts a small allowlist of Polish/English natural
language intents and branch-specific tokens for help, list, status,
pause/resume, and explicit branch creation. Its local rule interpreter is not
a general AI model. It has no shell, arbitrary command execution, host
mutation, network access, or unbounded self-replication. Remote terminal
requests require the configured administrator token over the existing
HTTPS-only remote API boundary. `pokaż przepływ` compares serialized payload
sizes for recorded simulated messages against a JSON envelope; this is not a
network throughput benchmark. ORTEKK is experimental, so a 50% throughput
gain is not claimed.

## Kryterium gotowości

Nie nazywać prototypu klastrem produkcyjnym, dopóki dołączenie hosta,
wycofanie wdrożenia, utrata kontrolera, przywrócenie backupu i odmowa
nieuprawnionego zadania nie są przetestowane na rzeczywistych maszynach.
