<script>
 import {Button} from './components/ui/button';
 import {ChevronLeft, ChevronRight} from '@lucide/svelte';
 let {variant,change}=$props()
 function cycle(n){change((variant+n+3)%3)}
 function key(e){if(e.target.closest('input,textarea,select,[contenteditable]')||e.metaKey||e.altKey||e.ctrlKey)return
 if(['ArrowRight','ArrowLeft'].includes(e.key)){e.preventDefault();cycle(e.key==='ArrowRight'?1:-1)}}
</script>
<svelte:window onkeydown={key}/>
{#if import.meta.env.DEV || import.meta.env.MODE==='prototype'}
<div class="switcher">
<Button variant="plain" aria-label="Variante precedente" onclick={()=>cycle(-1)}><ChevronLeft size={18}/></Button>
<span>Prototipo · {['A  Portafoglio','B  Progetto','C  Fatturazione'][variant]}</span>
<Button variant="plain" aria-label="Variante successiva" onclick={()=>cycle(1)}><ChevronRight size={18}/></Button>
</div>
{/if}
