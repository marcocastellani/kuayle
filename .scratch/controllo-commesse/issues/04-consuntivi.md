# Come si registrano e correggono le ore dalla card e dal foglio ore personale?

Type: grilling
Label: wayfinder:grilling
Status: resolved

## Question

La card e il foglio ore personale, nelle viste settimanale e mensile, alimentano lo stesso registro. Cosa identifica una registrazione, con quale granularità si inserisce e come si ripartiscono più sessioni di lavoro sulla stessa card nello stesso giorno? Servono approvazione e chiusura del periodo?

Una persona inserisce 1 h 30 dalla card e la rettifica a 1 h 45 dal foglio settimanale. Un collega aggiunge 45 minuti. Il totale comune deve essere 2 h 30. Chi può correggere il mese precedente, registrare su una card non assegnata o completata e vedere il dettaglio nominativo?

## Answer

### Registrazioni multiple e foglio personale

Ogni sessione è una registrazione distinta con persona, card, giorno, durata e nota facoltativa. Non occorre indicare entrata e uscita. Una persona può registrare più sessioni sulla stessa card nello stesso giorno.

La card e il foglio personale settimanale o mensile condividono le stesse registrazioni. La cella mostra il totale della persona per card e giorno. Aprendola si possono consultare e correggere le singole sessioni. Una rettifica sostituisce la durata della sessione selezionata senza duplicarla.

Tre sessioni di 1 h 30, 2 h e 45 minuti danno 4 h 15 nella cella. In un altro esempio, una sessione da 1 h 30 corretta a 1 h 45 e 45 minuti di un collega danno 2 h 30 sulla card.

### Durata delle registrazioni

Sia sulla card sia nel foglio ore la durata si registra in minuti interi, con precisione di un minuto. Non si applicano arrotondamenti automatici né si richiedono multipli di 15 minuti.

| Inserimento | Durata in minuti |
| --- | ---: |
| `2` | 120 |
| `1.5`, `1,5` o `1:30` | 90 |
| `45m` | 45 |
| `2h 15m` | 135 |

### Registrazione senza assegnazione

Dalla card e dal foglio personale ogni collaboratore interno autorizzato può registrare le proprie ore su qualsiasi card a cui ha accesso, anche se non è tra gli assegnatari. Restano validi i vincoli del workspace e dei team privati. La registrazione non modifica gli assegnatari. Le ore sono attribuite alla persona che ha svolto il lavoro e concorrono al consuntivo e al costo della card.

### Card completate

Si possono registrare e correggere le proprie ore su una card completata senza riaprirla, sia per lavoro svolto prima del completamento sia per interventi successivi. La regola vale dalla card e dal foglio personale, nel rispetto delle eventuali restrizioni del periodo. Si aggiornano consuntivi e costi. Lo stato della card e le milestone già raggiunte restano invariati.

### Chiusura mensile manuale

Il mese resta aperto finché una persona autorizzata decide di chiuderlo. Il cambio di mese non impone alcuna scadenza automatica. Fino alla chiusura ogni collaboratore può inserire e correggere le proprie ore anche per il mese precedente. La chiusura si applica al mese di svolgimento del lavoro sia dalla card sia dal foglio personale.

### Riapertura selettiva

La chiusura mensile vale per tutti i collaboratori e i progetti del workspace. Una persona autorizzata può riaprire un mese chiuso per un singolo collaboratore. Il collaboratore può nuovamente inserire e correggere le proprie ore per quel mese dalla card e dal foglio personale, nei limiti dei suoi accessi. Per gli altri collaboratori il mese resta chiuso.

### Permesso di gestione del foglio ore

Il workspace può assegnare il permesso di gestione del foglio ore agli utenti incaricati, ad esempio in amministrazione o nel backoffice. Chi ha il permesso può verificare lo stato di compilazione dei collaboratori, chiudere il mese per il workspace, riaprirlo per un singolo collaboratore e richiuderlo per quella persona dopo la correzione. Il ruolo di PM da solo non comporta la gestione della chiusura mensile.

Chi ha il permesso può consultare lo storico delle chiusure, riaperture e successive richiusure. Per ogni operazione si conservano autore, data, mese interessato e, per le operazioni individuali, collaboratore interessato.

### Conferma personale del mese

Ogni collaboratore può dichiarare completato il proprio foglio mensile con «Conferma mese». Chi gestisce il foglio ore vede per ciascun collaboratore il totale mensile e lo stato di compilazione (Non iniziato, In compilazione o Confermato). La conferma è informativa e lascia il foglio modificabile fino alla chiusura. Qualsiasi aggiunta, modifica o eliminazione di ore dopo la conferma riporta automaticamente il mese della persona interessata in compilazione, sia dalla card sia dal foglio personale.

Le ore alimentano il controllo di gestione appena registrate, senza attendere la conferma del collaboratore, l’approvazione di un responsabile o la chiusura mensile. Il riconoscimento commerciale delle ore da parte del cliente resta separato.

### Rettifiche per conto di altri

Ogni collaboratore può modificare le proprie ore nei mesi aperti. Solo chi dispone del permesso di gestione del foglio ore può inserire, modificare o eliminare registrazioni per conto di un altro collaboratore, nel rispetto dei vincoli di accesso del workspace e dei team privati. Il ruolo di PM da solo non autorizza queste operazioni. Per un mese chiuso occorre prima riaprire il periodo per il collaboratore interessato, anche quando interviene il gestore.

La cronologia conserva per ogni intervento sulle ore altrui l’autore, la data, il valore precedente e il nuovo valore. Le ore e il relativo costo restano attribuiti alla persona che ha svolto il lavoro. Se il foglio era confermato, la rettifica lo riporta in compilazione.

### Visibilità sulla card e sul foglio personale

I collaboratori con accesso alla card possono vedere stima, residuo, totale delle ore e singole registrazioni con nome, durata e note, comprese quelle dei colleghi. Restano validi i vincoli del workspace e dei team privati. La lettura delle ore non concede il diritto di modificare le registrazioni altrui né di vedere i costi.

Le viste settimanale e mensile del foglio personale sono riservate al titolare e ai gestori autorizzati. Essere PM o condividere una card con un collega non dà accesso al suo foglio personale.
