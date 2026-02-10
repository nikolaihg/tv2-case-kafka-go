# Mine tanker

## Refleksjon før start / brainstorming
Har bruk rabbitqm før til enkel event-messaging basert på POST til backend. Vet også at Kafka ikke er kø-basert på samme måte, men en dist. log med persistens i seg selv som gjør at man kan "finne igjen gamle events". 


Generere noe test json data med passende tema til tv2 play via LLM.

### Tanker rundt arkitektur
- API endepunkter som mottar POST requests fra "client"
- data sendes til ønsket kafka topic via producer
- feilhåndtering
    - Ikke verifisere struktur på json data
        - bare verifisere at det gyldig JSON
    - håndtere hvis kafka er nede på ett eller annet vis
- ASYNC: for å ikke blokkere requests / kafka
    - goroutines

#### Oversikt over flyt i PoC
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

### Plan
- [ ] 1. init project
- [ ] 2. kjør docker compose
- [ ] 3. Få koblet go app til kafka instans
- [ ] 4. start på http endpoints i go
    - POST
- [ ] 5. Start med å produsere på topic med synkron "approach", enkelt

### Feilmeldinger til client
- 200 OK (ACK fra kafka)
- 400 Ikke "godkjent" json 
- 500 Noe er feil i kafka
    - 503 kafka er nede
    - 504 kafka timeout

## Underveis refleksjon / Hendelser
- satt opp enkel http server ved bruk av https://pkg.go.dev/net/http 
- fulgte [segmentio/kafka-go](https://github.com/segmentio/kafka-go) sin dokumentasjon for å lære å produsere events til topics
- besluttet å prøve å bruke DI for kafka oppsett, slik at programmet kan vokse med mer config og lettere testing"
- Hadde trøbbel med at kafka-go ikke fant topic, selv om compose inneholder `KAFKA_CFG_AUTO_CREATE_TOPICS_ENABLE=true` 
    - løste dette ved å lage topic manuelt i kafka docker containeren::

### kommando huskeliste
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
  --topic your-topic-name \
  --from-beginning
```


## Videre forbedringer
- implementere en enkel klient som konsumerer events
- overføre PoC til asynkron
- logging
- Splitte opp main.go til pakker for oversikt

- overvåkning via grafana
- Dockerfil for "go microservice app"
    - kan integreres i docker compose for enkelt dev startup
- Testing
    - Unit testing med go's innebygde bibliotek
    - Integration testing (Teste HTTP endepunkter med httptest)
- Buffer i GO mikrotjeneste
    - i tilfelle kommunikasjon mellom micro -> kafka er tregere enn http requests inn i microservicen