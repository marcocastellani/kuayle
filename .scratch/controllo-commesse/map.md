# Controllo delle commesse, ore e fatturazione

Label: wayfinder:map

## Destination

Arrivare a una specifica condivisa per controllare ore, costi e margine delle commesse Kuayle a corpo e a consumo, dall’offerta accettata alla conferma manuale della fatturazione dopo la richiesta al backoffice commerciale. Comprendere anche il controllo delle ore e dei costi dei progetti interni.

[Piano di implementazione incrementale](piano-implementazione.md) · Dipendenze, prove di accettazione e rilascio.

## Notes

Il perimetro concordato comprende i seguenti risultati verificabili.

- Ogni membro autorizzato può leggere sulla card la stima iniziale in ore, il consuntivo e il residuo. Per una card padre può confrontare i dati propri con il consolidato dell’intero sottoalbero.
- Card e foglio ore personale, nelle viste settimanale e mensile, aggiornano lo stesso registro. Rettificare una registrazione in una vista deve aggiornare l’altra senza duplicare le ore.
- Il progetto identifica un cliente oppure è interno. Ha una stima distinta dal totale delle card. Le date e i responsabili seguono le [regole di anagrafica](issues/02-anagrafica.md). Le dashboard consentono di riconciliare il dettaglio con i totali.
- I ruoli abilitati possono confrontare valore dell’offerta, costo del lavoro e margine in euro e in percentuale, compresa la previsione aggiornata a completamento. La visibilità delle ore non implica l’accesso agli importi.
- La card collegata a una milestone, quando completata, la rende da fatturare. Una persona autorizzata avvia esplicitamente l’invio email da Kuayle. Per ogni milestone occorre poter verificare data, autore ed esito del tentativo e riconoscere lo stato del progetto anche in caso di fatturazione parziale.

**Controlli sui numeri**

Su un progetto con 500 h di budget e 380 h lavorate restano 120 h. Se il team prevede altre 160 h per terminare, il totale previsto sale a 540 h. Lo scostamento atteso è di 40 h oltre il budget.

Un padre con 10 h proprie, una figlia con 20 h e una nipote con 5 h totalizza 35 h. Se vengono registrate rispettivamente 4, 22 e 1 h, il padre mostra 6 h residue proprie e 8 h residue consolidate. La figlia ha sforato di 2 h sul lavoro proprio. Se il progetto contiene solo queste tre card e ha una stima iniziale di 50 h, il residuo di progetto è 23 h. I due residui rispondono a domande diverse.

Con due milestone, dopo la segnalazione della prima la seconda deve poter diventare da fatturare anche se il progetto è ancora in corso. Dopo l’invio la prima milestone è «In attesa di conferma». Solo la conferma manuale della fatturazione la porta a «Fatturato». L’emissione è esterna.

**Contesto per le prossime sessioni**

Partire da [glossario](../../GLOSSARY.md), [istruzioni di progetto](../../AGENTS.md) e indice [AGENTS/SKILLS](../../AGENTS/SKILLS.md). Usare Wayfinder e, per le decisioni di dominio, grilling e domain-modeling. Per le verifiche di interfaccia usare prototype. Tenere conto delle regole di accesso del workspace e dei team privati anche nei totali.

I ticket sono file nella cartella `issues/`. Scegliere in ordine numerico il primo aperto, non assegnato e con tutti i prerequisiti risolti. Riservarlo con `Status: claimed` prima di iniziare. Registrare la risposta in `## Answer`, impostare `Status: resolved` e aggiungere qui il collegamento per titolo con una sintesi. Una decisione per sessione.

## Decisions so far

