# Quale costo orario si applica al lavoro svolto?

Type: grilling
Label: wayfinder:grilling
Status: resolved

## Question

Il costo è individuale, per ruolo, per team o standard per commessa? Quale data determina la tariffa applicabile e chi può gestirne lo storico?

Una persona registra 8 h a gennaio e 4 h a febbraio, con costo che passa da 40 a 45 €/h il 1° febbraio. Quale costo mostra il progetto dopo una rettifica tardiva delle ore di gennaio? Cosa si mostra quando il costo manca, anche per progetti interni?

## Answer

### Costo orario per ruolo professionale

Per le commesse cliente e i progetti interni il costo delle ore lavorate si calcola moltiplicando la durata in ore per il costo orario del ruolo professionale applicabile. A parità di ruolo e periodo, il costo orario è lo stesso per tutti i collaboratori. La tariffa di vendita della commessa rimane indipendente dal ruolo.

### Assegnazione del ruolo

Nel workspace ogni collaboratore ha un solo ruolo professionale alla volta, valido per tutte le commesse e i progetti interni. Il ruolo non varia in base alla mansione svolta su una singola attività. Chi registra le ore non deve selezionarlo. Si conserva lo storico dei cambi di ruolo con le relative decorrenze.

### Decorrenza del costo e rettifiche tardive

Per ogni registrazione si usa la data di svolgimento del lavoro per individuare prima il ruolo del collaboratore e poi il costo orario di quel ruolo. Si mantengono due storici indipendenti con le rispettive decorrenze. La data di inserimento o di rettifica non cambia il costo orario applicabile. Una nuova decorrenza lascia invariati i costi del lavoro svolto prima di quella data.

Con 8 h a gennaio a 40 €/h e 4 h a febbraio a 45 €/h, il costo è 500 €. Se a marzo si rettifica gennaio da 8 a 10 h, nel rispetto della chiusura mensile, il costo di gennaio sale a 400 € e febbraio resta a 180 €. Il totale aggiornato è 580 €, con un aumento di 80 €.

### Costi mancanti

Se alla data del lavoro manca il ruolo del collaboratore o il costo orario del ruolo, le ore si registrano comunque e concorrono integralmente al consuntivo. Per commesse cliente e progetti interni si mostra come parziale la somma dei costi noti e si segnalano in dashboard le ore prive di valorizzazione. Un costo mancante non equivale a zero. Per le commesse il margine interessato è indicato come non determinabile, in euro e in percentuale. Per i progetti interni il margine resta non applicabile.

Quando si completa lo storico per le date interessate, Kuayle aggiorna automaticamente i valori economici. Con 40 h a 40 €/h, 30 h a 50 €/h e 20 h prive di costo, il consuntivo è 90 h, il costo parziale è 3.100 € e restano 20 h da valorizzare.

### Gestione costi del personale

Il permesso «Gestione costi del personale» è distinto da «Gestione foglio ore». Chi ne dispone può creare e modificare i ruoli professionali, assegnarli ai collaboratori, definire i costi orari, gestire le decorrenze di entrambi gli storici e consultare le ore prive di valorizzazione.

Chi ha il permesso può correggere retroattivamente gli errori negli storici. Kuayle ricalcola i valori economici per il lavoro interessato dalla correzione. La cronologia conserva ogni modifica con autore, data, valore precedente e nuovo valore.

Il ruolo di PM da solo non autorizza a modificare i costi. La visibilità degli importi di commessa viene definita nella decisione sugli [accessi](11-accessi.md).
