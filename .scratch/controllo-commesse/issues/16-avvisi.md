# Quando segnalare ai responsabili un rischio o una richiesta in ritardo?

Type: grilling
Label: wayfinder:grilling
Status: resolved
Blocked by: 07, 10, 11, 13

## Question

Quali scostamenti, cali di margine e tempi di attesa richiedono un avviso oltre agli indicatori già visibili? Definire destinatari, soglie, frequenza ed eventuale rientro dell’avviso per una commessa con 40 h di sforamento previsto su 500 h e una milestone in attesa da 30 giorni.

## Prerequisiti

- [Come si aggiornano la previsione a finire e il margine?](07-previsione.md)
- [Quale stato mostra il progetto con più milestone?](10-stato-fatturazione.md)
- [Chi può vedere ore, importi e costi e autorizzare gli invii?](11-accessi.md)
- [Quali decisioni devono consentire le dashboard di progetto e portafoglio?](13-dashboard.md)

## Answer

### Soglie iniziali configurabili per workspace

| Indicatore | Attenzione | Critico | Destinatari autorizzati |
| --- | --- | --- | --- |
| Ore previste oltre il budget operativo vigente | Dal 5% | Dal 10% | PM, direzione per il livello critico |
| Calo del margine previsto rispetto al margine iniziale | Da 5 punti percentuali | Da 10 punti o margine previsto negativo | PM e responsabile commerciale, direzione per il livello critico |
| Richiesta inviata in attesa di conferma | Da 7 giorni di calendario | Da 14 giorni | Backoffice, anche responsabile commerciale per il livello critico |

Le soglie sono inclusive. Il superamento minimo rimane visibile in dashboard anche sotto soglia. Se un dato manca o il denominatore è zero, si segnala il dato incompleto senza calcolare una percentuale artificiale. Per i progetti interni si applica il controllo delle ore, senza avvisi sul margine. Una previsione parziale resta contrassegnata come tale.

La durata dell’attesa decorre dal primo invio riuscito della richiesta pendente. Un semplice reinvio non azzera il conteggio. Un errore o un esito incerto richiede subito verifica e non fa partire un sollecito automatico.

### Frequenza e rientro

La dashboard si aggiorna quando cambiano i dati. Un controllo giornaliero aggiorna le scadenze. Kuayle notifica nell’app l’apertura di un avviso e il passaggio a un livello più grave. Per la stessa condizione aperta mantiene un unico avviso, senza ripeterlo ogni giorno. Al calo di gravità aggiorna il livello. Al rientro sotto soglia o alla conferma manuale chiude l’avviso e conserva lo storico. Se i dati diventano insufficienti, mostra lo stato da verificare invece di dichiarare risolto il rischio.

Si rispettano sempre i permessi economici e di progetto, inclusi quelli sui team privati. Gli avvisi non inviano email al cliente o al backoffice e non modificano il flusso di fatturazione.

Con 540 h previste su 500 h lo scostamento è +40 h (+8%), quindi il PM riceve un avviso di attenzione. Dal 40% al 34% il margine perde 6 punti percentuali. Una richiesta in attesa da 30 giorni è critica e resta un solo avviso aperto.
