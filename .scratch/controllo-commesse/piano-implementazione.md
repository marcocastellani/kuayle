# Piano di implementazione del controllo commesse

**Stato** · Sviluppo da avviare. La [mappa](map.md) e il [glossario](../../GLOSSARY.md) alla revisione `2a48c17a` sono il riferimento funzionale. La suddivisione in incrementi, le dipendenze e il rilascio graduale sono proposte tecniche. Ogni riga indica un risultato verificabile e può essere suddivisa in più PR.

**Prima consegna utilizzabile in prova** · Registrare ore sulla card, correggerle nel foglio personale e ritrovarle una sola volta nel progetto. Per provarla servono le fasi 1 e 2. Usare dati fittizi fino alla verifica di chiusure, permessi, trasferimenti e dati storici. Disattivare gli invii reali durante le prove.

## 1. Accessi, progetti e anagrafiche

| ID | Dopo | Risultato | Prova di accettazione |
| --- | --- | --- | --- |
| P01 | — | Permessi gestionali separati, ambito workspace, team e progetto, storico dei cambi. Applicare i controlli del backend a ogni nuova funzione. | L’ospite che legge gli Insights non accede ai consuntivi. Un PM di A non modifica B. Un amministratore tecnico privo di permesso economico non accede ai costi. |
| P02 | P01 | Clienti, divisioni, referenti, offerte condivise, documenti protetti, modelli commerciali, prezzi, massimali e variazioni. | Una sola offerta alimenta due commesse distinte, una a corpo e una a consumo. La variazione conserva l’originale. Nessun documento rivela progetti riservati. |
| P03 | P02 | Progetti cliente, interni e storici da classificare. PM, commerciale, incarichi, date, rinvii, riaperture e budget iniziale. | Un vecchio progetto senza cliente resta da classificare. Il primo avvio fissa il budget. Il rinvio operativo preserva la scadenza contrattuale. La riapertura preserva la prima chiusura. |

