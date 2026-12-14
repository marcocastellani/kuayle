# Quando si considera inviata l’email al backoffice?

Type: grilling
Label: wayfinder:grilling
Status: resolved

## Question

Una persona autorizzata avvia esplicitamente l’invio da Kuayle. Come si scelgono i destinatari, quali dati identificano commessa e milestone e quale esito consente di segnare la richiesta come inviata? Precisare la distinzione fra accodamento, accettazione da parte del server di posta e conferma di consegna.

Per ogni tentativo servono data, autore ed esito. Se il primo invio non dà conferma e due persone riprovano, come si evita una doppia richiesta? Stabilire come trattare errore, correzione, nuovo invio intenzionale e consultazione dello storico. L’emissione della fattura resta esterna.

Il mittente SMTP attuale può segnalare l’accettazione da parte del server o un errore, anche a esito incerto. Non fornisce prova di consegna o lettura. Vedi [mittente attuale](../../../BE/pkg/mail/mail.go).

## Answer

### Invio e conferma della fatturazione

All’invio della richiesta al backoffice la milestone passa da «Da fatturare» a «In attesa di conferma». Solo la conferma manuale dell’avvenuta fatturazione la porta a «Fatturato». Nessun esito tecnico dell’email, inclusa la consegna o la lettura, equivale alla conferma della fatturazione. L’emissione resta esterna a Kuayle.

La quota in attesa è già stata segnalata e non va richiesta di nuovo. Per una richiesta di 15.000 € appena inviata si hanno 15.000 € in attesa e 0 € fatturati. Con la conferma manuale si passa a 0 € in attesa e 15.000 € fatturati, senza un secondo invio.

### Richiesta al backoffice

Una persona autorizzata seleziona «Richiedi fatturazione» sulla milestone, controlla l’anteprima e avvia esplicitamente l’invio. Il destinatario principale è l’indirizzo del backoffice configurato per il workspace. Si possono aggiungere destinatari in copia e note.

Il messaggio identifica cliente, divisione se presente, commessa, offerta, eventuale ordine cliente, milestone, importo e responsabile e include il collegamento alla commessa. Per il consumo riporta anche periodo di competenza, ore riconosciute, bonus e tariffe applicate.

### Esito tecnico e prevenzione dei duplicati

L’accodamento indica «Invio in corso». L’accettazione del messaggio da parte del server di posta per il backoffice vale come invio e porta la milestone a «In attesa di conferma». Non prova la consegna né la lettura.

- Un errore certo prima dell’accettazione permette di correggere i dati e riprovare. La quota resta da segnalare.
- Se non si può stabilire se il server abbia accettato il messaggio, il tentativo è «Da verificare». Nessun reinvio automatico. Una persona autorizzata verifica con il backoffice e può registrare la ricezione, portando la milestone a «In attesa di conferma», oppure confermare esplicitamente un nuovo tentativo.
- Per la stessa richiesta può partire un solo tentativo alla volta, anche se due persone riprovano insieme. Il secondo utente vede il tentativo in corso o il suo esito. Un reinvio intenzionale richiede conferma e resta collegato alla richiesta iniziale, senza conteggiare due volte l’importo. Le rettifiche successive all’invio sono comunicazioni correttive collegate all’originale.

Gli utenti autorizzati possono consultare sulla milestone lo storico dei tentativi, con data e ora, autore, destinatari, contenuto ed esito di ciascuno.

### Conferma manuale

Sulla milestone «In attesa di conferma» una persona autorizzata usa «Conferma fatturazione» e indica la data di fatturazione obbligatoria. Numero fattura e note sono facoltativi. Kuayle registra automaticamente l’autore e la data della conferma, distinti dalla data di fatturazione. La dashboard separa le quote da fatturare, in attesa di conferma e fatturate.
