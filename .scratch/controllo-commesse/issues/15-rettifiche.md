# Come si comunica al backoffice una rettifica dopo la segnalazione?

Type: grilling
Label: wayfinder:grilling
Status: resolved
Blocked by: 04, 09, 10

## Question

Una richiesta a consumo di 10 h a 100 €/h viene rettificata a 8 h. Come rappresentare la differenza di 200 € se la richiesta è in attesa di conferma, ha esito incerto oppure è già stata confermata manualmente? Quali importi e riferimenti conserva la comunicazione correttiva per evitare duplicazioni? L’emissione fiscale rimane esterna.

## Prerequisiti

- [Come si registrano e correggono le ore dalla card e dal foglio ore personale?](04-consuntivi.md)
- [Quando si considera inviata l’email al backoffice?](09-segnalazione.md)
- [Quale stato mostra il progetto con più milestone?](10-stato-fatturazione.md)

## Answer

### Rettifica di una quota già segnalata

Una correzione che cambia l’importo di una richiesta genera una differenza da verificare. La modifica delle ore rispetta le chiusure mensili e i permessi del registro. Il calcolo gestionale si aggiorna con i dati corretti, mentre la richiesta originale, i suoi tentativi e le conferme restano consultabili. Nessuna comunicazione parte automaticamente.

Per 10 h a 100 €/h ridotte a 8 h si espongono 1.000 € originari, 800 € corretti e −200 € di differenza. L’importo corretto sostituisce il precedente nella stessa richiesta. Non si aggiunge una seconda quota di 800 €.

| Situazione | Azione e trattamento degli importi |
| --- | --- |
| In attesa di conferma | Un utente con permesso di invio comunica la rettifica. Fino all’accettazione restano tracciati i 1.000 € inviati e la variazione pendente. Dopo l’invio della correzione sono in attesa 800 €. La conferma manuale deve riferirsi alla versione corretta. |
| Esito incerto | Sospendere ulteriori invii e verificare la ricezione con il backoffice. Se la richiesta è arrivata, inviare la correzione. Se non è arrivata, inviare soltanto la versione corretta. La verifica della ricezione non conferma la fatturazione. |
| Fatturazione già confermata | Restano 1.000 € confermati con una rettifica aperta di −200 €. Solo dopo il riscontro del backoffice un utente autorizzato alla conferma registra l’esito e aggiorna il totale netto a 800 €. Si conserva la conferma originale. Gli adempimenti fiscali restano esterni. |

La comunicazione indica commessa, milestone, periodo, riferimento alla richiesta e alla versione precedente, motivo, ore e importi prima e dopo, differenza con segno ed eventuale riferimento fattura. Ogni tentativo registra autore, data, destinatari ed esito. Una nuova modifica si confronta con l’ultima versione comunicata. Ripetere l’invio della stessa versione non riapplica la differenza.

Finché la discordanza è irrisolta si evidenzia «Da verificare». Nel riepilogo ogni quota compare una sola volta e la differenza è informativa finché non viene recepita. Se la rettifica non cambia quanto richiesto, ad esempio un cambio di ore su una commessa a corpo a prezzo invariato, resta la sola cronologia gestionale.