**Primo taglio per P01.** Preparare due workspace, due team di cui uno privato, due progetti, un ospite, un PM e due gestori con permessi disgiunti. Iniziare con una prova negativa sull’assegnazione non autorizzata di un permesso e una positiva sulla sua concessione e revoca. Verificare che un permesso sul foglio ore non conceda i costi e che il diritto di invio non conceda la conferma. Usare il [catalogo dei permessi](../../BE/internal/domain/permission_catalog.go), le [regole dei ruoli](../../TECHNICAL.md#workspace-roles) e i [test di concorrenza](../../BE/internal/repository/privacy_concurrency_test.go). Allineare concessioni predefinite, eccezioni di team e ambiti dei token personali. Tenere distinti profili di gestione e ruoli professionali.

## 2. Registro ore, stime e foglio personale

| ID | Dopo | Risultato | Prova di accettazione |
| --- | --- | --- | --- |
| P04 | P03 | Stime proprie facoltative, acquisizione iniziale, revisioni, classificazione tramite etichetta Bug del workspace. | Zero intenzionale e stima assente restano distinti. Una revisione da 10 a 16 h conserva le 10 h originali. Una diversa etichetta omonima di progetto non identifica un bug. |
| P05 | P04 | Sessioni distinte al minuto, note, rettifica ed eliminazione tracciate. Conservare da subito persona, data di lavoro, card, classificazione e attribuzione alla commessa o quota non attribuita. Proteggere le card con ore anche dalle operazioni massive. | Correggere 90 in 105 minuti e aggiungere 45 minuti di un collega produce 150 minuti. Una card completata o non assegnata accetta ore senza cambiare stato. Rimuovere Bug preserva le ore precedenti. Una prima stima tardiva non riscrive l’originale. |
| P06 | P05 | Consolidati della gerarchia e totali per progetto, inclusi annullamento, cambio di padre, eliminazione e ripristino. | Con 10, 20 e 5 h stimate e 4, 22 e 1 h lavorate, il padre ha 6 h residue proprie e 8 h consolidate. Su 50 h di progetto ne restano 23. Nascondere un team esclude anche i suoi contributi ai totali. |
| P07 | P05 | Foglio settimanale e mensile, griglia per progetto, passaggio dalla card alla cella e modifica delle sessioni. | Correggere una sessione dal mese aggiorna settimana e card. Nel foglio si vedono solo le ore personali. Ripetere da tastiera e su schermo stretto. |
| P08 | P06, P07 | Conferma personale, chiusura manuale del workspace, riapertura individuale, correzioni delegate e cronologia. | Una modifica annulla la conferma. A mese chiuso falliscono sia card sia foglio, anche per il gestore. Riaprire per una persona non sblocca le altre. Verificare salvataggio concorrente alla chiusura. |

## 3. Attribuzioni, costi e ricavi

| ID | Dopo | Risultato | Prova di accettazione |
| --- | --- | --- | --- |
| P09 | P03 | Ruoli professionali e due storici indipendenti per assegnazioni e costi. | Un collaboratore ha un ruolo alla volta nel workspace. Un cambio a febbraio conserva il costo applicabile a gennaio. Solo il gestore dei costi può rettificare lo storico. |
| P10 | P08 | Riconoscimento, attesa, rifiuto, bonus e residuo commerciale. Separare budget operativo, massimale contrattuale e corrispettivo. | Con 100 h, 60 riconosciute, 10 in attesa e 5 bonus ne restano 25. Dopo il rifiuto delle 10 ne restano 35. A 100 €/h il ricavo riconosciuto è 6.500 €. I bonus non generano costo. |
| P11 | P10 | Rettifica tra card, cambio commessa, continuazione su altro pacchetto, ripartizione delle sessioni e recupero delle ore non attribuite. | Con 5 h disponibili e 12 h lavorate, 5 restano in A e 7 passano in B. La sessione a cavallo rimane riconciliabile. Un periodo bloccato o un accesso mancante impedisce scritture parziali. |
| P12 | P09, P11 | Valorizzazione per data di lavoro, ripartizione dei costi e ricavi, copertura storica per indicatore e ricalcolo mirato. | La rettifica da 8 a 10 h a 40 €/h più 4 h a 45 €/h porta il costo da 500 a 580 €. Una quota spostata non duplica il costo. Se mancano dati, mostrare il parziale e sospendere il margine interessato. |

**Vincolo sui dati.** Non ricostruire il progetto di una sessione dalla sola posizione corrente della card. Per ogni trasferimento la somma dei minuti attribuiti e non attribuiti deve coincidere con la durata personale, anche sotto concorrenza. Conservare la provenienza delle quote necessaria alle rettifiche commerciali. Distinguere date di lavoro, competenza del bonus, registrazione e conferma. Per i calcoli monetari usare aritmetica decimale esatta e verificare la quadratura dei centesimi nelle ripartizioni.

## 4. Previsione e controllo operativo

| ID | Dopo | Risultato | Prova di accettazione |
| --- | --- | --- | --- |
| P13 | P12 | Ore a finire per card e quota manuale del PM, costo futuro per ruolo o standard, ricavo atteso e margini con grado di affidabilità. | 380 h + 160 h su 500 danno 540 h e +8%. Tre ruoli da 30, 45 e 60 €/h per 40 h danno 1.800 €. Con ricavo nullo la percentuale è indefinita. Il costo standard non copre lacune nei consuntivi. |
| P14 | P13 | Viste progetto e portafoglio, filtri per cliente e periodo, dettaglio card, budget, date ed evidenza delle attività annullate e dei bug. | Cambiando mese variano le ore del periodo e restano distinguibili i cumulati. Un progetto interno mostra costi e scostamenti senza margine. Nessuna combinazione di filtri rivela una tariffa riservata o ore di team privati. |

## 5. Milestone, segnalazioni e conferme

| ID | Dopo | Risultato | Prova di accettazione |
| --- | --- | --- | --- |
| P15 | P12 | Milestone a corpo e a consumo, collegamento alle card e stato commerciale separato. | Bloccare quote oltre il valore concordato. Una card completata attiva più milestone senza inviare email. Un padre chiuso con figlie annullate genera un avviso. Un periodo sovrapposto esclude le quote già segnalate. |
| P16 | P15 | Anteprima, autorizzazione esplicita, tentativi e storico, gestione di concorrenza ed esito incerto. Usare un server SMTP di prova. | Due invii contemporanei producono una sola richiesta. Un errore dopo possibile accettazione richiede verifica. L’accodamento non equivale a invio. L’accettazione porta in attesa di conferma senza aumentare il fatturato. |
| P17 | P16 | Conferma manuale con data obbligatoria, rettifiche collegate alla richiesta, aggregazione per stato e protezione delle card segnalate. | Su 50.000 € il secondo invio porta l’attesa da 15.000 a 35.000 €. Solo la conferma delle due quote porta il fatturato al 70%. Correggere 1.000 in 800 € conserva l’originale e applica −200 € una volta. Provare anche un esito incerto. |

Non attivare gli invii reali prima di P17. Conservare versione della richiesta, riferimenti alle quote, autore, destinatari ed esito. Distinguere la risposta all’invio dei dati dalla chiusura della connessione nel [mittente SMTP](../../BE/pkg/mail/mail.go). Un errore di rete non autorizza da solo un secondo invio. Nessuna emissione fiscale è prevista in Kuayle.

## 6. Dashboard complete, avvisi e avvio controllato

| ID | Dopo | Risultato | Prova di accettazione |
| --- | --- | --- | --- |
| P18 | P14, P17 | Completare il riepilogo commerciale e la vista del backoffice, collegare gli stati alle milestone e aggiungere gli avvisi configurabili. | Verificare le priorità degli stati e l’ordine per attesa. +8% sulle ore e −6 punti di margine generano attenzione. Una richiesta di 30 giorni è critica. Nessun avviso duplicato, rientro tracciato e nessuna notifica a utenti non autorizzati. |
| P19 | P18 | Prova di migrazione e rilascio in un workspace pilota. Verificare ripristino e riconciliazione prima dell’estensione. | Eseguire il percorso offerta → ore → rettifica → margine → richiesta simulata → conferma. Riconciliare minuti e importi, verificare gli accessi dopo una revoca e ripetere l’aggiornamento su dati storici incompleti. |

### Sequenza di lavoro e rilascio

- P09 può partire dopo P03. P06 e P07 possono procedere separatamente dopo P05. Dopo P12 le fasi 4 e 5 sono indipendenti fino a P18.
- Prima della prova pilota preparare dati rappresentativi su PostgreSQL temporaneo. Introdurre prima modifiche additive e retrocompatibili. Classificare i progetti storici progressivamente, conservando dati mancanti e copertura per indicatore. Controllare le quadrature prima e dopo ogni recupero.
- Per il rilascio graduale si propone di abilitare prima ore e stime, poi importi ai soli autorizzati, infine invii espliciti dopo la prova con destinatari controllati. Arrestare l’estensione se si rilevano differenze di quadratura, visibilità indebita o duplicazioni.
- In caso di problemi sospendere nuovi invii e scritture interessate, preservare cronologia e richieste in corso e tornare alla versione compatibile precedente. Verificare in anticipo il ripristino su copia. Prima di riattivare gli invii riconciliare gli esiti incerti con il backoffice.

### Punti di integrazione e verifiche per ogni incremento

- Seguire [backend](../../AGENTS/SKILLS/kuayle-backend/SKILL.md) e [frontend](../../AGENTS/SKILLS/kuayle-frontend/SKILL.md). Partire dalle [route](../../BE/cmd/server/routes.go), dai servizi [progetti](../../BE/internal/service/project.go) e [card](../../BE/internal/service/issue.go), dalla [scheda](../../UI/src/lib/features/issues/IssueDetail.svelte) e dalla [creazione progetto](../../UI/src/lib/features/projects/CreateProjectDialog.svelte). Riusare shadcn-svelte. I prototipi sono riferimenti di comportamento, con dati fittizi.
- Verificare aggiornamenti singoli e massivi, annullamento, ripristino e cancellazione definitiva con le [regole di eliminazione](../../TECHNICAL.md#soft-delete-and-undo) e i [test esistenti](../../UI/tests/e2e/issue-undo.test.ts). Operazioni correlate, quote e cronologia devono essere coerenti nella transazione. Pubblicare aggiornamenti solo dopo il salvataggio.
- Per ogni variazione comportamentale partire da un test fallito osservabile, poi implementare e verificare secondo la [matrice dei test](../../AGENTS/SKILLS/kuayle-testing/SKILL.md). Provare migrazioni e concorrenza con PostgreSQL reale di prova, separando i test saltati da quelli superati. Verificare interfaccia su desktop, mobile e tastiera. Controllare accessi diretti, link pubblici, token, aggregati, cronologia ed eventuali esportazioni.
- Aggiornare contratti e [OpenAPI](../../docs/api.md) quando necessario, documentazione e istruzioni interessate nella stessa modifica. Seguire il [flusso worktree e PR](../../AGENTS/SKILLS/kuayle-worktree-pr/SKILL.md) e controllare la [selezione CI](../../scripts/ci/README.md) sull’intero diff. Nessun merge senza autorizzazione.

### Tracciabilità delle decisioni

- [Come si determina il ricavo a corpo e a consumo?](issues/01-modello-commerciale.md) → P02, P10, P12, P13
- [Quali dati identificano un progetto cliente o interno?](issues/02-anagrafica.md) → P02, P03
- [Quando si fissa la stima iniziale e come si gestiscono le revisioni?](issues/03-stime.md) → P03, P04, P05
- [Come si registrano e correggono le ore dalla card e dal foglio ore personale?](issues/04-consuntivi.md) → P05, P07, P08
- [Quale costo orario si applica al lavoro svolto?](issues/05-costo.md) → P09, P12
- [A quale progetto si attribuiscono le ore di un sottoalbero?](issues/06-consolidamento.md) → P06, P11, P12, P17
- [Come si aggiornano la previsione a finire e il margine?](issues/07-previsione.md) → P13, P14
- [Che cosa rende una milestone da fatturare?](issues/08-milestone.md) → P15
- [Quando si considera inviata l’email al backoffice?](issues/09-segnalazione.md) → P16, P17
- [Quale stato mostra il progetto con più milestone?](issues/10-stato-fatturazione.md) → P17, P18
- [Chi può vedere ore, importi e costi e autorizzare gli invii?](issues/11-accessi.md) → P01 e tutte le fasi
- [Come si passa dalla card al foglio ore personale?](issues/12-viste-ore.md) → P06, P07
- [Quali decisioni devono consentire le dashboard di progetto e portafoglio?](issues/13-dashboard.md) → P14, P18
- [Da quando sono attendibili i dati dei progetti preesistenti?](issues/14-storico.md) → P03, P12, P19
- [Come si comunica al backoffice una rettifica dopo la segnalazione?](issues/15-rettifiche.md) → P16, P17
- [Quando segnalare ai responsabili un rischio o una richiesta in ritardo?](issues/16-avvisi.md) → P18
