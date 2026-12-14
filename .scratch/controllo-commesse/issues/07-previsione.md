# Come si aggiornano la previsione a finire e il margine?

Type: grilling
Label: wayfinder:grilling
Status: resolved
Blocked by: 01, 05, 06

## Question

Chi aggiorna il lavoro ancora necessario e con quale frequenza? A quale livello lo si stima e come si ricava il costo futuro, evitando di conteggiare due volte le previsioni di padre e figli? Stabilire formule del margine in euro e percentuale, basi di ricavo per i due modelli commerciali e casi di dati assenti o ricavo nullo.

Su 500 h di budget e 380 h lavorate restano 120 h. Se il team prevede altre 160 h, la previsione finale è 540 h, con uno sforamento atteso di 40 h. Quale margine si confronta con il preventivo iniziale? Cosa si mostra quando una card aperta non ha una previsione aggiornata e come si rappresentano i progetti interni?

## Prerequisiti

- [Come si determina il ricavo a corpo e a consumo?](01-modello-commerciale.md)
- [Quale costo orario si applica al lavoro svolto?](05-costo.md)
- [A quale progetto si attribuiscono le ore di un sottoalbero?](06-consolidamento.md)

## Answer

### Calcolo automatico delle ore a finire

Chi può modificare la card aggiorna la stima totale quando cambia la previsione del lavoro. Non serve compilare un altro campo. Kuayle ricalcola la stima a finire a ogni modifica della stima, del consuntivo o dello stato.

- Per una card aperta e stimata si sottrae il consuntivo proprio dalla stima propria aggiornata, con un minimo di 0 h. Il residuo può restare negativo per mostrare lo sforamento.
- Per una card completata o annullata la stima a finire è 0 h.
- Una card aperta senza stima rende la previsione incompleta. Se la stima è esaurita e la card è ancora aperta, Kuayle segnala al responsabile che potrebbe servire una revisione.

| Card | Stima iniziale | Stima aggiornata | Consuntivo | A finire |
| --- | ---: | ---: | ---: | ---: |
| Analisi completata | 80 h | 80 h | 70 h | 0 h |
| Sviluppo | 200 h | 240 h | 180 h | 60 h |
| Integrazione | 120 h | 150 h | 100 h | 50 h |
| Test | 100 h | 80 h | 30 h | 50 h |
| Totale | 500 h | 550 h | 380 h | 160 h |

Con un budget iniziale di 500 h e 380 h lavorate restano 120 h sul budget. Le 160 h a finire portano la previsione a 540 h, ossia 40 h oltre il budget (+8%). Le 10 h risparmiate sull’analisi completata non rappresentano lavoro futuro.

### Lavoro ancora da pianificare

Il PM può indicare a livello di progetto una stima aggiuntiva delle ore di lavoro futuro non ancora comprese nelle stime delle card. La previsione a completamento somma le ore consuntivate, le ore a finire sulle card e questa stima, se presente. La disponibilità da pianificare resta visibile e non si somma automaticamente al lavoro futuro.

Con 500 h di budget e 300 h stimate sulle card, la disponibilità da pianificare è 200 h. Con 100 h lavorate, 200 h a finire sulle card e 150 h aggiuntive stimate dal PM, la previsione è 450 h, ossia 50 h sotto il budget.

### Aggiornamento manuale del lavoro ancora da pianificare

Solo il PM aggiorna manualmente la stima aggiuntiva di progetto. Creare o modificare card aggiorna la previsione complessiva senza modificare né proporre di ridurre questa stima. Quando il lavoro già previsto viene distribuito sulle card, il PM riduce la stima aggiuntiva per evitare un doppio conteggio.

Nell’esempio precedente, 60 h di nuove card portano le ore a finire sulle card da 200 a 260 h. Finché la stima aggiuntiva resta di 150 h, la previsione sale a 510 h. Se il lavoro era già previsto, il PM riduce la stima aggiuntiva a 90 h e la previsione torna a 450 h. Se il lavoro è aggiuntivo, il PM lascia invariate le 150 h.

### Costo del lavoro futuro

Per una card con un solo assegnatario si moltiplicano le ore a finire per il costo orario del suo ruolo professionale. Per le card senza assegnatari e per le ore ancora da pianificare indicate dal PM si usa il costo orario previsionale standard del progetto. Il progetto eredita il valore predefinito del workspace salvo diversa impostazione sul progetto stesso.

Il costo effettivo delle ore consuntivate resta quello del ruolo della persona che ha svolto il lavoro alla data della prestazione, anche se diversa dall’assegnatario.

### Card con più assegnatari

Per stimare il costo del lavoro futuro si moltiplicano le ore a finire della card per la media aritmetica dei costi orari dei ruoli degli assegnatari. Ogni persona ha lo stesso peso e le ore della card si contano una sola volta. Non occorre ripartire manualmente le ore tra le persone.

