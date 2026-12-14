# Commesse

Criteri di accettazione per la gestione delle commesse.

- Usare «Commesse» al posto di «Accordi commerciali». Verificare la gestione di 100 commesse in un progetto con più clienti.
- Nella pagina globale e nella sezione del progetto, mettere in primo piano la ricerca cliente per sola ragione sociale. Cercare separatamente le commesse per codice o descrizione.
- Filtrare per stato, periodo, tipologia e fatturazione. Consentire di nascondere le commesse chiuse e ordinare per importo, scadenza e ore residue.
- Consentire il raggruppamento per cliente con gruppi espandibili. Mostrare conteggi, importi e ore per gruppo e per l’intero risultato filtrato. Conservare i filtri al ritorno dalla modifica.
- Nella scheda cliente mostrare lo storico delle commesse tra progetti, valore complessivo, ore consumate e residue e situazione della fatturazione. Limitare elenchi e totali alle commesse autorizzate.
- Ogni card può avere al massimo una commessa corrente del progetto. Solo se questa è attiva si possono registrare ore sulla card. Il sistema le attribuisce automaticamente a quella commessa. Chi consuntiva non può scegliere una commessa diversa.
- Mostrare al collaboratore un grafico che renda riconoscibile lo sforamento del budget in ore senza esporre tariffe, importi o marginalità.

## Cambio di commessa sulla card

Il PM e gli utenti con i relativi permessi di gestione del progetto possono cambiare la commessa della card. Prima di confermare ogni cambio, chiedere a chi lo effettua di scegliere tra due opzioni. Mostrare la commessa di origine, quella di destinazione e le ore interessate.

- **Trasferisci anche le ore già registrate**. Spostare solo i consuntivi non fatturati della card imputati alla commessa di origine sulla nuova commessa insieme al lavoro residuo.
- **Trasferisci solo il lavoro rimanente**. Conservare i consuntivi sulle commesse di origine e attribuire le nuove ore alla nuova commessa.

Le ore fatturate e quelle lasciate su commesse precedenti restano dove sono. Il lavoro residuo contribuisce alla previsione di consumo senza generare ore consuntivate. Se il trasferimento previsto supera il budget disponibile della destinazione, mostrare prima lo sforamento in ore e richiedere una conferma esplicita per procedere.

Per ogni cambio registrare origine, destinazione, autore, data e ora, modalità scelta, ore trasferite, ore mantenute ed eventuale motivazione facoltativa. Dopo il cambio la card ha una sola commessa corrente. Il totale delle ore lavorate sulla card rimane invariato.

## Budget e progetti interni

- Mostrare sulla card due indicatori di consumo. Confrontare le ore della card con la sua stima e quelle di tutto il team sulla commessa con il relativo budget.
- Usare testo e colore. Sotto l’80% indicare «Regolare» in verde, dall’80% al 100% incluso «Attenzione» in arancione e oltre il 100% «Budget superato» in rosso.
- Al superamento del budget avvisare il collaboratore e notificare il PM. Consentire di registrare tutte le ore lavorate.
- Nei progetti interni assegnare alle card una commessa interna predefinita senza cliente né fatturazione.

## Esempi di verifica del trasferimento

- Una card stimata in 20 ore ha 12 ore registrate su A, di cui 4 fatturate. Trasferendo anche le ore registrate su B, 4 restano su A, 8 passano a B e 8 sono ancora da lavorare. Il totale consuntivato resta 12.
- Scegliendo invece solo il lavoro rimanente, tutte le 12 ore restano su A e le 8 residue sono previste su B. Dopo 3 ore lavorate su B, un cambio da B a C con trasferimento dei consuntivi sposta soltanto quelle 3 ore se non fatturate. Le 12 ore su A restano invariate.
- Se il trasferimento comporta 20 ore di impegno su una commessa con 10 disponibili, mostrare uno sforamento previsto di 10 ore. Annullando la conferma, la card e i consuntivi restano invariati.

## Ciclo di vita

Lo stato della commessa è indipendente dallo stato di fatturazione.

| Stato | Associare nuove card | Registrare ore |
| --- | --- | --- |
| Bozza | No | No |
| Attiva | Sì | Sì |
| Sospesa | No | No |
| Chiusa | No | No |

- Consentire la chiusura anche con card aperte. Le card conservano stato, annotazioni, storico e collegamento alla commessa chiusa. Nessun trasferimento obbligatorio alla chiusura.
- Un utente autorizzato può riaprire la commessa. Conservare lo storico della riapertura.
- Consentire l’eliminazione solo delle bozze prive di movimenti. Per le altre commesse usare la chiusura.
- La duplicazione è fuori ambito.

### Esempio di verifica

Una card aperta descrive una miglioria prevista tra sei mesi. Alla chiusura della commessa A, la card resta aperta e consultabile su A anche se la nuova commessa B non esiste ancora. Non si possono registrare nuove ore su A finché resta chiusa.

