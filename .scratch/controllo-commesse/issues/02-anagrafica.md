# Quali dati identificano un progetto cliente o interno?

Type: grilling
Label: wayfinder:grilling
Status: resolved

## Question

Come si identifica un cliente comune a più progetti nello stesso workspace? Quali informazioni servono per collegare il progetto all’offerta accettata e quali sono obbligatorie per un progetto interno?

Kuayle dispone già di responsabile, inizio e fine prevista. Quali date rappresentano impegni contrattuali, pianificazione e avvio o chiusura effettivi? Come si interpretano un rinvio e una riapertura? Distinguere un progetto interno da uno storico con cliente ancora sconosciuto.

## Answer

### Anagrafica condivisa nel workspace

Il cliente ha una sola anagrafica nel workspace, condivisa tra più commesse anche di team diversi. La ragione sociale e lo stato (attivo o archiviato) sono obbligatori. Codice cliente, partita IVA e note sono facoltativi. Le aggregazioni per cliente e divisione rispettano la visibilità delle singole commesse e degli importi.

### Divisioni e referenti del cliente

Un cliente può avere più divisioni, ciascuna con nome e descrizione e con più referenti. Per ciascun referente si possono registrare nome, cognome, ruolo, email e telefono.

Su ogni commessa si possono indicare una sola divisione, un referente principale e altri referenti. Divisione e referenti sono facoltativi. Il ruolo principale è relativo alla singola commessa.

L’anagrafica deve consentire di distinguere divisioni e referenti diversi per le commesse dello stesso cliente, senza duplicare il cliente. Per esempio, la gestione delle stampe fa capo alla Produzione, mentre per il controllo qualità l’interlocutrice è la Quality Manager. Il referente del cliente è distinto dal responsabile interno della commessa.

### Collegamento all’offerta accettata

L’offerta accettata ha una propria anagrafica. Cliente, codice offerta e data di accettazione sono obbligatori. Numero d’ordine del cliente (PO), documento dell’offerta e documento dell’ordine sono facoltativi. Questi riferimenti e documenti si registrano una sola volta e sono comuni alle commesse collegate.

Ogni commessa cliente fa riferimento a una sola offerta iniziale e ne condivide il cliente. La divisione, il referente principale e gli eventuali altri referenti sono facoltativi e si scelgono per commessa. Per ciascuna commessa si specificano il modello commerciale e il relativo dato economico obbligatorio, ossia il prezzo concordato a corpo o la tariffa oraria a consumo.

Per esempio, dalla stessa offerta possono nascere una commessa di sviluppo stampe a corpo da 15.000 € e una di assistenza a consumo a 100 €/h.

### Progetti interni e classificazione dello storico

Per ogni nuovo progetto si sceglie esplicitamente tra commessa cliente e progetto interno. La voce «Da classificare» è riservata ai progetti preesistenti con informazioni insufficienti. La sola assenza del cliente non basta per includerli tra i progetti interni.

Per un progetto interno sono obbligatori nome, responsabile, budget iniziale in ore e data di inizio prevista. Descrizione, team, budget economico di costo e data di fine prevista sono facoltativi.

Il controllo di gestione dei progetti interni comprende ore stimate, consuntivate e residue, costo iniziale, effettivo e previsto a completamento e scostamenti rispetto al budget. Ricavi, margini e fatturazione non si applicano.

### Responsabili e storico degli incarichi

Ogni commessa cliente richiede un responsabile di progetto (PM) e può avere un responsabile commerciale (Account). La stessa persona può ricoprire entrambi i ruoli. Per i progetti interni è previsto solo il PM, obbligatorio.

Per ciascun ruolo si conserva lo storico delle persone incaricate con la data di decorrenza di ogni incarico. Le autorizzazioni specifiche si definiscono separatamente nella decisione sugli accessi.

### Date della commessa cliente

La data di accettazione è obbligatoria e proviene dall’offerta collegata. Inizio e fine contrattuali sono facoltativi. L’inizio pianificato è obbligatorio e la fine pianificata è facoltativa. Kuayle registra automaticamente l’inizio effettivo al passaggio in lavorazione e la fine effettiva al completamento del progetto.

Lo scostamento dal piano e quello dall’impegno contrattuale si valutano separatamente. Con fine pianificata il 15 giugno, scadenza contrattuale il 30 giugno e completamento il 22 giugno, la commessa termina 7 giorni dopo il piano e 8 giorni prima della scadenza contrattuale.

### Rinvii e ripianificazioni

Il PM può aggiornare le date pianificate. Una modifica del piano lascia invariati gli impegni contrattuali. Per modificare la scadenza contrattuale serve un accordo con il cliente.

Per ogni variazione si conservano la data precedente, la nuova data, la motivazione, l’autore, la data della modifica e l’eventuale riferimento all’approvazione del cliente. Le date iniziali restano consultabili per confrontare il risultato sia con il piano originario sia con gli impegni aggiornati.

Se il PM sposta la fine pianificata dal 15 al 25 giugno e poi al 15 luglio, la scadenza contrattuale resta il 30 giugno finché il cliente non concorda il rinvio al 31 luglio.

### Riapertura di un progetto completato

La riapertura richiede una motivazione e riporta lo stesso progetto in lavorazione. L’inizio effettivo originario resta invariato. Si conserva nello storico ogni chiusura precedente e si lascia vuota la fine effettiva corrente fino al successivo completamento.

Le nuove ore aumentano il consuntivo e il costo del progetto e aggiornano il margine delle commesse cliente. Le segnalazioni al backoffice già effettuate restano valide.

Un progetto iniziato il 1° marzo e completato il 20 giugno viene riaperto il 5 luglio per anomalie. Al nuovo completamento, il 12 luglio, le date effettive correnti sono 1° marzo e 12 luglio. La chiusura del 20 giugno e la riapertura del 5 luglio restano consultabili per distinguere il costo del lavoro successivo alla prima chiusura.