Con 40 h a finire e tre assegnatari da 30, 45 e 60 €/h, il costo medio è 45 €/h e il costo previsto per terminare la card è 1.800 €.

### Costo previsionale mancante

Per ciascun assegnatario privo di ruolo o di costo orario si usa il costo standard del progetto solo per le ore a finire. La dashboard segnala che la previsione include costi standard sostitutivi. Con due costi noti di 30 e 45 €/h e un terzo sostituito dallo standard di 45 €/h, il costo medio previsto è 40 €/h.

Se per il lavoro futuro occorre il costo standard e manca anche il valore predefinito del workspace, la previsione di costo è incompleta e il margine previsto non è determinabile. Per le ore già lavorate resta valida la [regola sui costi mancanti](05-costo.md). Il costo standard non sostituisce mai un costo effettivo mancante.

### Consolidamento del lavoro futuro

Si calcolano prima le ore a finire sul lavoro proprio di ogni card e il relativo costo previsionale. Poi si sommano le ore e i costi propri del padre e delle discendenti, contando ciascuna card una sola volta. Lo sforamento di una card non riduce la previsione di lavoro delle altre. Per i totali di progetto e le visibilità si applicano le [regole di consolidamento](06-consolidamento.md).

Con stime aggiornate di 10, 20 e 15 h e consuntivi di 4, 22 e 5 h, il residuo consolidato è 45 − 31 = 14 h. Le ore a finire sono 6 + 0 + 10 = 16 h. La previsione a completamento è 31 + 16 = 47 h. Le 2 h di sforamento della prima figlia restano visibili nel residuo.

### Ricavo previsto a consumo

Il ricavo riconosciuto comprende le ore accettate dal cliente e le ore bonus. Per prevedere il ricavo a completamento si aggiungono le ore in attesa di riconoscimento e le ore a finire valorizzate alla tariffa prevista, rispettando l’eventuale massimale commerciale. Si escludono le ore definitivamente respinte. La quota incerta si mostra separatamente dal ricavo già riconosciuto.

Con 100 h di massimale a 100 €/h, 60 h riconosciute e 5 h bonus generano 6.500 € di ricavo riconosciuto. Le 10 h in attesa valgono 1.000 € e le 20 h a finire valgono 2.000 €. Il ricavo previsto è 9.500 €, di cui 3.000 € ancora incerti.

### Decorrenze per il lavoro futuro

Per le ore a finire si applicano la tariffa di vendita a consumo e i costi orari vigenti alla data della previsione. Le variazioni già programmate entrano automaticamente nel calcolo dalla loro decorrenza, senza richiedere al PM di ripartire le ore future sul calendario. Per le ore già lavorate, comprese quelle in attesa di riconoscimento, resta valida la data di svolgimento del lavoro. Per i bonus vale la data di competenza.

Con 100 h a finire interamente valorizzabili e una tariffa che passa da 100 a 120 €/h il 1° gennaio, la quota di ricavo prevista per il lavoro futuro è 10.000 € a dicembre e, a parità di ore residue, 12.000 € dal 1° gennaio.

### Margine e scostamento di costo

Per ogni indicatore di una commessa cliente il margine in euro è il ricavo di riferimento meno il costo corrispondente. Il margine percentuale è il margine in euro diviso per lo stesso ricavo, moltiplicato per 100. Il confronto principale è tra margine previsto a completamento e margine iniziale dell’offerta.

Con 10.000 € di ricavo, costi di 6.000 €, 10.000 € o 12.000 € producono rispettivamente margini di 4.000 € (40%), 0 € (0%) e −2.000 € (−20%). Con ricavo noto di 0 € e costo di 2.000 € il margine è −2.000 € e la percentuale non è definita. Con costo parziale il margine non è determinabile né in euro né in percentuale.

Per i progetti interni ricavo e margine non si applicano. Se è disponibile un budget di costo si mostra lo scostamento in euro e, quando il budget è diverso da zero, in percentuale. Si distinguono sempre zero, dato non determinabile e indicatore non applicabile.

### Affidabilità della previsione

- **Completa** quando tutte le attività aperte hanno una stima utilizzabile e sono disponibili i dati necessari all’indicatore.
- **Parziale** quando ci sono attività aperte senza stima o con stima esaurita. Si mostra il valore calcolabile con le informazioni disponibili, segnalando che potrebbe mancare lavoro futuro. Il PM può consultare le card interessate nel rispetto dei permessi di accesso.
- **Non determinabile** quando mancano dati economici indispensabili. In questo caso non si espone un margine numerico, anche se le ore sono stimabili. Rimangono consultabili i dati disponibili.

Un bug aperto senza stima rende la previsione parziale anche se è esente dall’avviso individuale di stima mancante. Per i progetti interni si valuta la completezza di ore e costi. L’assenza di ricavi è prevista e il margine resta non applicabile.
