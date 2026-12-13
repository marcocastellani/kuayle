# Chi può vedere ore, importi e costi e autorizzare gli invii?

Type: grilling
Label: wayfinder:grilling
Status: resolved
Blocked by: 04, 05, 09

## Question

Quali letture e modifiche spettano a membro, responsabile, direzione, backoffice e ospite? Distinguere ore aggregate, dettaglio nominativo, costi individuali, margine, dati cliente, modifiche del budget e segnalazione commerciale.

Oggi anche un ospite può avere accesso agli indicatori generali. Come impedire che il dato economico di un singolo o le ore di un team privato si ricavino da filtri e differenze fra totali? Specificare le stesse garanzie per scheda, API, dashboard ed eventuali esportazioni.

## Prerequisiti

- [Come si registrano e correggono le ore dalla card e dal foglio ore personale?](04-consuntivi.md)
- [Quale costo orario si applica al lavoro svolto?](05-costo.md)
- [Quando si considera inviata l’email al backoffice?](09-segnalazione.md)

## Answer

### Profili e ambito

La matrice descrive i permessi di base. «Modifica» comprende la lettura, «Sì» abilita l’operazione indicata e «—» indica che il profilo non concede il permesso. Il PM e il responsabile commerciale operano sulle rispettive commesse. Per tutti i profili, compresa la direzione, restano validi i limiti del workspace, dei team privati e delle risorse accessibili.

| Dato o operazione | Membro | PM | Commerciale | Backoffice | Direzione |
| --- | --- | --- | --- | --- | --- |
| Stime, residui e consuntivi della card | Sì | Sì | Sì | Sì | Sì |
| Lettura delle registrazioni nominative e delle note sulla card | Sì | Sì | Sì | Sì | Sì |
| Budget operativo del progetto | Lettura | Modifica | Lettura | Lettura | Modifica |
| Anagrafica clienti | Lettura | Lettura | Modifica | Modifica | Modifica |
| Offerte e documenti commerciali | — | Lettura | Modifica | Modifica | Modifica |
| Tariffe di vendita | — | Lettura | Modifica | Lettura | Modifica |
| Costi aggregati della commessa | — | Lettura | Lettura | — | Lettura |
| Margini e previsioni economiche | — | Lettura | Lettura | — | Lettura |
| Costi orari per ruolo | — | — | — | — | Lettura |
| Assegnazione delle ore bonus | — | Modifica | Modifica | — | Modifica |
| Gestione delle milestone | — | Modifica | Modifica | Lettura | Modifica |
| Richiesta di fatturazione | — | Sì | Sì | Sì | Sì |
| Conferma manuale della fatturazione | — | — | — | Sì | Sì |
| Dashboard economica globale | — | — | — | — | Lettura |

Per aggiornare le stime occorre poter modificare la card. La lettura delle registrazioni sulla card non apre il foglio personale di un collega. I diritti di invio e conferma consentono di consultare i dati necessari alla richiesta, senza concedere accesso ai costi del personale.

### Permessi indipendenti e cumulabili

- **Gestione foglio ore** consente di consultare i fogli personali, correggere le ore altrui e gestire le chiusure e riaperture secondo le [regole del registro ore](04-consuntivi.md).
- **Gestione costi del personale** consente di amministrare ruoli professionali, assegnazioni, costi e decorrenze secondo le [regole sui costi](05-costo.md).
- **Gestione commerciale** consente di gestire offerte, tariffe di vendita e variazioni contrattuali.
- **Gestione fatturazione** distingue il permesso di inviare una richiesta da quello di confermare manualmente la fatturazione. Sono assegnabili separatamente.

Essere amministratore tecnico non conferisce automaticamente diritti economici. Le modifiche economiche e delle autorizzazioni restano nella cronologia.

### Ospiti e protezione degli aggregati

L’accesso agli indicatori generali non abilita il controllo di gestione. Gli ospiti esterni non accedono a consuntivi, fogli ore, informazioni economiche, anagrafiche clienti, documenti commerciali e dashboard gestionali.

Il backend applica le stesse autorizzazioni a schede, API, dashboard ed esportazioni. Si calcolano totali e dettagli sulle sole attività accessibili, anche dopo aver applicato i filtri. Se un importo protetto si può ricavare da un totale, da un filtro o dalla differenza tra valori consultabili, si omettono anche i dati derivati che lo rivelerebbero.

Per esempio, se il PM conosce ore e ricavo di una commessa con un solo collaboratore, il costo esatto e il margine potrebbero rivelare il costo orario riservato. In quel caso si proteggono sia il costo sia il margine, anche percentuale. Se un team privato è escluso, nessun totale complessivo deve permettere di ricostruirne le ore per sottrazione.
