# Come si determina il ricavo a corpo e a consumo?

Type: grilling
Label: wayfinder:grilling
Status: resolved

## Question

A quale offerta accettata corrisponde ciascuna commessa e come si registrano le variazioni successive? Per il lavoro a corpo conta il valore concordato. Per quello a consumo, quali ore sono valorizzabili, quali tariffe si applicano e come incidono eventuali massimali?

Confrontare 100 h previste, 90 h lavorate e 80 h riconosciute dal cliente in due casi, un’offerta a prezzo fisso di 10.000 € e un accordo a 100 €/h. Stabilire quali importi usare nel controllo di gestione e quali sono ancora incerti. Distinguere il valore dell’offerta, il ricavo usato per il margine e l’importo segnalato al backoffice.

## Answer

### Modello commerciale concordato

Ogni commessa cliente nasce da una sola offerta accettata ed è interamente a corpo oppure interamente a consumo. Se l’offerta comprende entrambi i modelli, si aprono commesse distinte con lo stesso riferimento all’offerta. Ore e margine si calcolano separatamente per ciascuna commessa.

### Ricavo a consumo e ore bonus

Il margine consuntivo considera il ricavo riconosciuto dal cliente e il costo di tutte le ore lavorate. Si possono indicare separatamente come bonus le ore non erogate che il cliente accetta di pagare. Il loro valore rientra una sola volta nel ricavo riconosciuto e aumenta il margine senza modificare il registro ore. Le ore lavorate ancora in attesa di riconoscimento restano distinte dal bonus.

Chi dispone del [permesso di assegnazione dei bonus](11-accessi.md) può assegnare esplicitamente le ore bonus in qualsiasi momento del ciclo di vita della commessa, anche prima della chiusura.

### Effetto del bonus sui residui

Le ore bonus consumano il budget commerciale senza aumentare il consuntivo. Con una stima iniziale e un budget commerciale entrambi di 100 h, 70 h lavorate e riconosciute e 10 h bonus, il residuo sulla stima iniziale è 30 h (100 − 70) e il residuo commerciale è 20 h (100 − 70 − 10).

### Ore in attesa di riconoscimento e ore respinte

Quando esiste un massimale, il residuo commerciale è il budget in ore meno le ore lavorate riconosciute, le ore in attesa di riconoscimento e le ore bonus. Il riconoscimento di ore già in attesa lascia invariato il residuo. Un rifiuto definitivo lo aumenta delle ore respinte, mantenendone il consuntivo e il costo sulla commessa.

Su 100 h di budget, con 70 h lavorate (60 riconosciute e 10 in attesa) e 5 h bonus, restano 25 h disponibili. Se il cliente respinge definitivamente tutte le 10 h in attesa, il residuo commerciale sale a 35 h e il consuntivo resta di 70 h.

### Tariffa di vendita

Ogni commessa a consumo ha una sola tariffa oraria di vendita per ciascuna data, senza differenze per ruolo o persona. Il cambio di tariffa si registra sulla stessa commessa come variazione commerciale, conservando lo storico degli importi orari e delle date di decorrenza. La commessa prosegue senza chiusura o riapertura.

Ogni ora lavorata e riconosciuta genera ricavo alla tariffa vigente il giorno del lavoro, anche se il riconoscimento arriva dopo il cambio. Con un aumento da 100 a 120 €/h dal 1° luglio, 200 h riconosciute per lavoro svolto fino al 30 giugno e 150 h per lavoro svolto da luglio generano 20.000 € + 18.000 € = 38.000 €.

### Commesse a consumo con massimale estendibile

Si registrano tutte le ore lavorate, anche oltre il massimale vigente. Le eccedenze generano subito costo e Kuayle evidenzia lo sforamento. Per includerle nel ricavo servono sia un’estensione approvata dal cliente che le copra sia il riconoscimento delle ore. Si conserva lo storico del budget iniziale e delle singole estensioni.

Con 100 h di massimale e 115 h lavorate, le 15 h eccedenti costano fin da subito. A 100 €/h, se il cliente estende il massimale di 15 h e riconosce tutte le ore eccedenti, il ricavo aumenta di 1.500 €.

