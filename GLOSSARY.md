# Kuayle

Termini per la gestione delle commesse e la consuntivazione delle ore.

## Language

**Cliente**
Organizzazione per cui si svolge il lavoro di una **commessa**. Lo stesso cliente può avere più commesse anche in progetti diversi.

**Offerta accettata**
Documento commerciale accettato da un **cliente** da cui possono nascere più **commesse**, anche nello stesso **progetto**.

**Progetto**
Ambito di lavoro che può comprendere più **commesse** di clienti diversi e ne aggrega i risultati economici e le ore.

**Commessa**
Unità di lavoro di un solo **progetto**, identificata da un codice e una descrizione, con stato, date e budget in ore propri. Una commessa commerciale riguarda un solo **cliente** e ha condizioni economiche a corpo o a consumo e fatturazione proprie.
_Evitare_ "accordo commerciale" e "progetto" come sinonimi di commessa.

**Commessa interna**
Commessa predefinita di un progetto interno, senza cliente né fatturazione.

**Commessa corrente della card**
La **commessa** associata alla card in un dato momento. Una card può avere al massimo una commessa corrente. Può essere chiusa anche se la card è aperta. Solo nello stato attivo riceve automaticamente le nuove ore registrate sulla card.

**Card senza commessa**
Card in attesa di assegnazione, sulla quale non si possono registrare ore. Una card ancora collegata a una commessa chiusa conserva invece la propria commessa corrente.

**Consuntivazione per commessa**
Attribuzione delle ore lavorate a una specifica **commessa** per seguirne i consumi e la marginalità.

**Lavoro residuo della card**
Parte del lavoro stimato ancora da svolgere. Al cambio di commessa segue la card e resta distinta dalle ore già consuntivate.

**Budget ore della commessa**
Quantità facoltativa di ore prevista per la commessa. Il budget originario è il primo valore stabilito, quello aggiornato incorpora le variazioni successive.

**Ore disponibili per nuove attività**
Differenza tra budget aggiornato della commessa e somma delle ore consuntivate e del lavoro residuo pianificato. Un valore negativo indica uno sforamento previsto.

**Budget operativo del progetto**
Ore pianificate per l’intero progetto, comprese le attività senza copertura commerciale. È indipendente dalla somma dei budget delle commesse.

**Codice commessa**
Identificativo univoco della **commessa** nel workspace, assegnato manualmente o generato automaticamente. Può coincidere con il codice usato nel gestionale esterno.
