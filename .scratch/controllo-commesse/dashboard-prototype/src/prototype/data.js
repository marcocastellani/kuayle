// Dati fittizi al 13 dicembre 2026. Ore da registro: fino a ottobre, novembre, dicembre.
// Riga: titolo, stima iniziale, tre periodi, a finire, costo medio, padre, bug.
export const projects=[
 {name:'Gestione stampe',client:'Gucci',area:'Produzione',code:'PR-241',pm:'Anna Verdi',budget:500,rev:50000,initial:25000,start:'05 ott',actual:'07 ott',end:'18 dic',due:'22 dic',forecast:'28 dic',
 rows:[['Analisi requisiti',80,70,0,0,0,50],['Motore di stampa',160,40,65,35,60,55],['Verifica dei formati',40,0,20,20,0,45,1],['Integrazione ERP',120,0,65,35,50,50],['Test di accettazione',100,0,10,20,50,40]],
 bills:[['Avvio progetto',15000,1,'10 nov',0],['Consegna sviluppo',20000,0,'10 dic',2],['Collaudo finale',15000,3,'28 dic',4]]},
 {name:'Controllo qualità',client:'Gucci',area:'Qualità',code:'PR-252',pm:'Mario Rossi',budget:300,rev:36000,initial:15000,start:'14 set',actual:'14 set',end:'20 dic',due:'31 dic',forecast:'18 dic',
 rows:[['Analisi campioni',100,80,10,0,0,45],['Tracciamento lotti',100,20,80,0,0,50],['Validazione',100,0,3,47,37,48]],
 bills:[['Analisi',10800,2,'18 ott',0],['Lotti',14400,2,'28 nov',1],['Validazione',10800,3,'18 dic',2]]},
 {name:'Assistenza retail',client:'Aster',area:'Negozi',code:'PR-263',pm:'Luca Bianchi',budget:100,rev:9500,initial:4500,start:'01 nov',actual:'02 nov',end:'31 dic',due:'31 dic',forecast:'30 dic',usage:true,
 rows:[['Assistenza novembre',40,0,40,0,0,45],['Verifica casse',20,0,0,20,0,50],['Aggiornamento negozi',20,0,0,0,20,45],['Anomalia lettore',null,0,0,10,null,45,null,true]],
 bills:[['Novembre',4000,1,'02 dic',0],['Dicembre',2500,0,'12 dic',1]]},
 {name:'Migrazione catalogo',client:'Forma',area:'Digitale',code:'PR-279',pm:'Anna Verdi',budget:240,rev:24000,initial:12000,start:'01 ott',actual:'01 ott',end:'05 dic',due:'12 dic',finish:'09 dic',
 rows:[['Importazione',160,55,80,30,0,50],['Verifica finale',80,0,45,40,0,55]],
 bills:[['Acconto',12000,2,'04 nov',0],['Saldo',12000,4,'09 dic',1]]},
 {name:'Formazione interna',client:'Interno',area:'Academy',code:'IN-024',pm:'Luca Bianchi',budget:180,initial:9000,start:'01 nov',actual:'03 nov',end:'31 gen 2027',forecast:'25 gen 2027',
 rows:[['Materiali didattici',80,0,36,14,30,40],['Workshop',100,0,30,10,60,48]],bills:[]},
 {name:'Laboratorio UX',client:'Interno',area:'Design',code:'IN-032',pm:'Anna Verdi',budget:80,initial:4000,start:'01 dic',actual:'02 dic',end:'22 dic',forecast:'—',limited:true,
 rows:[['Interviste',32,0,0,22,10,48],['Sintesi',24,0,0,8,16,null]],bills:[]}
]
export const states=['Da fatturare','In attesa di conferma','Fatturato','Future','Da verificare']
export const sum=(arr,fn)=>arr.reduce((s,x)=>s+fn(x),0)
export const done=r=>r[2]+r[3]+r[4]
export function stats(p,month){
 const rows=p.rows, h=sum(rows,done), left=sum(rows,r=>r[5]||0), cost=sum(rows,r=>done(r)*r[6]),future=sum(rows,r=>(r[5]||0)*(r[6]??50)),unknown=rows.some(r=>r[6]==null&&done(r)>0),partial=rows.some(r=>r[5]===null),billable=p.rev!=null
 return {h,left,cost,future,period:sum(rows,r=>r[month]),unknown,partial,billable,final:h+left,delta:h+left-p.budget,margin:unknown||!billable?null:p.rev-cost-future}
}
