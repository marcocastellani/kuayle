# Quando si considera inviata l’email al backoffice?

Type: grilling
Label: wayfinder:grilling
Status: open

## Question

Una persona autorizzata avvia esplicitamente l’invio da Kuayle. Come si scelgono i destinatari, quali dati identificano commessa e milestone e quale esito consente di segnare la richiesta come inviata? Precisare la distinzione fra accodamento, accettazione da parte del server di posta e conferma di consegna.

Per ogni tentativo servono data, autore ed esito. Se il primo invio non dà conferma e due persone riprovano, come si evita una doppia richiesta? Stabilire come trattare errore, correzione, nuovo invio intenzionale e consultazione dello storico. L’emissione della fattura resta esterna.

Il mittente SMTP attuale può segnalare l’accettazione da parte del server o un errore, anche a esito incerto. Non fornisce prova di consegna o lettura. Vedi [mittente attuale](../../../BE/pkg/mail/mail.go).
