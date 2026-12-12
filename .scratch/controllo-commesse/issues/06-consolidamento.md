# A quale progetto si attribuiscono le ore di un sottoalbero?

Type: grilling
Label: wayfinder:grilling
Status: resolved
Blocked by: 03, 04

## Question

In Kuayle una figlia può appartenere a un progetto diverso da quello del padre. Conservare questa possibilità o vincolare la gerarchia? Come riconciliare il consolidato del padre con i totali per progetto e cliente, contando ogni registrazione una volta?

Una figlia passa da A a B dopo 8 h di lavoro. Decidere a chi spettano la stima, le 8 h già registrate e le successive. Verificare anche card senza progetto, cambio di padre, annullamento, eliminazione e ripristino, nel rispetto delle visibilità dei team.

## Prerequisiti

- [Quando si fissa la stima iniziale e come si gestiscono le revisioni?](03-stime.md)
- [Come si registrano e correggono le ore dalla card e dal foglio ore personale?](04-consuntivi.md)

## Answer

### Gerarchia delle card e attribuzione alle commesse

Una figlia può appartenere a una commessa diversa da quella del padre. Alla creazione eredita il progetto del padre salvo diversa indicazione. Il consolidato operativo comprende il lavoro proprio della card e di tutte le discendenti, anche di altri progetti. Sul padre si evidenzia la quota di ore delle altre commesse, rispettando la visibilità dei team e dei progetti.

Per il controllo economico ogni registrazione e il suo costo si contano una volta sola nella commessa di competenza. Il totale del cliente aggrega le sue commesse senza aggiungere di nuovo i consolidati dei padri.

Se il padre ha 10 h proprie e due figlie da 20 e 30 h nella commessa A, più una figlia da 15 h nella commessa B dello stesso cliente, chi ha accesso a tutto il sottoalbero vede 75 h consolidate, di cui 15 h di un’altra commessa. Le due commesse riportano rispettivamente 60 e 15 h, per un totale cliente di 75 h.

### Cambio di commessa di una card

Quando una card con consuntivi cambia commessa, si mostra quante ore sono già registrate e si distingue lo scopo dello spostamento.

- Correzione della commessa errata (caso più frequente). Si può trasferire la card con le ore già registrate e i relativi costi. Questa scelta richiede i permessi di rettifica su tutte le registrazioni coinvolte e il rispetto delle chiusure mensili.
- Prosecuzione su un nuovo pacchetto ore. Il lavoro già attribuito al primo pacchetto conserva ore e costi. Si trasferisce la pianificazione residua e si prosegue sulla stessa card. Con 20 h stimate e 8 h lavorate sulla commessa A, si trasferiscono 12 h di piano alla B. Dopo altre 6 h sulla B, la card mostra 20 h iniziali, 14 h lavorate e 6 h residue. I consuntivi sono 8 h su A e 6 h su B.

### Rettifica delle ore registrate sulla card sbagliata

Con «Sposta ore», dalla card o dal foglio personale si selezionano una o più registrazioni e la card di destinazione accessibile, anche di un’altra commessa. Si può spostare l’intera durata o una parte, conservando persona, data di lavoro e note. Il totale delle ore della persona resta invariato. Si aggiornano consuntivi, costi e marginalità delle commesse interessate. L’operazione è tracciata nella cronologia e rispetta i permessi di rettifica e le chiusure mensili.

### Ripartizione parziale tra pacchetti sulla stessa card

Al cambio di commessa si può trasferire anche solo una parte delle ore già registrate. Kuayle propone di lasciare sul pacchetto di origine le ore coperte dalla disponibilità commerciale e di trasferire l’eccedenza al nuovo pacchetto. La proposta tiene conto delle ore della card già incluse nel saldo di origine, per evitare di sottrarle due volte. Chi effettua lo spostamento può modificare la ripartizione prima di confermarla, nel rispetto dei permessi di rettifica e delle chiusure mensili.

Se altre attività hanno impegnato 95 h di un pacchetto da 100 h e la card ha già 12 h consuntivate, la proposta lascia 5 h sul primo pacchetto e ne trasferisce 7 sul secondo da 50 h. I residui commerciali diventano 0 h e 43 h. La card resta unica con 12 h complessive e conserva commenti, allegati e cronologia. Ogni quota di lavoro e il relativo costo si conteggiano una sola volta.

### Ordine di ripartizione

