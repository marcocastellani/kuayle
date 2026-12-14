# Come si passa dalla card al foglio ore personale?

Type: prototype
Label: wayfinder:prototype
Status: resolved
Blocked by: 06, 11

## Question

Come distinguere in pochi secondi stima, consuntivo e residuo della card dai valori del sottoalbero e dalle proprie registrazioni personali? Come si passa dalla card alla cella del giorno nel foglio settimanale o mensile e si ritrova la stessa registrazione?

Provare un padre con una figlia in sforamento e una nipote ancora in budget, una foglia senza stima e una card con più collaboratori. Si riesce a capire dove intervenire senza sommare di nuovo i totali? Verificare che una correzione si rifletta in entrambe le viste.

Per la vista mensile prendere come riferimento il [foglio ore di Tempo per Jira](https://help.tempo.io/timesheets/latest/overview-of-the-timesheet). Verificare che dalla cella giornaliera si riconoscano e si correggano più sessioni della stessa persona sulla stessa card.

## Prerequisiti

- [A quale progetto si attribuiscono le ore di un sottoalbero?](06-consolidamento.md)
- [Chi può vedere ore, importi e costi e autorizzare gli invii?](11-accessi.md)

## Answer

### Dati del foglio personale

Nelle viste settimanale e mensile si mostrano le registrazioni e i totali personali. Stima, consuntivo complessivo e residuo, sia propri della card sia consolidati, restano nella vista della card. Dalla cella si accede alle singole sessioni e alla card corrispondente.

### Percorso verificato nel prototipo

Il riferimento per il foglio è la variante B aggiornata. Dalla card si apre il foglio sulla cella della stessa attività e dello stesso giorno. La griglia raggruppa le card per progetto. Una cella può contenere più sessioni, modificabili singolarmente. La vista card distingue il lavoro proprio dal consolidato e dalle registrazioni personali. Una stima mancante è indicata con un trattino, uno sforamento con un residuo negativo.

Nella prova del 9 dicembre, correggere la prima sessione da 1 h 30 a 1 h 45 porta il totale personale da 3 h 15 a 3 h 30 sia nella settimana sia nel mese. Con i 45 minuti del collega il consuntivo proprio della card sale a 4 h 15 e il consolidato a 27 h 15. Il residuo consolidato scende a 7 h 45.

Prototipo isolato sul branch locale `codex/prototype-ore-commesse`, commit `9ee50035`, file `.scratch/controllo-commesse/ore-prototype/Kuayle-Ore.html`. Le tre varianti usano dati dimostrativi in memoria.
