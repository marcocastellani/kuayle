# Kuayle

Termini per il controllo delle ore, del margine e delle richieste di fatturazione in Kuayle.

## Language

**Cliente**
Organizzazione che accetta una o più offerte. Nel workspace le sue commesse condividono la stessa anagrafica anche quando coinvolgono divisioni o team diversi.

**Divisione del cliente**
Area organizzativa del cliente interessata dal lavoro di una **commessa cliente**.

**Responsabile di progetto** (PM)
Persona interna che segue la pianificazione, l’avanzamento, i consuntivi, la stima a finire e i costi del progetto. Nelle commesse a consumo gestisce anche le **ore bonus**.

**Responsabile commerciale** (Account)
Persona interna che segue il rapporto commerciale con il cliente, l’offerta, le variazioni economiche e le condizioni di fatturazione.

**Referente del cliente**
Interlocutore presso il cliente per le attività di una **commessa cliente**. Per ciascuna commessa si può indicare un referente principale e affiancargli altri referenti.

**Offerta accettata**
Accordo commerciale con un **cliente**, identificato da un codice e dalla data di accettazione. Una o più **commesse cliente** condividono la stessa offerta e i relativi documenti.

**Commessa cliente**
Progetto che nasce da una sola **offerta accettata**, per tutto o parte del lavoro previsto, e segue un unico modello commerciale, **a corpo** o **a consumo**. Il suo perimetro commerciale in Kuayle comprende la **segnalazione al backoffice** e la conferma manuale della fatturazione.

**Variazione commerciale**
Modifica approvata dal cliente che aggiorna il valore economico o il budget in ore di una **commessa cliente** esistente, mantenendo il riferimento all’offerta iniziale.

**Da classificare**
Indicazione riservata ai progetti preesistenti per cui mancano le informazioni necessarie per distinguere una **commessa cliente** da un **progetto interno**.

**Progetto interno**
Progetto destinato ad attività interne, privo di un cliente a cui fatturare il lavoro.

**Budget iniziale del progetto**
Stima in ore fissata al primo passaggio del progetto in lavorazione, indipendente dalla somma delle stime delle card. Resta il riferimento storico anche dopo revisioni o riaperture.

**Budget operativo aggiornato**
Budget in ore del progetto dopo le revisioni del responsabile di progetto. Una revisione operativa lascia invariati gli accordi commerciali.

**Disponibilità da pianificare**
Differenza tra il **budget operativo aggiornato** e la somma delle stime proprie aggiornate delle card del progetto, ciascuna contata una sola volta. Un valore negativo indica che le attività pianificate superano il budget operativo.

**Stima propria**
Ore previste per il lavoro svolto direttamente su una card, escluse le attività delle sue discendenti.

**Bug**
Card contrassegnata con l’etichetta Bug del workspace per segnalare un difetto da diagnosticare o correggere.

**Stima dopo la diagnosi**
Stima formulata dopo aver indagato la causa di un bug. Resta distinta dalla stima iniziale della card anche quando è la prima stima disponibile.

**Consuntivo proprio**
Somma delle ore di lavoro registrate dai membri direttamente su una card.

**Consolidato di una card**
Totale che comprende la card e tutte le sue discendenti, ciascuna contata una sola volta, anche quando appartengono a progetti diversi. Si calcola separatamente per le **stime proprie** e per i **consuntivi propri**.

**Stima iniziale della card**
Stima presente al primo passaggio in lavorazione o alla prima registrazione di ore, se precedente. Se in quel momento manca, rimane assente anche quando viene inserita una stima successiva.

**Stima aggiornata della card**
Ultima stima delle ore totali necessarie per il lavoro della card, comprese le ore già lavorate.

**Residuo sulla stima aggiornata**
Differenza tra la stima aggiornata e le ore consuntivate sullo stesso insieme di attività.

**Residuo sulla stima iniziale**
Differenza fra le ore stimate inizialmente e quelle consuntivate sullo stesso insieme di attività. Un valore negativo indica uno sforamento.

**Ore in attesa di riconoscimento**
Ore lavorate su cui il cliente deve ancora pronunciarsi. Impegnano il budget commerciale senza generare ricavo riconosciuto.

**Ore respinte**
Ore lavorate che il cliente ha definitivamente rifiutato di riconoscere. Liberano il corrispondente budget commerciale e restano nel consuntivo e nel costo della commessa.

**Residuo commerciale**
Ore del budget commerciale ancora disponibili per il cliente. Le **ore bonus** riducono questo residuo e lasciano invariato il **residuo sulla stima iniziale**.

**Milestone di fatturazione**
Traguardo di una **commessa cliente** collegato a una card. Il completamento della card rende la milestone da fatturare.

**Periodo di competenza della milestone**
Intervallo che individua le ore riconosciute e i bonus di una **commessa a consumo** da includere nella richiesta di fatturazione, al netto delle quote già segnalate.

**Segnalazione al backoffice**
Email che una persona autorizzata invia da Kuayle al backoffice commerciale per richiedere la fatturazione di una milestone raggiunta. L’emissione della fattura avviene fuori da Kuayle.

**Commessa a corpo**
**Commessa cliente** con un corrispettivo fisso per il perimetro concordato, indipendente dalle ore effettivamente lavorate.

**Commessa a consumo**
**Commessa cliente** il cui corrispettivo dipende dalle ore riconosciute secondo le condizioni concordate.

**Massimale commerciale**
Limite in ore che il cliente e il fornitore possono concordare per una **commessa a consumo**. Il massimale vigente comprende il limite iniziale e le successive estensioni approvate dal cliente.