Kuayle propone di trasferire le ore più recenti in base alla data di svolgimento del lavoro. Chi effettua lo spostamento può scegliere manualmente le registrazioni. Se il passaggio tra pacchetti cade all’interno di una sessione, si divide la durata tra i due pacchetti conservando collaboratore, data, costo orario e note. La somma delle quote coincide con la durata originaria anche nel foglio personale.

Con 5 h disponibili sul primo pacchetto, le 3 h di Mario del 10 giugno restano sul primo. Delle 4 h di Luca dell’11 giugno, 2 h restano sul primo e 2 h passano al secondo. Le 5 h di Mario del 12 giugno passano al secondo. I pacchetti totalizzano 5 e 7 h, Mario 8 h e Luca 4 h. Il totale della card resta 12 h.

### Card senza progetto

Si possono registrare ore anche su una card senza progetto. Le registrazioni compaiono nel foglio personale e concorrono al costo aziendale. La dashboard gestionale le evidenzia come «Ore non attribuite», separatamente dalle commesse cliente e dai progetti interni.

Quando si associa la card a un progetto, Kuayle propone di attribuirgli anche le ore già registrate. Le ore trasferite escono dalle ore non attribuite senza alterare il totale personale o duplicare il costo aziendale. Si applicano i permessi di rettifica e le regole sui mesi chiusi.

### Cambio di padre

Il cambio di padre viene registrato nella cronologia e ricalcola automaticamente le stime e i consuntivi consolidati degli antenati interessati. Il progetto della card, i costi e le attribuzioni economiche restano invariati anche se il nuovo padre appartiene a un’altra commessa. Per cambiare commessa serve un’azione esplicita.

Spostando una figlia con 8 h consuntivate tra due padri dello stesso progetto, il consolidato del primo passa da 30 a 22 h e quello del secondo da 15 a 23 h. Il totale del progetto resta 45 h.

### Annullamento di una card

L’annullamento conserva la stima iniziale, lo storico e i costi sostenuti. Le ore lavorate rimangono nei consuntivi e nei consolidati e sono identificabili nella dashboard come ore su attività annullate. Il lavoro non più necessario esce dalla pianificazione operativa e dalla previsione a completamento. Il budget commerciale resta invariato.

Con 20 h stimate e 8 h lavorate a 50 €/h, il residuo sulla stima iniziale resta 12 h per il confronto storico. L’annullamento libera quelle 12 h dalla pianificazione e porta la stima a finire a 0 h. Restano 8 h consuntivate e 400 € di costo.

### Eliminazione di una card

La sola presenza di una stima non impedisce l’eliminazione. Se sulla card sono registrate ore proprie, Kuayle blocca l’eliminazione e propone di annullare la card oppure di trasferire le registrazioni su un’altra card nel rispetto dei permessi e dei periodi chiusi.

Una milestone già segnalata al backoffice impedisce l’eliminazione della card collegata anche in assenza di ore proprie o dopo il loro trasferimento. In questo caso si può annullare la card conservando lo storico della segnalazione.

### Eliminazione e ripristino del padre

Se il padre non ha ore proprie né milestone già segnalate, le ore delle discendenti non ne impediscono l’eliminazione. Le figlie dirette restano attive. Chi elimina il padre può renderle indipendenti oppure trasferirle sotto un altro padre. Le loro stime, le registrazioni e le attribuzioni economiche restano invariate.

Il ripristino dal cestino ricostituisce i collegamenti originali con le figlie rimaste indipendenti. Le figlie riassegnate a un altro padre mantengono il nuovo collegamento. I consolidati seguono la gerarchia risultante senza duplicare le ore.

Per esempio, un padre con 0 h proprie e tre figlie con 8, 12 e 0 h può essere eliminato senza perdere le 20 h lavorate. Se la figlia da 8 h viene riassegnata, al ripristino il padre consolida 12 h e le altre 8 h restano sotto il nuovo padre.

### Consolidati e team privati

Ogni utente vede il consolidato calcolato sulle sole attività a cui ha accesso, con l’indicazione «Totale relativo alle attività accessibili». La regola vale per stime, consuntivi, residui e, per chi può consultarli, costi e altri indicatori economici. Si applica anche ai totali per progetto e cliente e alle dashboard. Totali, dettagli e filtri devono rispettare gli stessi limiti di visibilità per evitare che si possano ricavare dati riservati per differenza.

Con 5 h proprie del padre e due figlie visibili da 10 e 20 h, il consolidato visibile è 35 h. Chi può vedere anche una terza figlia da 15 h vede 50 h. A chi non può accedere alla terza figlia non si espongono il totale completo né la differenza.
