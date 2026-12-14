# Quale stato mostra il progetto con più milestone?

Type: grilling
Label: wayfinder:grilling
Status: resolved
Blocked by: 08, 09

## Question

Come si ricava lo stato commerciale del progetto preservando l’avanzamento operativo esistente? Come aggregare le quote «Da fatturare», «In attesa di conferma» dopo l’invio e «Fatturato» dopo la conferma manuale?

Simulare tre milestone del 30%, 40% e 30%. La prima è in attesa di conferma, la seconda è pronta e la terza è futura. Quale stato, quale importo da segnalare e quale storico si vedono prima e dopo il secondo invio? Considerare anche progetti senza milestone, interni e annullati.

## Prerequisiti

- [Che cosa rende una milestone da fatturare?](08-milestone.md)
- [Quando si considera inviata l’email al backoffice?](09-segnalazione.md)

## Answer

### Stato commerciale della commessa

Lo stato commerciale si aggiorna automaticamente e resta indipendente dallo stato operativo. La prima condizione applicabile determina lo stato sintetico. Il riepilogo mantiene visibili anche le quote negli altri stati, nel rispetto dei permessi.

| Priorità | Stato | Condizione |
| --- | --- | --- |
| 1 | Da verificare | Errori di invio, esiti incerti o anomalie di fatturazione |
| 2 | Da fatturare | Almeno una milestone pronta per la segnalazione |
| 3 | In attesa di conferma | Almeno una richiesta inviata senza conferma manuale di fatturazione |
| 4 | Parzialmente fatturato | Una parte è confermata e restano quote future o da pianificare |
| 5 | Fatturato | L’intero importo dovuto è stato confermato manualmente |
| 6 | Pianificato | Sono presenti soltanto milestone future |
| 7 | Da pianificare | Nessuna milestone configurata |

### Riepilogo e storico

Il riepilogo distingue valore commerciale, importi confermati, in attesa di conferma, da fatturare e relativi a milestone future. Mostra la percentuale fatturata quando è determinabile. Per le commesse a corpo si evidenzia anche quanto resta da distribuire tra le milestone.

Su 50.000 € a corpo, la prima richiesta del 30% è stata inviata, la seconda del 40% è pronta e l’ultima del 30% è futura.

| Momento | Stato sintetico | Da fatturare | In attesa di conferma | Fatturato | Future |
| --- | --- | ---: | ---: | ---: | ---: |
| Prima del secondo invio | Da fatturare | 20.000 € | 15.000 € | 0 € | 15.000 € |
| Dopo il secondo invio riuscito | In attesa di conferma | 0 € | 35.000 € | 0 € | 15.000 € |
| Dopo la conferma manuale di entrambe le quote | Parzialmente fatturato | 0 € | 0 € | 35.000 € | 15.000 € |

Prima del secondo invio è consultabile la prima segnalazione. Il secondo invio aggiunge la propria registrazione senza sovrascrivere la prima. La percentuale fatturata resta allo 0% fino alla prima conferma e raggiunge il 70% dopo entrambe. Ogni quota compare una sola volta nel riepilogo.

### Casi particolari e dashboard

I progetti interni non hanno stato di fatturazione. Per le commesse a consumo senza massimale si mostrano gli importi progressivi senza percentuale complessiva. In caso di annullamento si conserva lo storico e si segnalano le partite ancora aperte. La dashboard evidenzia anche le commesse completate con importi residui.

I filtri della dashboard commerciale consentono di individuare tra le commesse accessibili le quote fatturabili oggi, le richieste inviate, gli importi confermati manualmente e le anomalie. Si possono ordinare le richieste in attesa per individuare quelle che attendono conferma da più tempo.
