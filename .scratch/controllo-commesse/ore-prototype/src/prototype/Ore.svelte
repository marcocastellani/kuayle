<script>
// Prototipo isolato, ?variant=A/B/C. Come passare dalla gerarchia alle proprie ore?
import {tick,onMount} from 'svelte'
import {Button as B} from '$lib/components/ui/button'
import {Input} from '$lib/components/ui/input'
import * as T from '$lib/components/ui/table'
import Switcher from '$lib/Switcher.svelte'
import logo from '../../favicon.svg'
import {ChevronLeft,ChevronRight,ChevronDown,CalendarDays,Clock3,Layers,ArrowUpRight,RotateCcw,Plus,Pencil,CornerDownRight,TriangleAlert,Check,Rows3,PanelLeft,UserRound} from '@lucide/svelte'
const cards=[
 ['Gestione stampe',10,0],['Motore di stampa',20,1],['Verifica dei formati',5,2],['Controllo etichette',null,0],['Analisi scarti',12,0],['Riunione di reparto',6,0]]
const projects=['Gucci · Produzione','Gucci · Qualità','Kuayle · Interno']
const groups=[[0,1,2],[3,4],[5]]
const people=['Marco Castellani','Luca Bianchi','Anna Verdi']
const seed=[
 [0,9,90,'Analisi requisiti'],[0,9,105,'Revisione del flusso'],[0,9,45,'Verifica tecnica',1],
 [1,7,210,'Configurazione'],[1,8,240,'Sviluppo'],[1,9,120,'Prova di stampa'],[1,10,150,'Correzioni'],
 [1,7,300,'Layout',1],[1,8,300,'Modelli',2],[2,10,60,'Test su A4'],[3,9,45,'Controllo lotto'],[4,7,120,'Verifica campioni'],[4,10,180,'Audit'],[4,11,90,'Analisi'],[5,7,60,'Pianificazione'],[5,9,60,'Allineamento'],[5,11,90,'Retrospettiva']
]
const initial=()=>seed.map(([c,d,m,n,u=0],id)=>({c,d,m,n,u,id}))
let entries=$state(initial()),next=seed.length
const initialVariant=Math.max(0,['A','B','C'].indexOf(new URLSearchParams(location.search).get('variant')))
let v=$state(initialVariant),view=$state(['card','month','split'][initialVariant]), id=$state(0),day=$state(9),edit=$state(null),duration=$state(''),note=$state(''),message=$state(''),closed=$state([false,false,false]),field=$state(null),inspector=$state()
const date=d=>new Date(2026,11,d,12)
const stamp=(d,options)=>date(d).toLocaleDateString('it-IT',options)
const label=d=>stamp(d,{day:'numeric',month:'short',weekday:'short'})
const week=d=>(date(d).getDay()+6)%7
const fmt=m=>m===null?'—':(m<0?'−':'')+Math.floor(Math.abs(m)/60)+':'+String(Math.abs(m)%60).padStart(2,'0')
const key=c=>'KUA-'+(241+c)
const total=list=>list.reduce((s,e)=>s+e.m,0)
const mine=(c,d)=>entries.filter(e=>e.u===0&&e.c===c&&e.d===d)
const project=c=>groups.findIndex(l=>l.includes(c))
const subtree=c=>c<3?groups[0].slice(c):[c]
const spent=c=>total(entries.filter(e=>e.c===c))
const est=c=>cards[c][1]===null?null:cards[c][1]*60
const left=c=>est(c)===null?null:est(c)-spent(c)
let card=$derived(cards[id]),branch=$derived(subtree(id)),all=$derived(entries.filter(e=>branch.includes(e.c))),estimate=$derived(est(id)===null?null:branch.reduce((t,c)=>t+est(c),0))
let start=$derived(view==='month'?day-date(day).getDate()+1:day-week(day))
let days=$derived(Array.from({length:view==='month'?new Date(date(start).getFullYear(),date(start).getMonth()+1,0).getDate():7},(_,i)=>start+i))
let personal=$derived(entries.filter(e=>!e.u&&days.includes(e.d)))
let sessions=$derived(mine(id,day))
let title=$derived(view==='month'?stamp(day,{month:'long',year:'numeric'}):stamp(start,{day:'numeric',month:'short'})+' – '+stamp(start+6,{day:'numeric',month:'short',year:'numeric'}))
onMount(()=>{goto(view)})
function resetEdit(){edit=null;duration='';note='';message=''}
function pick(c,d,focus=false){
 id=c;day=d;resetEdit()
 if(focus)tick().then(()=>{
 document.querySelector('.chosen')?.scrollIntoView({block:'nearest',inline:'center'})
 inspector?.scrollIntoView({block:'nearest'})
 })
}
function goto(which){
 view=which
 closed[project(id)]=false
 tick().then(()=>{document.querySelector('.chosen')?.scrollIntoView({block:'nearest',inline:'center'});window.scrollTo(0,0)})
}
function change(i){
 v=i;let url=new URL(location.href);url.searchParams.set('variant',['A','B','C'][i]);history.replaceState(null,'',url);goto(['card','month','split'][i])
}
function move(k){
 let d=view==='month'?(k>0?start+days.length:start-1):day+7*k
 pick(id,d);goto(view)
}
function openEdit(e){
 edit=e.id;duration=fmt(e.m);note=e.n;message=''
 tick().then(()=>{field?.focus();field?.select()})
}
function parse(s){
 s=s.toLowerCase().trim().replace(',','.')
 if(/^\d+(\.\d+)?$/.test(s))return Number((Number(s)*60).toFixed(7))
 const parts=s.match(/^(\d+):([0-5]\d)$/)||s.match(/^(\d+)h(?:\s*(\d+)m)?$/)
 if(parts)return +parts[1]*60+Number(parts[2]||0)
 if(/^\d+m$/.test(s))return parseInt(s)
 return NaN
}
function save(e){
 e.preventDefault()
 const m=parse(duration)
 if(!Number.isInteger(m)||m<=0||m>1440){message='Indica minuti interi, ad esempio 1:30 o 45m.';return}
 if(edit===null)entries.push({id:next++,c:id,d:day,m,n:note.trim(),u:0})
 else Object.assign(entries.find(r=>r.id===edit),{m,n:note.trim()})
 resetEdit();message='Salvato · Le mie ore del giorno su questa card '+fmt(total(mine(id,day)))
}
function reset(){entries=initial();closed=[false,false,false];pick(0,9);goto(view)}
</script>
<header><div class="brand"><img src={logo} alt="" width="24"/>Kuayle</div><span class="slash">/</span><span class="crumb">Workspace demo</span>
<nav>
{#each [['card','Card',Layers],['week','Settimana',Rows3],['month','Mese',CalendarDays],['split','Giorno',PanelLeft]] as item}
{@const Icon=item[2]}
<B variant="plain" class={view===item[0]?'nav active':'nav'} onclick={()=>goto(item[0])}><Icon size={16}/>{item[1]}</B>
{/each}
</nav>
<B variant="plain" title="Ripristina dati di esempio" aria-label="Ripristina dati di esempio" onclick={reset}><RotateCcw size={16}/></B><span class="avatar">MC</span></header>
<main>
{#snippet tree()}
<section class="box">
<div class="bar"><h2><Layers size={17}/>Card e sottoattività</h2><small>Valori propri · h:min</small></div>
<T.Root class="tree">
<T.Header><T.Row>{#each ['Attività','Stima','Consuntivo','Residuo'] as h}<T.Head>{h}</T.Head>{/each}</T.Row></T.Header>
<T.Body>
{#each cards as row,c}
{@const rem=left(c)}
<T.Row class={id===c?'current':''}>
<T.Cell><B variant="plain" class="namelink" style={'padding-left:'+row[2]*18+'px'} onclick={()=>pick(c,day)}>{#if row[2]}<CornerDownRight size={14}/>{/if}<span>{row[0]}<small>{key(c)}{c===3?' · Stima mancante':''}</small></span></B></T.Cell>
<T.Cell>{fmt(est(c))}</T.Cell><T.Cell>{fmt(spent(c))}</T.Cell><T.Cell><span class:negative={rem!==null&&rem<0} class:positive={rem>0}>{fmt(rem)}</span></T.Cell>
</T.Row>
{/each}
</T.Body></T.Root>
</section>
{/snippet}
{#snippet metrics()}
<div class="box metrics">
{#each [false,true] as con}
{@const budget=con?estimate:est(id)}
{@const done=con?total(all):spent(id)}
{@const rem=budget===null?null:budget-done}
<div class="metric">
<div><strong>{con?'Consolidato':'Solo questa card'}</strong><small>{con?(branch.length>1?'Inclusi '+(branch.length-1)+' livelli di figlie':'Nessuna figlia'):'Tutti i collaboratori'}</small></div>
{#each [['Stima',budget],['Consuntivo',done],['Residuo',rem]] as item,i}
<div><small>{item[0]}</small><b class:negative={i===2&&rem!==null&&rem<0} class:positive={i===2&&rem>0}>{fmt(item[1])}</b></div>
{/each}
</div>
{/each}
</div>
{/snippet}
{#snippet inspect()}
<aside bind:this={inspector} class="box inspect">
<div class="bar"><h2><Clock3 size={17}/>Le mie ore</h2><strong>{fmt(total(sessions))}</strong></div>
<div class="pad">
<div class="date"><B variant="plain" aria-label="Giorno precedente" onclick={()=>pick(id,day-1)}><ChevronLeft size={16}/></B><b>{label(day)} {date(day).getFullYear()}</b><B variant="plain" aria-label="Giorno successivo" onclick={()=>pick(id,day+1)}><ChevronRight size={16}/></B></div>
<B variant="plain" class="link" onclick={()=>goto('card')}>{key(id)} · {card[0]}<ArrowUpRight size={14}/></B>
{#each sessions as e}
<B variant="plain" class={edit===e.id?'session editing':'session'} onclick={()=>openEdit(e)}><b>{fmt(e.m)}</b><span>{e.n||'Senza nota'}</span><Pencil size={14}/></B>
{:else}<p>Nessuna sessione per questo giorno.</p>{/each}
<form onsubmit={save}>
<h3>{edit===null?'Nuova sessione':'Modifica sessione'}</h3>
<label>Durata<Input variant="plain" bind:ref={field} bind:value={duration} placeholder="1:30, 1,5 o 45m" required/></label>
<label>Nota facoltativa<Input variant="plain" bind:value={note} placeholder="Attività svolta"/></label>
<div class="actions">
{#if edit!==null}<B variant="plain" type="button" onclick={resetEdit}>Annulla</B>{/if}
<B variant="plain" class="primary" type="submit">{#if edit===null}<Plus size={16}/>Registra ore{:else}<Check size={16}/>Salva modifica{/if}</B>
</div>
</form>
{#if message}<p role="status">{message}</p>{/if}
{#if view!=='month'}<B variant="plain" class="link" onclick={()=>goto('month')}><CalendarDays size={15}/>Apri nel foglio mensile<ArrowUpRight size={14}/></B>{/if}
</div></aside>
{/snippet}
{#snippet calendarHead()}
<div class="heading"><div><small>FOGLIO PERSONALE · MARCO CASTELLANI</small><h1>{view==='split'?label(day):title}</h1></div>
<div class="actions"><B variant="plain" class="outline" aria-label="Periodo precedente" onclick={()=>move(-1)}><ChevronLeft size={18}/></B><B variant="plain" class="outline" onclick={()=>{pick(id,9);goto(view)}}>9 dic</B><B variant="plain" class="outline" aria-label="Periodo successivo" onclick={()=>move(1)}><ChevronRight size={18}/></B></div></div>
{/snippet}
{#snippet sheet()}
{@render calendarHead()}
<section class="box gridbox">
<T.Root class={view==="month"?"sheet month":"sheet"}>
<T.Header><T.Row><T.Head>Progetto / Card</T.Head>{#each days as d}<T.Head class={d===day?'marked':week(d)>4?'weekend':''}><small>{stamp(d,{weekday:'short'})}</small>{date(d).getDate()}</T.Head>{/each}<T.Head>Totale</T.Head></T.Row></T.Header>
<T.Body>
{#each groups as group,k}
{@const items=personal.filter(e=>group.includes(e.c))}
<T.Row class="group"><T.Cell><B variant="plain" aria-expanded={!closed[k]} onclick={()=>closed[k]=!closed[k]}>{#if closed[k]}<ChevronRight size={15}/>{:else}<ChevronDown size={15}/>{/if}{projects[k]}</B></T.Cell>
{#each days as d}<T.Cell>{fmt(total(items.filter(e=>e.d===d))||null).replace('—','')}</T.Cell>{/each}<T.Cell>{fmt(total(items))}</T.Cell></T.Row>
{#if !closed[k]}
{#each group as c}
<T.Row><T.Cell><B variant="plain" class="sheetname" onclick={()=>{pick(c,day);goto('card')}}>{cards[c][0]}<ArrowUpRight size={12}/></B></T.Cell>
{#each days as d}
{@const list=mine(c,d)}
<T.Cell class={week(d)>4?'weekend':''}><B aria-label={cards[c][0]+' '+label(d)+' '+fmt(total(list))} variant="plain" class={'cell '+(id===c&&day===d?'chosen':'')+(list.length>1?' multi':'')} onclick={()=>pick(c,d,true)}>{list.length?fmt(total(list)):''}</B></T.Cell>
{/each}<T.Cell>{fmt(total(items.filter(e=>e.c===c)))}</T.Cell></T.Row>
{/each}
{/if}
{/each}
<T.Row class="sum"><T.Cell>Totale personale</T.Cell>{#each days as d}<T.Cell>{fmt(total(personal.filter(e=>e.d===d))||null)}</T.Cell>{/each}<T.Cell>{fmt(total(personal))}</T.Cell></T.Row>
</T.Body></T.Root></section>
<p class="hint"><i></i> Più sessioni nella stessa giornata · Seleziona una cella per aggiungere o correggere le ore.</p>
<div class="sheetdetail">{@render inspect()}</div>
{/snippet}
{#snippet team()}
<section class="box"><div class="bar"><h2><UserRound size={17}/>Ore sulla card</h2><small>Tutte le date</small></div>
{#each entries.filter(e=>e.c===id).sort((a,b)=>b.d-a.d) as e}
<div class="person"><span class={'avatar a'+e.u}>{people[e.u].split(' ').map(n=>n[0]).join('')}</span><div><b>{people[e.u]}</b><small>{label(e.d)} · {e.n||'Senza nota'}</small></div>
{#if !e.u}<B variant="plain" class="link" onclick={()=>{pick(id,e.d,true);openEdit(e)}}>{fmt(e.m)} <Pencil size={13}/></B>{:else}<b>{fmt(e.m)}</b>{/if}</div>
{:else}<p>Nessuna registrazione.</p>{/each}</section>
{/snippet}
{#snippet cardView()}
<div class="heading"><div><small>{projects[project(id)]}  /  {key(id)}</small><h1>{card[0]}</h1></div>
<B variant="plain" class="outline" onclick={()=>goto('week')}><CalendarDays size={16}/>Foglio settimanale</B></div>
<div class="columns"><div class="stack">
{@render metrics()}
{#if branch.includes(1)&&left(1)<0}<B variant="plain" class="alert" onclick={()=>pick(1,day)}><TriangleAlert size={16}/>Motore di stampa supera la stima di {fmt(-left(1))} <ArrowUpRight size={15}/></B>{/if}
{@render tree()}
</div><div class="stack">{@render inspect()}{@render team()}</div></div>
{/snippet}
{#snippet splitView()}
{@render calendarHead()}
<div class="weekstrip box">{#each days as d}
<B variant="plain" class={day===d?'selected':''} onclick={()=>pick(id,d)}><small>{label(d)}</small><b>{fmt(total(personal.filter(e=>e.d===d)))}</b></B>
{/each}</div>
<div class="split">
<section class="box"><div class="bar"><h2>La mia giornata</h2><strong>{fmt(total(personal.filter(e=>e.d===day)))}</strong></div>
{#each cards as row,c}
<B variant="plain" class={'agenda '+(id===c?'editing':'')} onclick={()=>pick(c,day,true)}><span><small>{projects[project(c)]}</small>{row[0]}</span><b>{fmt(total(mine(c,day)))}</b></B>
{/each}</section>
<div class="stack"><div class="bar"><h2>{card[0]}</h2><B variant="plain" class="link" onclick={()=>goto('card')}>Gerarchia <ArrowUpRight size={14}/></B></div>{@render metrics()}{@render team()}</div>
{@render inspect()}</div>
{/snippet}
{#if view==='card'}{@render cardView()}{:else if view==='split'}{@render splitView()}{:else}{@render sheet()}{/if}
<footer>Dati dimostrativi · Le modifiche si azzerano ricaricando la pagina.</footer>
</main>
<Switcher variant={v} {change}/>
