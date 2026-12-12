# Che cosa rende una milestone da fatturare?

Type: grilling
Label: wayfinder:grilling
Status: resolved
Blocked by: 01

## Question

Quali dati definiscono una milestone, compresi importo o percentuale, eventuale data attesa e card di riferimento? Si possono collegare più milestone alla stessa card? Per il consumo, come si collegano la card completata e il periodo di ore valorizzate? Quali vincoli valgono per la somma delle quote a corpo?

Il completamento della card attiva la milestone. Kuayle può chiudere automaticamente un padre anche quando alcune figlie sono annullate. Quali chiusure sono valide ai fini commerciali? Che cosa accade se la card è già completata al collegamento, si riapre o viene spostata prima o dopo la segnalazione?

## Prerequisiti

- [Come si determina il ricavo a corpo e a consumo?](01-modello-commerciale.md)

## Answer

### Dati della milestone

Ogni milestone appartiene a una commessa cliente e richiede una descrizione e una card di riferimento. Una stessa card può attivare più milestone. La data prevista di fatturazione e le note per il backoffice sono facoltative. La data serve alla pianificazione. È il completamento della card ad attivare la milestone, anche a progetto ancora in corso.

### Importo a corpo

Per ciascuna milestone si indica un importo fisso oppure una percentuale del valore commerciale aggiornato della commessa. La somma delle quote in euro non può superare tale valore. Kuayle evidenzia l’eventuale importo ancora da pianificare.

Su 50.000 €, le quote del 30% all’avvio, 40% alla consegna dello sviluppo e 30% al collaudo valgono 15.000 €, 20.000 € e 15.000 €. Dopo aver pianificato le prime due quote restano 15.000 € da pianificare.

### Importo a consumo

La milestone richiede un periodo di competenza. La card determina quando la milestone diventa da fatturare. Il periodo individua le ore della commessa da valorizzare secondo le [regole del ricavo a consumo](01-modello-commerciale.md). Si sommano automaticamente le ore riconosciute e i bonus del periodo alle rispettive tariffe, escludendo le quote già segnalate al backoffice anche se i periodi si sovrappongono.

Con 80 h riconosciute e 5 h bonus a 100 €/h nel periodo, di cui 60 h già segnalate, restano da segnalare 2.500 €. Le ore ancora in attesa di riconoscimento restano escluse.

### Attivazione e modifiche della card

- Il completamento manuale o automatico rende da fatturare ogni milestone collegata ancora in attesa. Se il padre viene completato automaticamente con figlie annullate, Kuayle avvisa il responsabile. Collegare una card già completata attiva subito la milestone.
- Prima della segnalazione, la riapertura della card riporta la milestone in attesa. L’annullamento della card sospende la milestone.
- Se la card passa a un’altra commessa, Kuayle richiede di verificare il collegamento, sia prima sia dopo la segnalazione.
- Le segnalazioni già effettuate restano nello storico anche in caso di riapertura, annullamento o spostamento della card. La riapertura non genera una seconda richiesta per la stessa quota.

L’attivazione non invia email. Una persona autorizzata avvia esplicitamente la [segnalazione al backoffice](09-segnalazione.md).
