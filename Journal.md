# Mine tanker

## Refleksjon før start / brainstorming
Generere noe test json data med passende tema til tv2 play via LLM.

### Tanker rundt arkitektur
- API endpoints mottar POST requests
- data sendes til ønsket kafka topic via producer
- feilhåndtering
    - håndtere hvis kafka er nede på ett eller annet vis
- ASYNC: for å ikke blokkere requests / kafka
    - goroutines

### slag plan
- [ ] 1. init project
- [ ] 2. kjør docker compose
- [ ] 3. Få koblet go app til kafka instans / ctx 
- [ ] 4. start på http endpoints i go
    - POST
    - GET
- [ ] 5. 

## Hendelser underveis

## Videre forbedringer
- 