## Card in attesa e board

- Consentire la creazione di card senza commessa per annotare attività future.
- Mostrare sulla card il codice della commessa attiva, il codice con «Sospesa» o «Chiusa» negli altri stati associabili, oppure «Senza commessa» in assenza di collegamento.
- Filtrare la board per cliente, commessa, assenza di commessa e stato chiuso o sospeso. Una card collegata a una commessa chiusa non compare tra quelle senza commessa.
- Consentire la selezione multipla per assegnare le card a una commessa attiva dello stesso progetto. Per le riassegnazioni applicare permessi, scelte di trasferimento, vincoli sulle ore fatturate, avvisi di sforamento e storico previsti per il cambio individuale.
- Se la commessa manca, è sospesa o è chiusa, bloccare la registrazione delle ore e mostrare «Questa card non ha una commessa attiva. Contatta il responsabile di progetto per poter registrare le ore.»

### Esempio di verifica

Creare 15 card senza commessa e ritrovarle con il filtro dedicato. Verificare che la registrazione delle ore sia bloccata. Assegnarle insieme a una commessa attiva del progetto. Le 15 card escono dal filtro e le nuove ore confluiscono automaticamente nella commessa scelta.

## Elenco e dettaglio delle commesse

- Mostrare in tabella commessa, cliente, ore consuntivate rispetto al budget, percentuale di consumo con indicatore e stato. Rendere disponibili le colonne economiche solo a chi è autorizzato.
- Offrire filtri rapidi con conteggio per Tutte, Attive, In attenzione, Sforate, Sospese e Chiuse. «In attenzione» e «Sforate» misurano il consumo del budget e possono sovrapporsi agli stati. Una commessa attiva al 110% compare sia in Attive sia in Sforate e una sola volta in Tutte.
- Ricordare per ogni utente colonne visibili, ordinamento, raggruppamento e filtri.
- Esportare in Excel tutte le commesse del risultato filtrato, limitando i dati alle colonne visibili e autorizzate al momento dell’esportazione.

Il dettaglio comprende cinque sezioni, nel rispetto dei permessi.

| Sezione | Contenuto |
| --- | --- |
| Panoramica | Cliente, stato, responsabili e avanzamento |
| Attività | Card associate e relativo stato |
| Consuntivi | Ore registrate per persona e periodo |
| Economica | Budget, ricavi, costi e marginalità |
| Documenti e storico | Offerte, allegati e variazioni |

### Esempio di verifica

Su 100 commesse, cercare un cliente per ragione sociale e selezionare «Sforate». Aprire una commessa e tornare alla lista. Verificare che elenco ed esportazione contengano le stesse commesse filtrate e che un collaboratore senza permessi economici non trovi tariffe, importi o marginalità in nessuna delle due viste né nel file Excel.

## Budget e pianificazione

- Consentire commesse senza budget ore, anche a consumo. Mostrare le ore lavorate senza percentuale né soglie di consumo della commessa.
- Per una commessa con budget, calcolare la disponibilità per nuove attività sottraendo dal budget aggiornato le ore consuntivate e il solo lavoro residuo pianificato delle card aperte. Le ore già lavorate entrano nel calcolo una sola volta.
- Avvisare il PM quando il consumo previsto supera il budget. Distinguere la previsione dallo sforamento effettivo, che dipende solo dalle ore consuntivate.
- Consentire aumenti e riduzioni. Conservare il budget originario, quello aggiornato e, per ogni variazione, data, autore e motivazione.
- Mostrare il budget operativo del progetto, la somma dei budget delle commesse e lo scostamento. Il PM può pianificare attività senza copertura commerciale.

### Esempi di verifica

Con 100 ore di budget, 40 consuntivate e 35 residue pianificate restano 25 ore disponibili. Se si lavorano 5 delle ore previste, i consuntivi salgono a 45 e il residuo scende a 30. La disponibilità resta 25.

Se il PM pianifica altre 30 ore, la previsione sale a 105 ore. Mostrare uno sforamento previsto di 5 ore e un consumo effettivo del 45%.

## Avvio e codici commessa

Si parte senza dati pregressi. Non è prevista alcuna migrazione di accordi commerciali, card o consuntivi storici.

Alla creazione consentire di inserire un codice manualmente, anche da un gestionale esterno, oppure di generarlo automaticamente (ad esempio `COM-2026-0001`). Il codice deve essere univoco nell’intero workspace, anche tra progetti diversi e indipendentemente dalla modalità di assegnazione.

### Esempio di verifica

Creare una commessa con codice automatico nel progetto A. Tentare di inserire manualmente lo stesso codice nel progetto B dello stesso workspace e verificare che il duplicato venga rifiutato. Un codice esterno ancora libero deve essere accettato.
