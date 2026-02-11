# Mine tanker
## 1. Refleksjon før start
Målet er å lage en PoC backend som:
- mottar arbitrær JSON fra klient
- persisterer data i Kafka
- returnerer status til klient
- prioriterer persistence fremfor datavalidering

### Antagelser
- "Arbitrær JSON" -> kun validering at input er gyldig JSON
- Høy throughput kan være aktuelt?
- Viktig med durability / persistens

### Tidligere erfaringer
Har tidligere brukt rabbitmq til enkel queue basert event messaging. Vet at Kafka fungerer annerledes
- Distribuert log, persistens av events, og replay
- Egner seg bedre til analyse og real time event streaming

### Tidlig "kjøre plan"
1. init project
2. kjør docker compose
3. Få koblet go app til kafka instans
4. start på http endpoints
5. Start med å produsere på topic med synkron "approach". 
    -enkelt og følger oppgaven definisjon av program flyt: "Klient -> Backend API -> Kafka -> 200 OK"

## 2. Drøfting av arkitektur før start
Lage ett enkelt diagram for å visualisere programflyten til meg selv: 
```mermaid 
flowchart LR
    c[Klient]
    m[Go Mikrotjeneste]
    k[Kafka]
    a[Abonnent]
    
    c -->|POST <br>JSON| m
    m -->|200 OK| c 
    m -->|Produce| k
    k --> |ACK| m
    a -.->|Consume| k
```

### Tanker rundt backend ansvar
- HTTP endepunkt som mottar POST fra klient.
- Backend validerer om klient sender gyldig JSON
- Sender data videre til Kafka
- Returnerer status til klient
    - OK eller eventuelle Kafka feil
- PoC har synkron flyt da den ikke returnerer 200 Ok før kafka writer er ferdig
    - go func
    - asynkron hadde gjort at klient ikke hadde for persitens garanti (oppgaven sa at persitens var viktig)

#### Feilhåndtering
- 200 -> event lagret
- 400 -> Invalid Json
- 503 -> kafka nede
- 504 -> backend / kafka timeout


## 3. Implementasjon og beslutninger tatt underveis
### Setup og Grunnleggende API
- Initialiserte prosjektet (git og go), lagde http endepunkter
    - net/http
    - `POST /events`
    - `GET /status`
- testet at jeg kunne kjøre kafka med compose 

### JSON håndtering
- "Arbitrær JSON" -> `json.RawMessage`
- kun syntaks validernig

### Kafka integrasjon
- Brukte segmentio/kafka-go
- koblet til topic `play-events`
- Problem
    - kafka-go lagde ikke topic selv med auto-create
- Løsning
    - opprettet topic manuelt i container


### Fant ut at Kafka har message size limit
- leste at kafka har message size limit og tenkte at dette kunne bli påvirket av å sende store JSON filer som blir om til message
- Løste det ved å sjekke at JSON filen var >1mb da den kommer inn med http endepunktet

### Testing 
- curl script med LLM generert JSON som ligner "aktuell" tv2 play data.
- kafka consumer script i container for å inspisere at alt kom på plass.

### Dependency Injection for Kafka writer

## 4. Problemer under veis
- Kafka har message size limit
- Lærte at HTTP request kan være raskere enn Kafka writes under høy last -> potensiell bottleneck
    - backpressue?
    - intern kø med go channels?

## 5. Refleksjon rundt problemene som oppstod
- Message size limit og potensiell bottleneck rundt at i en high througput situasjon så kan HTTP requests være raskere enn Kafka writes, ført til en ide om å implementere noe ala dette i backended:
    - go channel som intern kø
    - async prossess mellom klient->backend->kafka->OK

## 6. Videre forberdringer 
### Sikkerhet / Durability
- Bedre logging
    - Strukturert med log/slog
    - Logge hvor requests kommer fra (IP, request id)
- Microservice og kafka kommuniserer med TCP, viktig å passe på at TLS er konfigurert hvis PoC skal produksjonstest
- Bruk HTTPS mellom klient og backend i prod!
- Vurdere om man skal legge til auth mellom Klient og Backend API 
    - API key
    - JWT
- ratelimiting mellom klient og backend
- Sjekke i backend at den arbitrære json ikke overstiger kafkas message limit (1mb?)

### Testing
- Unit testing
- Integration testing
    - f.eks. http endepunkter testes med httptest
- DI / abstraksjon rundt kafka producer for testing
    - mock kafka writer

### Infrastruktur
- Bruk miljøvariabler (.env) for mer oversiktlig konfigurasjon av applikasjonen.
- Lage Dockerfil til go applikasjon slik at kan brukes i docker compose sammen med kafka
- Overvåking av tjenesten med Grafana og Prometheus

### PoC forbedringer
- Dele applikasjonen opp i packages for modularitet
- Lage en form for kø (go channel?) i backend for å håndtere høy load, siden HTTP requests kan være mye raskere enn kafka writes:
    - backpressure, retry strategy, HTTP 429
- KAFKA_CFG_AUTO_CREATE_TOPICS_ENABLE=false i kafka config, da i produksjon så setter man topics manuelt
- Implementere en enkel klient som konsumerer events

## 7. kommando huskeliste
lag ny topic
```bash
kafka-topics.sh \
--bootstrap-server localhost:9092 \
--create --topic play-events \
--partitions 3 \
--replication-factor 1

```
watch topic
```bash
kafka-console-consumer.sh \
  --bootstrap-server localhost:9092 \
  --topic play-events \
  --from-beginning
```