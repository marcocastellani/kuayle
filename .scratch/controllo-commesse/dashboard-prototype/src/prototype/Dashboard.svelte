<script>
// Prototipo separato, dati in memoria. A portafoglio, B progetto, C fatturazione.
import {tick} from 'svelte'
import {Button as B} from '$lib/components/ui/button'
import {Input} from '$lib/components/ui/input'
import * as T from '$lib/components/ui/table'
import Switcher from '$lib/Switcher.svelte'
import {projects as ps,states,sum,stats,done} from './data'
import logo from '../../favicon.svg'
import {ChartNoAxesCombined,Layers,ReceiptText,ArrowRight,ChevronRight,ChevronDown,ChevronLeft,RotateCcw,CalendarDays,TriangleAlert,Clock3,Check,ArrowUpRight,CornerDownRight,Info,Send,History,Search,Eye,CheckCircle2} from '@lucide/svelte'
const eur=n=>n==null?'—':Math.round(n).toLocaleString('it-IT',{useGrouping:'always'})+' €'
const pct=(n,r)=>n==null||!r?'—':(100*n/r).toLocaleString('it-IT',{maximumFractionDigits:1})+'%'
const delta=n=>(n>0?'+':'')+n+' h'
const monthName=['','','','Novembre','Dicembre']
const pages=['Portafoglio','Progetto','Fatturazione']
const fresh=()=>ps.flatMap((p,i)=>p.bills.map(([title,value,state,date,card],j)=>({i,j,title,value,state,date,card,log:[date+' · '+states[state]+(state===4?' · Esito invio incerto':'')]})))
let bills=$state(fresh()),v=$state(Math.max(0,'ABC'.indexOf(new URLSearchParams(location.search).get('variant')||'A'))),client=$state('Tutti'),month=$state(4),idx=$state(0),mode=$state(0),bucket=$state(-1),selected=$state(-1),open=$state(null),message=$state(''),invoice=$state(''),when=$state('2026-12-13'),notes=$state(''),detail=$state(null),oldest=$state(true)
const clients=['Tutti',...new Set(ps.map(p=>p.client))]
let p=$derived(ps[idx]),k=$derived(stats(p,month))
let list=$derived(ps.map((p,i)=>({p,i,...stats(p,month)})).filter(x=>client==='Tutti'||x.p.client===client))
let shown=$derived(list.filter(x=>mode===0||mode===1&&x.delta>0||mode===2&&(x.partial||x.unknown||x.p.limited)||mode===3&&x.billable&&x.margin/x.p.rev<(x.p.rev-x.p.initial)/x.p.rev))
let commercial=$derived(list.filter(x=>x.billable))
let revenue=$derived(sum(commercial,x=>x.p.rev)),margin=$derived(sum(commercial,x=>x.margin))
let visible=$derived(bills.filter(b=>list.some(x=>x.i===b.i)))
let current=$derived(bills.filter(b=>b.i===idx))
const amount=(a,s)=>sum(a.filter(b=>b.state===s),b=>b.value)
const order=[4,0,1,2,3]
const status=a=>{let first=order.find(s=>a.some(b=>b.state===s));return first===2&&a.some(b=>b.state===3)?'Parzialmente fatturato':first===3?'Pianificato':states[first]||'Da pianificare'}
const stamp=s=>Number(s.split(' ')[0])+100*['ott','nov','dic'].indexOf(s.split(' ')[1])
let queue=$derived(visible.filter(b=>bucket===-1||b.state===bucket).sort((a,b)=>(bucket===-1?order.indexOf(a.state)-order.indexOf(b.state):0)||(oldest?1:-1)*(stamp(a.date)-stamp(b.date))))
function switchTo(i){
 v=i;open=null;selected=-1;message='';mode=0;bucket=-1
 if(i===2&&client==='Interno')client='Tutti'
 const u=new URL(location.href);u.searchParams.set('variant','ABC'[i]);history.replaceState(null,'',u);window.scrollTo(0,0)
}
function choose(c){client=c;mode=0;bucket=-1;open=null;message='';idx=Math.max(0,ps.findIndex(x=>c==='Tutti'||x.client===c))}
function project(i,c=-1){idx=i;switchTo(1);selected=c;if(c>=0)tick().then(()=>detail?.scrollIntoView({block:'center'}))}
function reset(){bills=fresh();choose('Tutti');month=4;selected=-1;oldest=true}
function showBill(b){open=open===b?null:b;message='';invoice='';when='2026-12-13';notes=''
 if(open && innerWidth<=820)tick().then(()=>document.querySelector('.billing .stack')?.scrollIntoView({block:'start'}))
}
function changeBill(b,s){
 const label=s===2?'Fatturazione confermata · '+when+(invoice?' · '+invoice:''):s===1?(b.state===4?'Ricezione verificata':'Richiesta inviata'):'Mancata ricezione verificata'
 b.log.push('13 dic · Marco Castellani · '+label+(notes?' · '+notes:''))
 b.state=s;b.date=s===2?new Date(when+'T12:00:00').toLocaleDateString('it-IT',{day:'2-digit',month:'short'}):'13 dic';message=b.title+' · '+label+' (simulazione)';open=null;bucket=-1
}
</script>
<header><div class="brand"><img src={logo} alt="" width="24"/>Kuayle</div><span class="division">/</span><span class="sub">Controllo di gestione</span>
<nav>{#each [ChartNoAxesCombined,Layers,ReceiptText] as Icon,i}
<B variant="plain" class={v===i?'nav active':'nav'} onclick={()=>switchTo(i)}><Icon size={16}/>{pages[i]}</B>{/each}</nav>
<B variant="plain" title="Ripristina esempio" aria-label="Ripristina esempio" onclick={reset}><RotateCcw size={16}/></B><span class="avatar">MC</span></header>
<main>
<div class="eyebrow"><span class="dot"></span>DATI DEMO · 13 DICEMBRE 2026</div>
<div class="between heading"><h1>{v===1?p.name:v===0?'Portafoglio progetti':'Fatturazione'}</h1>
{#if v!==2}<div class="toggle"><CalendarDays size={15}/>{#each [3,4] as n}<B variant="plain" class={n===month?'on':''} onclick={()=>month=n}>{monthName[n]}</B>{/each}</div>{:else}<span class="notice">Simulazione locale · Nessuna email reale</span>{/if}</div>
{#if v!==1}
<div class="filters"><span>Cliente</span>{#each clients.filter(c=>v===0||c!=='Interno') as c}<B variant="plain" class={client===c?'chip on':'chip'} onclick={()=>choose(c)}>{c}</B>{/each}</div>
{:else}
<div class="between meta"><span>{p.code} · {p.client} / {p.area} · PM {p.pm}</span><span class="pill">{p.finish?'Completato':'In lavorazione'} · {p.usage?'A consumo':p.rev?'A corpo':'Interno'}</span></div>
{/if}
{#snippet tile(name,value,description,tone='')}
<div class="tile"><span>{name}</span><b class={tone}>{value}</b><small>{description}</small></div>
{/snippet}
{#snippet progress(x)}
{@const scale=Math.max(x.final,x.p.budget,1)}
<div class="track" title={x.h+' h lavorate · '+x.left+' h a finire · budget '+x.p.budget+' h'}><i style:width={x.h/scale*100+'%'}></i><i style:width={x.left/scale*100+'%'}></i><em style:left={'calc('+x.p.budget/scale*100+'% - 2px)'}></em></div>
{/snippet}
{#snippet badge(s)}
<span class={'pill s'+s}>{states[s]}</span>
{/snippet}
{#snippet portfolio()}
<div class="tiles">
{@render tile('Ore · '+monthName[month],sum(list,x=>x.period)+' h','Registro ore · '+list.length+' progetti')}
{@render tile('Consuntivo cumulato',sum(list,x=>x.h)+' h','Dal primo giorno di lavoro')}
{@render tile('Oltre il budget',list.filter(x=>x.delta>0).length+' su '+list.length,'Scostamento a completamento','bad')}
{#if commercial.length}
{@render tile('Margine previsto',eur(margin),pct(margin,revenue)+' su '+eur(revenue)+(commercial.some(x=>x.partial)?' · Parziale':''),'purple')}
{:else}
{@render tile('Costo sostenuto',eur(sum(list,x=>x.cost)),'Parziale · solo costi disponibili')}
{/if}
</div>
<div class="box">
<div class="between bar"><h2>Progetti <span class="count">{shown.length}</span></h2>
<div class="filters">{#each ['Tutti i progetti','Oltre budget','Dati parziali','Margine in calo'] as t,i}
<B variant="plain" class={mode===i?'mini on':'mini'} onclick={()=>mode=i}>{t}</B>{/each}</div></div>
<T.Root><T.Header><T.Row>{#each ['Progetto',monthName[month]+' · h','Ore / Budget','A finire','Scostamento','Margine previsto','Stato commerciale',''] as t}<T.Head>{t}</T.Head>{/each}</T.Row></T.Header>
<T.Body>
{#each shown as x}
{@const bb=bills.filter(b=>b.i===x.i)}
<T.Row>
<T.Cell><B variant="plain" class="name" onclick={()=>project(x.i)}><span class={'symbol logo'+x.i}>{x.p.client[0]}</span><span>{x.p.name}<small>{x.p.client} · {x.p.code}</small></span></B></T.Cell>
<T.Cell>{x.period}</T.Cell>
<T.Cell><div class="num">{x.h} / {x.p.budget}</div>{@render progress(x)}</T.Cell>
<T.Cell>{x.left} h{#if x.partial}<small>Parziale</small>{/if}</T.Cell>
<T.Cell><b class:bad={x.delta>0}>{delta(x.delta)}</b>{#if x.p.limited}<small>Solo visibili</small>{:else if x.p.finish}<small>Effettivo</small>{/if}</T.Cell>
<T.Cell>{#if x.billable}<b>{pct(x.margin,x.p.rev)}</b><small>{eur(x.margin)}{x.partial?' · Parziale':''}</small>{:else}<small>{x.unknown?'Costo parziale':'Interno'}</small>{/if}</T.Cell>
<T.Cell>{#if x.billable}<span class={'pill s'+order.find(n=>bb.some(b=>b.state===n))}>{status(bb)}</span>{:else}—{/if}</T.Cell>
<T.Cell><B variant="plain" aria-label={'Apri '+x.p.name} onclick={()=>project(x.i)}><ChevronRight size={17}/></B></T.Cell>
</T.Row>
{:else}<T.Row><T.Cell colspan={8}>Nessun progetto corrisponde ai filtri scelti.</T.Cell></T.Row>
{/each}
</T.Body></T.Root>
<div class="legend"><span><i></i>Lavorate</span><span><i></i>A finire</span><span>┃ Budget</span><small>Scostamento = ore previste a completamento − budget</small></div>
</div>
<div class="foot"><Eye size={16}/>Totali delle sole attività accessibili. Il margine include le commesse cliente. Il periodo selezionato riguarda le ore del mese.</div>
{/snippet}
{#snippet projectDetail()}
<div class="filters projects">{#each list as x}<B variant="plain" class={x.i===idx?'chip on':'chip'} onclick={()=>project(x.i)}>{x.p.name}</B>{/each}<B variant="plain" class="link" onclick={()=>switchTo(0)}>Torna al portafoglio <ArrowUpRight size={14}/></B></div>
{#if p.limited||k.unknown||k.partial}<div class="warn"><Info size={16}/>{p.limited?'Solo attività accessibili. ':''}{k.unknown?'Costo parziale · 8 ore prive di costo. Per le 16 ore future di Sintesi si usa lo standard di 50 €/h.':''}{k.partial?'Previsione parziale · Anomalia lettore è un bug aperto senza stima.':''}</div>{/if}
<div class="tiles">
{@render tile('Ore · '+monthName[month],k.period+' h','Registro ore')}
{@render tile('Consuntivo cumulato',k.h+' h',(p.budget-k.h)+' h residue su '+p.budget+' h')}
{@render tile('A completamento',k.final+' h',delta(k.delta)+' sul budget'+(k.partial?' · Parziale':''),k.delta>0?'bad':'purple')}
{#if p.rev}
{@render tile('Margine previsto',eur(k.margin),pct(k.margin,p.rev)+' · Iniziale '+pct(p.rev-p.initial,p.rev)+(k.partial?' · Parziale':''))}
{:else}
{@render tile('Costo previsto',k.unknown?'—':eur(k.cost+k.future),'Budget di costo '+eur(p.initial))}
{/if}
</div>
<div class="layout"><div class="stack">
<section class="box"><div class="between bar"><h2>Card e scostamenti</h2><small>Ore proprie · senza duplicazioni</small></div>
<T.Root><T.Header><T.Row>{#each ['Card','Stima iniz.',monthName[month].slice(0,3),'Totale','A finire','Scost.'] as t}<T.Head>{t}</T.Head>{/each}</T.Row></T.Header>
<T.Body>{#each p.rows as r,i}
{@const diff=done(r)+r[5]-r[1]}
<T.Row class={selected===i?'picked':''}><T.Cell><B variant="plain" class="name" onclick={()=>selected=selected===i?-1:i}>{#if r[7]!=null}<CornerDownRight size={15}/>{/if}<span>{r[0]}<small>{p.code} · {i+1}{r[8]?' · Bug senza stima':r[5]===0?' · Completata':''}</small></span>{#if selected===i}<ChevronDown size={14}/>{:else}<ChevronRight size={14}/>{/if}</B></T.Cell>
<T.Cell>{r[1]??'—'}</T.Cell><T.Cell>{r[month]}</T.Cell><T.Cell>{done(r)}</T.Cell><T.Cell>{r[5]??'—'}</T.Cell><T.Cell><b class:bad={r[1]!=null&&diff>0}>{r[1]==null?'—':delta(diff)}</b></T.Cell></T.Row>
{#if selected===i}
<T.Row><T.Cell colspan={6}><div class="detail" bind:this={detail}><b>{r[0]} · Registro ore</b>
<div class="breakdown">{#each ['Fino a ottobre','Novembre','Dicembre'] as m,j}<span>{m}<b>{r[j+2]} h</b></span>{/each}<span>Costo sostenuto<b>{r[6]===null?'Mancante':eur(done(r)*r[6])}</b></span></div>
{#if p.rows.some(a=>a[7]===i)}<div>Consolidato con le figlie · {done(r)+sum(p.rows.filter(a=>a[7]===i),done)} h lavorate. Il totale del progetto conta ogni card una sola volta.</div>{/if}</div></T.Cell></T.Row>
{/if}
{/each}
<T.Row class="total"><T.Cell>Totale attività visibili</T.Cell><T.Cell>{k.partial?'—':sum(p.rows,r=>r[1])}</T.Cell><T.Cell>{k.period}</T.Cell><T.Cell>{k.h}</T.Cell><T.Cell>{k.left}{k.partial?' (parz.)':''}</T.Cell><T.Cell>{k.partial?'—':delta(k.final-sum(p.rows,r=>r[1]))}</T.Cell></T.Row>
</T.Body></T.Root></section>
<section class="box pad"><h2>Tempi di progetto</h2>
<div class="breakdown">{#each [['Inizio pianificato',p.start],['Inizio effettivo',p.actual],['Fine pianificata',p.end],[p.finish?'Fine effettiva':'Fine stimata',p.finish||p.forecast],['Fine contrattuale',p.due||'—']] as x}<span>{x[0]}<b>{x[1]}</b></span>{/each}</div></section>
</div>
<div class="stack">
<section class="box pad"><h2>{p.rev?'Conto di commessa':'Controllo dei costi'}</h2>
{#each [['Costo iniziale',eur(p.initial)],['Costo sostenuto',eur(k.cost)+(k.unknown?' parziale':'')],['Costo a finire',eur(k.future)],['Costo previsto',k.unknown?'—':eur(k.cost+k.future)]] as x}<div class="pair"><span>{x[0]}</span><b>{x[1]}</b></div>{/each}
{#if p.rev}
{#if p.usage}<div class="pair"><span>Margine consuntivo</span><b>{eur(6500-k.cost)}</b></div><div class="pair"><span>Ricavo riconosciuto</span><b>6.500 €</b></div><div class="pair"><span>Quota incerta</span><b>3.000 €</b></div><small>10 h in attesa e 20 h future a 100 €/h. Le 5 h bonus sono incluse nel riconosciuto.</small>{/if}
<div class="pair"><span>Ricavo previsto</span><b>{eur(p.rev)}</b></div>
{#if !p.usage}<div class="pair"><span>Margine disponibile</span><b>{eur(p.rev-k.cost)}</b></div>{/if}
<div class="pair"><span>Margine iniziale</span><b>{eur(p.rev-p.initial)}</b></div>
<div class="pair purple"><b>Margine previsto</b><b>{eur(k.margin)}</b></div>
{:else}<div class="pair"><span>Scostamento previsto</span><b>{k.unknown?'—':eur(k.cost+k.future-p.initial)+' · '+pct(k.cost+k.future-p.initial,p.initial)}</b></div>{/if}
</section>
{#if p.rev}<section class="box pad"><h2>Fatturazione</h2>
{#each order as n}{#if amount(current,n)}<div class="pair">{@render badge(n)}<b>{eur(amount(current,n))}</b></div>{/if}{/each}
<B variant="plain" class="link" onclick={()=>{client=p.client;switchTo(2);showBill(current.find(b=>b.state===order.find(n=>current.some(a=>a.state===n))))}}>Milestone cliente <ArrowRight size={14}/></B></section>{/if}
</div></div>
{/snippet}
{#snippet billing()}
<div class="lanes">
{#each order as n}
<B variant="plain" class={'lane '+(bucket===n?'laneon':'')} onclick={()=>{bucket=bucket===n?-1:n;open=null;message=''}}>{@render badge(n)}<b>{eur(amount(visible,n))}</b><small>{visible.filter(b=>b.state===n).length} milestone</small></B>
{/each}
</div>
{#if message}<p role="status" class="success">{message}</p>{/if}
<div class="layout billing">
<section class="box"><div class="between bar"><h2>{bucket<0?'Tutte le milestone':states[bucket]} <span class="count">{queue.length}</span></h2>
<div class="filters">{#if bucket>=0}<B variant="plain" class="link" onclick={()=>{bucket=-1;open=null}}>Mostra tutte</B>{/if}<B variant="plain" class="mini" onclick={()=>oldest=!oldest}>{oldest?'Prima le meno recenti':'Prima le più recenti'} <ChevronDown size={13}/></B></div></div>
{#each queue as b}
<B variant="plain" class={'bill '+(b===open?'picked':'')} onclick={()=>showBill(b)}>
<span><b>{b.title}</b><small>{ps[b.i].client} · {ps[b.i].name}</small></span><span>{b.date}<small>{b.state===3?'Prevista':b.state===1?'Inviata':b.state===2?'Fatturata':b.state===4?'Tentativo':'Pronta'}</small></span>
{@render badge(b.state)}<strong>{eur(b.value)}</strong><ChevronRight size={16}/></B>
{:else}<p class="pad">Nessuna milestone in questo stato.</p>{/each}</section>
<div class="stack">
{#if open}
{@const b=open}
{@const job=ps[b.i]}
<section class="box pad">
<div class="between">{@render badge(b.state)}<small>{job.code}</small></div>
<h2 class="billtitle">{b.title}</h2><strong class="big">{eur(b.value)}</strong>
<p>{job.client} · {job.area}<br/>{job.name}<br/>OFF-26-{job.code.slice(3)} · {job.pm}</p>
{#if job.usage}<p>{b.j?'Dicembre · 20 h + 5 h bonus':'Novembre · 40 h'} × 100 €/h</p>{/if}
<B variant="plain" class="link" onclick={()=>project(b.i,b.card)}>Card · {job.rows[b.card][0]}<ArrowUpRight size={14}/></B>
{#if b.state===0}
<p>Destinatario demo<br/>backoffice@example.invalid</p>
<label>Nota facoltativa<Input variant="plain" bind:value={notes}/></label>
<B variant="plain" class="primary" onclick={()=>changeBill(b,1)}><Send size={15}/>Simula invio</B>
{:else if b.state===1}
<form onsubmit={e=>{e.preventDefault();changeBill(b,2)}}>
<label>Data di fatturazione<Input variant="plain" type="date" max="2026-12-13" required bind:value={when}/></label>
<label>Numero fattura facoltativo<Input variant="plain" bind:value={invoice}/></label>
<label>Note facoltative<Input variant="plain" bind:value={notes}/></label>
<B variant="plain" type="submit" class="primary"><Check size={16}/>Conferma fatturazione</B></form>
{:else if b.state===4}
<p class="warn">Esito incerto. Verifica la ricezione con il backoffice prima di riprovare.</p>
<B variant="plain" class="primary" onclick={()=>changeBill(b,1)}>Ricezione verificata</B>
<B variant="plain" class="link" onclick={()=>changeBill(b,0)}>Conferma mancata ricezione</B>
{:else if b.state===3}<p>La richiesta sarà disponibile al completamento della card.</p>
{:else}<p>Fatturazione confermata manualmente.</p>{/if}
</section>
<section class="box pad"><h2><History size={16}/>Cronologia</h2>{#each b.log as l}<p>{l}</p>{/each}</section>
{:else}
<section class="box pad"><h2>Richieste in attesa</h2><p>Seleziona una milestone per verificare la richiesta o registrare la conferma.</p>
{#each visible.filter(b=>b.state===1).sort((a,b)=>stamp(a.date)-stamp(b.date)) as b}
<B variant="plain" class="pair full" onclick={()=>{bucket=1;showBill(b)}}><span>{ps[b.i].client} · {b.title}<small>Inviata il {b.date}</small></span><b>{eur(b.value)}</b></B>
{:else}<small>Nessuna richiesta in attesa.</small>{/each}</section>
<section class="box pad"><h2>Fatturato per cliente</h2>{#each [...new Set(visible.map(b=>ps[b.i].client))] as c}<div class="pair"><span>{c}</span><b>{eur(amount(visible.filter(b=>ps[b.i].client===c),2))}</b></div>{/each}</section>
{/if}</div></div>
{/snippet}
{#if v===0}{@render portfolio()}{:else if v===1}{@render projectDetail()}{:else}{@render billing()}{/if}
<footer>Dati dimostrativi · Le modifiche restano in memoria fino al ricaricamento.</footer>
</main>
<Switcher variant={v} change={switchTo}/>
