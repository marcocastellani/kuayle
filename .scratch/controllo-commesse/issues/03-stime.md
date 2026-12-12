# Quando si fissa la stima iniziale e come si gestiscono le revisioni?

Type: grilling
Label: wayfinder:grilling
Status: resolved

## Question

Quando deve esistere la stima in ore per una card e per un progetto? Distinguere zero ore intenzionali da stima mancante. Chi può modificare la stima e quale versione alimenta il residuo iniziale?

Una commessa parte da 500 h e le card ne pianificano 460. In seguito si aggiungono 60 h di lavoro. Quali scostamenti vede il responsabile prima e dopo un’eventuale revisione del budget? Come si conserva il confronto con l’offerta iniziale?

## Answer

### Budget iniziale del progetto

Durante la pianificazione il PM può modificare liberamente la stima in ore del progetto. Al primo passaggio in lavorazione la stima è obbligatoria per i progetti interni, le commesse a corpo e quelle a consumo con massimale. Resta facoltativa per le commesse a consumo senza massimale.

Al primo avvio si fissa il budget iniziale come riferimento storico. Le modifiche successive sono revisioni tracciate. La riapertura conserva il budget iniziale originario. Aggiungere o modificare card non aggiorna automaticamente il budget del progetto.

Con 500 h di budget iniziale e 460 h pianificate sulle card restano 40 h da pianificare. Il residuo sulla stima iniziale del progetto si calcola invece sottraendo da 500 h le ore consuntivate.

### Stima delle card e gestione dei bug

Una card ordinaria senza stima può entrare in lavorazione e ricevere registrazioni di ore. Kuayle segnala la stima mancante sulla card e permette al PM di individuare queste attività nella dashboard. Le ore consuntivate contano sempre nei totali e nei costi. Una card di raggruppamento può avere 0 h proprie se tutto il lavoro è sulle discendenti. Una stima mancante indica che il lavoro non è stato stimato.

Le card contrassegnate con l’etichetta `Bug` del workspace sono escluse dalla segnalazione di stima mancante e rientrano negli indicatori sui difetti. La regola segue la stessa etichetta anche se viene rinominata. Un’etichetta omonima di progetto da sola non attiva la regola. Non si introduce una nuova tipologia di card.

Un bug può entrare in lavorazione, ricevere registrazioni di ore ed essere chiuso senza stima. La stima inserita dopo la diagnosi resta distinta da quella iniziale e non viene usata retroattivamente per valutare l’accuratezza del piano iniziale.

Le ore dedicate ai bug concorrono al consuntivo e al costo del progetto anche in assenza di stima. Il controllo di gestione ne evidenzia ore, incidenza sul totale lavorato e costo. Su 380 h lavorate, 65 h di bug incidono per il 17,1% e costano 3.900 € a 60 €/h. Con un budget di 500 h restano 120 h, perché le 65 h sono già comprese nelle 380 h.

### Rimozione dell’etichetta Bug dalla card

Quando si rimuove l’etichetta Bug del workspace, la card torna a essere un’attività ordinaria. Se manca la stima, compare la segnalazione prevista per le attività ordinarie e si possono continuare a registrare ore. Le ore già registrate come bug conservano la classificazione originaria e continuano a concorrere agli indicatori sui difetti. Le ore successive sono classificate come attività ordinaria. Il costo complessivo della card comprende tutte le ore lavorate.

Se dopo 3 h di diagnosi si riconosce una richiesta di nuova funzionalità, si rimuove l’etichetta e si stima il lavoro. Con altre 5 h di sviluppo, il consuntivo della card è 8 h, di cui 3 h su bug e 5 h di attività ordinaria.

### Modifica delle stime delle card

Chiunque abbia il permesso di modificare la card può inserire e aggiornare le stime anche dopo l’avvio del lavoro, senza dover essere assegnatario e senza approvazione del PM. La cronologia della card conserva per ogni modifica autore, data, valore precedente e nuovo valore. La revisione di una card non modifica automaticamente il budget del progetto.

### Residui della card

Per aggiornare la stima totale della card si modifica un solo valore. Kuayle conserva la stima iniziale e calcola automaticamente i residui e lo scostamento. Il confronto non richiede approvazioni o campi aggiuntivi da compilare.

Il dato principale è il residuo sulla stima aggiornata. Se le stime coincidono basta mostrare il residuo una volta. Quando differiscono, restano visibili la stima iniziale, il suo residuo e lo scostamento della stima aggiornata rispetto a quella iniziale.

Con 10 h iniziali, 16 h aggiornate e 12 h consuntivate restano 4 h sulla stima aggiornata. Il residuo iniziale è −2 h e la stima è aumentata di 6 h.

### Acquisizione della stima iniziale della card

Kuayle conserva automaticamente la stima presente al primo passaggio in lavorazione o alla prima registrazione di ore, a seconda di quale evento avviene prima. Se manca, la stima iniziale e il relativo residuo restano assenti. Non si presume una stima di 0 h e non si calcola lo scostamento rispetto a una stima iniziale mancante.

Se dopo 3 h di lavoro si inserisce per la prima volta una stima totale di 8 h, la stima aggiornata è 8 h e il residuo è 5 h. La card resta distinguibile da quelle stimate prima dell’avvio.

### Revisione del budget operativo

Il PM può aggiornare il budget operativo del progetto. La cronologia registra automaticamente autore, data, valore precedente e nuovo valore. Il superamento del budget viene evidenziato e lascia proseguire il lavoro. Una revisione operativa conserva il budget iniziale e lascia invariati l’offerta, il massimale commerciale e il ricavo concordato. Eventuali modifiche commerciali seguono le [regole sulle variazioni approvate](01-modello-commerciale.md).

| Indicatore | Piano iniziale | Aggiunta di 60 h sulle card | Revisione del PM |
| --- | ---: | ---: | ---: |
| Budget iniziale | 500 h | 500 h | 500 h |
| Budget operativo aggiornato | 500 h | 500 h | 560 h |
| Totale delle stime aggiornate delle card | 460 h | 520 h | 520 h |
| Disponibilità da pianificare | 40 h | −20 h | 40 h |

Dopo la revisione le card superano ancora di 20 h il budget iniziale. Il PM ha aumentato il budget operativo di 60 h. Se il team ha già lavorato 380 h, il residuo sul budget iniziale resta 120 h e quello sul budget aggiornato è 180 h. Le 40 h disponibili per la pianificazione misurano invece la parte di budget ancora da assegnare alle attività.