### Commesse a consumo senza massimale

Il massimale commerciale è facoltativo. In sua assenza si può indicare una stima interna per il controllo di gestione. Il superamento della stima evidenzia uno scostamento e non richiede un’estensione commerciale. Tutte le ore lavorate riconosciute dal cliente generano ricavo alla tariffa vigente alla data del lavoro.

### Ricavo a corpo a completamento

Il ricavo complessivo è il prezzo concordato per la commessa nell’offerta accettata, aggiornato solo per variazioni commerciali esplicitamente approvate. A parità di costo orario, le ore risparmiate aumentano il margine e quelle eccedenti lo riducono. Il risparmio di ore non richiede l’assegnazione di bonus.

A lavoro completato, con 100 h previste, 90 h lavorate e 80 h riconosciute dal cliente, il ricavo a corpo resta 10.000 €. A 60 €/h il costo è 5.400 € e il margine è 4.600 € (46%).

### Margine a corpo durante i lavori

L’indicatore principale è il margine previsto a completamento. Si confronta con il margine iniziale e si mostra anche il margine disponibile. Tutti e tre sono espressi in euro e in percentuale del rispettivo ricavo, indipendentemente dallo stato di fatturazione e dalle segnalazioni al backoffice.

Con un prezzo di 10.000 € e un costo di 60 €/h, la stima iniziale di 100 h dà un margine iniziale di 4.000 € (40%). Dopo 60 h di lavoro restano disponibili 6.400 € (64%). Con altre 50 h previste, il margine previsto a completamento scende a 3.400 € (34%).

### Variazioni commerciali approvate

Le variazioni a corpo e le estensioni a consumo si registrano sulla stessa commessa. Per ogni variazione si conservano la data di approvazione, il riferimento all’offerta integrativa, la descrizione, la variazione economica positiva o negativa, la variazione del budget ore e la persona che l’ha registrata.

Il controllo di gestione usa i valori aggiornati e mantiene consultabili i valori iniziali e lo storico delle variazioni. Per esempio, un’integrazione di 2.000 € e 15 h su una commessa a corpo da 10.000 € e 100 h porta il prezzo a 12.000 € e il budget a 115 h. Il margine iniziale rimane quello dell’offerta originaria.

### Tariffa delle ore bonus

Il responsabile indica la data di competenza delle ore bonus. Kuayle propone la data corrente e consente di modificarla. Si applica la tariffa vigente alla data di competenza.

Se il 1° luglio la tariffa passa da 100 a 120 €/h, 10 h bonus assegnate in agosto con competenza in giugno generano 1.000 € di ricavo (10 × 100 €).

### Ricavo e avanzamento della fatturazione

Il fatturato comprende solo gli importi con conferma manuale di fatturazione. Gli importi segnalati ancora in attesa di conferma sono separati e già esclusi dalle somme da segnalare. Il ricavo usato per il margine resta indipendente da entrambi i passaggi. Il solo valore dell’offerta o delle ore lavorate non permette di dedurre quanto sia già stato segnalato.

Con 100 h previste, 90 h lavorate di cui 80 riconosciute e 10 in attesa, senza bonus e con costo esemplificativo di 60 €/h, il costo è 5.400 € in entrambi i casi.

| Indicatore | A corpo, lavoro completato | A consumo, 100 €/h |
| --- | ---: | ---: |
| Prezzo fisso o valore preventivato per 100 h | 10.000 € | 10.000 € |
| Ricavo usato per il margine | 10.000 € | 8.000 € |
| Margine | 4.600 € (46%) | 2.600 € (32,5%) |
| Ricavo aggiuntivo incerto per le 10 h in attesa | 0 € | 1.000 € |

Se alla commessa a consumo si aggiungono 5 h bonus a 100 €/h, il ricavo riconosciuto sale a 8.500 €. Con 6.000 € già segnalati, restano 2.500 € di ricavo riconosciuto ancora da segnalare. I 1.000 € in attesa restano separati. Il costo delle 90 h rimane 5.400 € e il margine consuntivo è 3.100 €.