**Tariffa di vendita**
Prezzo orario concordato con il cliente per una **commessa a consumo**. In ogni data vale una sola tariffa per la commessa, indipendentemente dal ruolo e dalla persona che svolge il lavoro.

**Ore bonus**
Ore che il cliente accetta di pagare anche se il lavoro corrispondente non è stato erogato. Generano ricavo senza aggiungere ore al consuntivo o costi di lavoro.

**Data di competenza delle ore bonus**
Giorno a cui si riferiscono le **ore bonus** e che determina la **tariffa di vendita** applicabile. Può precedere la data di assegnazione.

**Registrazione di lavoro**
Singola sessione di una persona su una card in un giorno, con durata e nota facoltativa. Più sessioni possono riferirsi alla stessa persona, card e giornata.

**Registro ore**
Insieme delle registrazioni di lavoro per persona, card e giorno. La card e il foglio ore personale, nelle viste settimanale e mensile, mostrano e modificano le stesse registrazioni.

**Stima a finire**
Ore di lavoro ancora necessarie per completare un’attività. Per una card aperta e stimata corrispondono al residuo sulla stima aggiornata, con un minimo di zero.

**Stima del lavoro ancora da pianificare**
Ore che il responsabile di progetto prevede per attività future non ancora comprese nelle stime delle card. È facoltativa e distinta dalla **disponibilità da pianificare**.

**Stima a finire consolidata**
Somma delle ore a finire calcolate sul lavoro proprio di ciascuna card del sottoalbero, compreso il padre. Gli sforamenti di una card non riducono le ore ancora necessarie sulle altre.

**Previsione a completamento**
Proiezione del risultato finale che combina quanto già consuntivato con la **stima a finire**. Consente di anticipare lo scostamento dal budget e di aggiornare il margine previsto.

**Margine iniziale**
Differenza tra il ricavo previsto all’accettazione dell’offerta e il costo stimato inizialmente.

**Margine disponibile**
Quota del corrispettivo di una **commessa a corpo** che resta dopo aver sottratto i costi sostenuti. Deve ancora coprire i costi del lavoro da completare.

**Margine previsto a completamento**
Differenza tra il ricavo complessivo previsto e la somma dei costi sostenuti e dei costi stimati per terminare il lavoro.

**Ricavo riconosciuto a consumo**
Valore delle ore lavorate riconosciute dal cliente e delle **ore bonus**, ciascuna valorizzata alla tariffa applicabile nel rispetto dell’eventuale massimale.

**Ricavo potenziale in attesa di riconoscimento**
Valore delle **ore in attesa di riconoscimento** alla tariffa applicabile. Resta escluso dal margine consuntivo.

**Stato commerciale**
Indicazione sintetica dell’avanzamento della fatturazione di una commessa cliente, indipendente dallo stato operativo. Dà priorità alle anomalie e alle richieste da inviare o ancora da confermare.

**In attesa di conferma**
Stato della milestone dopo l’invio della richiesta al backoffice e fino alla conferma manuale della fatturazione.

**Fatturato**
Stato della milestone per cui è stata confermata manualmente l’avvenuta fatturazione. L’emissione della fattura avviene fuori da Kuayle.

**Date contrattuali**
Date di inizio e fine della commessa concordate con il cliente.

**Date pianificate**
Date in cui il responsabile di progetto prevede di iniziare e terminare i lavori.

**Date effettive**
Date in cui il progetto entra in lavorazione e viene completato.

**Riapertura**
Ritorno in lavorazione di un progetto completato. Conserva l’inizio effettivo originario e lo storico delle chiusure precedenti.

**Conferma personale del mese**
Dichiarazione del collaboratore di aver completato il proprio foglio mensile. Una successiva modifica delle ore del mese riporta il foglio in compilazione.

**Chiusura mensile del registro ore**
Azione esplicita con cui una persona autorizzata termina la consuntivazione ordinaria di un mese per tutto il workspace.

**Riapertura selettiva del registro ore**
Riattivazione della consuntivazione per un singolo collaboratore in un mese chiuso. La chiusura resta valida per gli altri collaboratori.

**Ruolo professionale**
Qualifica che determina il costo orario del lavoro, distinta dal ruolo di accesso al workspace. In ciascun workspace il collaboratore ricopre un solo ruolo professionale alla volta, comune a tutti i progetti.

**Costo orario per ruolo**
Costo di un’ora di lavoro attribuito a un **ruolo professionale** e condiviso dai collaboratori che ricoprono quel ruolo nello stesso periodo.

**Costo parziale**
Somma dei costi noti quando per una parte delle ore lavorate manca il ruolo professionale o il costo orario applicabile alla data del lavoro.

**Ore non attribuite**
Ore consuntivate che non sono ancora assegnate a una commessa cliente o a un progetto interno. Concorrono al costo aziendale anche prima dell’attribuzione.

**Costo orario previsionale standard**
Valore orario usato per il lavoro ancora da pianificare, le card senza assegnatari e le ore future degli assegnatari privi di costo noto. Il valore predefinito del workspace può essere personalizzato per progetto.

**Ricavo previsto a completamento**
Ricavo complessivo atteso al termine della commessa. A corpo coincide con il prezzo concordato aggiornato dalle variazioni approvate. A consumo comprende il ricavo riconosciuto e la quota incerta per ore in attesa e lavoro futuro, entro l’eventuale massimale.

**Copertura dello storico**
Periodo per cui sono disponibili dati attendibili per tutte le componenti di un indicatore. Può variare tra indicatori dello stesso progetto.

**Rettifica di una segnalazione**
Variazione collegata a una richiesta già comunicata al backoffice. Conserva il riferimento alla richiesta originale, l’importo corretto e la differenza con segno.
