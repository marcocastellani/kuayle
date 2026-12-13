# Quali decisioni devono consentire le dashboard di progetto e portafoglio?

Type: prototype
Label: wayfinder:prototype
Status: resolved
Blocked by: 02, 07, 10, 11

## Question

Quali indicatori e filtri servono a responsabili, direzione e backoffice per riconoscere scostamenti, margini a rischio e milestone in attesa? Come si passa da cliente e periodo al progetto e alla card che spiegano un totale?

Confrontare una commessa in sforamento, una con fatturazione parziale e un progetto interno. Verificare come distinguere ore del periodo e cumulative, date previste ed effettive, dati mancanti e risultati parziali per visibilità. Le ore di calendario già mostrate negli Insights non misurano il lavoro consuntivato.

## Prerequisiti

- [Quali dati identificano un progetto cliente o interno?](02-anagrafica.md)
- [Come si aggiornano la previsione a finire e il margine?](07-previsione.md)
- [Quale stato mostra il progetto con più milestone?](10-stato-fatturazione.md)
- [Chi può vedere ore, importi e costi e autorizzare gli invii?](11-accessi.md)

## Answer

### Tre viste collegate

- **Portafoglio.** La direzione seleziona cliente e periodo e individua progetti oltre budget, dati parziali e margini in calo. Le ore del mese provengono dal registro ore. Il consuntivo cumulato, il budget e la previsione a completamento restano distinti dal periodo e dalle ore di calendario. Il margine di portafoglio riguarda le commesse cliente.
- **Progetto.** Il PM confronta ore lavorate, lavoro a finire, previsione e budget. Apre una card per riconciliare il totale con i periodi e le figlie. La vista separa date pianificate, effettive, stimate e contrattuali. Per i progetti interni mostra lo scostamento di costo quando calcolabile. Segnala separatamente stime mancanti, costi incompleti e visibilità limitata.
- **Fatturazione.** Il backoffice filtra per cliente e stato, individua le richieste in attesa da più tempo e apre la cronologia della milestone. Le azioni e i collegamenti alle altre viste rispettano i [permessi](11-accessi.md).

### Casi di prova

Gestione stampe mostra 380 h lavorate e 160 h a finire, con 40 h di sforamento previsto sulle 500 h iniziali. Il motore di stampa ha 140 h proprie e 180 h consolidate. Controllo qualità ha 25.200 € confermati su 36.000 € (70%). Laboratorio UX presenta attività visibili con 8 h prive di costo. Il filtro del mese non azzera i cumulati.

Per Gucci l’invio simulato della seconda quota di Gestione stampe porta le richieste in attesa da 15.000 € a 35.000 €. Il fatturato aggregato del cliente resta 25.200 € e passa a 45.200 € solo dopo la conferma manuale dei 20.000 €.

### Prototipo approvato

Branch locale `codex/prototype-dashboard-commesse`, commit `9eb628f4`, file `.scratch/controllo-commesse/dashboard-prototype/Kuayle-Dashboard.html`. Dati dimostrativi in memoria, invii simulati. Il prototipo illustra i percorsi e non verifica le autorizzazioni del backend.
