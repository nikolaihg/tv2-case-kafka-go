# Mine tanker

## Refleksjon før start / brainstorming
Har bruk rabbitqm før til enkel messaging av events. Vet at fra før at kafka ikke er en queue-based message broker, og at kafka er persistent i seg selv som gjør at man kan "finne igjen gamle events". 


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

### slag plan
- [ ] 1. init project
- [ ] 2. kjør docker compose
- [ ] 3. Få koblet go app til kafka instans / ctx 
- [ ] 4. start på http endpoints i go
    - POST
- [ ] 5. Start med å produsere på topic med synkron "approach", enkelt

### Feilmeldinger til client
- 200 OK (ACK fra kafka)
- 400 Ikke "godkjent" json 
- 500 Noe er feil i kafka
    - 503 kafke er nede
    - 504 kafka timeout

## Hendelser underveis

## Videre forbedringer
- overføre PoC til asynkron
- logging
- overvåkning via grafana
- Dockerfil for "go microservice app"
    - kan integreres i docker compose for enkelt dev startup
- Testing
    - Unit testing med go's innebygde bibliotek
    - Integration testing (Teste HTTP endepunkter med httptest)
- Buffer i GO mikrotjeneste
    - i tilfelle kommunikasjon mellom micro -> kafka er tregere enn http requests inn i microservicen