- [Come si determina il ricavo a corpo e a consumo?](issues/01-modello-commerciale.md) — A corpo vale il prezzo concordato, a consumo le ore riconosciute e i bonus alle tariffe di competenza. Il margine è indipendente dalle segnalazioni al backoffice.
- [Quali dati identificano un progetto cliente o interno?](issues/02-anagrafica.md) — Le commesse condividono clienti e offerte. I progetti interni e quelli da classificare restano distinti. Si conserva lo storico di incarichi, rinvii e riaperture.
- [Quando si fissa la stima iniziale e come si gestiscono le revisioni?](issues/03-stime.md) — Le stime delle card sono facoltative e le modifiche restano in cronologia. Il PM può rivedere il budget operativo conservando il confronto con quello iniziale e gli accordi commerciali.
- [Come si registrano e correggono le ore dalla card e dal foglio ore personale?](issues/04-consuntivi.md) — La card mostra ore e note dei collaboratori. Il foglio personale è riservato al titolare e ai gestori. La chiusura mensile è manuale e la riapertura può riguardare una singola persona.
- [Quale costo orario si applica al lavoro svolto?](issues/05-costo.md) — Si applicano il ruolo e il costo orario vigenti alla data del lavoro. Un permesso dedicato regola le rettifiche. Con costi incompleti il margine è indeterminabile.
- [A quale progetto si attribuiscono le ore di un sottoalbero?](issues/06-consolidamento.md) — La gerarchia determina i consolidati visibili. Ogni quota di lavoro si conta una sola volta nella commessa di competenza, anche quando una card usa più pacchetti ore.
- [Come si aggiornano la previsione a finire e il margine?](issues/07-previsione.md) — La previsione somma consuntivi, ore a finire delle card e lavoro ancora da pianificare indicato dal PM. Il margine previsto si confronta con quello iniziale, segnalando le previsioni parziali o non determinabili.
- [Che cosa rende una milestone da fatturare?](issues/08-milestone.md) — Il completamento della card attiva le milestone collegate. A corpo si pianificano quote, a consumo si valorizzano ore riconosciute e bonus del periodo ancora da segnalare. L’invio resta manuale.
- [Quando si considera inviata l’email al backoffice?](issues/09-segnalazione.md) — L’accettazione del messaggio da parte del server porta la milestone in attesa di conferma. Solo la conferma manuale con data di fatturazione la rende fatturata.
- [Quale stato mostra il progetto con più milestone?](issues/10-stato-fatturazione.md) — Lo stato commerciale è indipendente da quello operativo. Il riepilogo separa gli importi per stato e dà priorità alle anomalie e alle quote da fatturare.
- [Chi può vedere ore, importi e costi e autorizzare gli invii?](issues/11-accessi.md) — I profili distinguono accesso operativo, commerciale ed economico. Invio e conferma sono permessi separati. Anche i totali rispettano i vincoli sui dati riservati.
- [Come si passa dalla card al foglio ore personale?](issues/12-viste-ore.md) — La cella del giorno apre le sessioni personali. Stime, consuntivi complessivi e residui rimangono sulla card.
- [Quali decisioni devono consentire le dashboard di progetto e portafoglio?](issues/13-dashboard.md) — Dal portafoglio si risale alle card che spiegano gli scostamenti. La vista fatturazione distingue richieste inviate e conferme manuali.
- [Da quando sono attendibili i dati dei progetti preesistenti?](issues/14-storico.md) — I confronti usano periodi coperti da dati attendibili. Le ricostruzioni restano riconoscibili e le lacune esplicite.
- [Come si comunica al backoffice una rettifica dopo la segnalazione?](issues/15-rettifiche.md) — Una rettifica conserva la richiesta originale, espone la differenza e richiede un intervento esplicito del backoffice.
- [Quando segnalare ai responsabili un rischio o una richiesta in ritardo?](issues/16-avvisi.md) — Avvisi configurabili per sforamenti, cali di margine e attese del backoffice, con aggiornamento e rientro automatici.

## Not yet specified

Nessuna decisione aperta nel perimetro concordato.

## Out of scope

- Preparazione, negoziazione e approvazione dell’offerta prima dell’accettazione.
- Emissione fiscale, registrazione contabile, incasso e riconciliazione delle fatture.
- Implementazione del software durante la mappatura delle decisioni.
