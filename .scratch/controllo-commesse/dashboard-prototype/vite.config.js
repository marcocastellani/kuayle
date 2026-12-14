import {svelte} from '@sveltejs/vite-plugin-svelte';
import {resolve} from 'node:path';
export default {plugins:[svelte()],resolve:{alias:{$lib:resolve('src/lib')}},base:'./',build:{target:'es2022'}}
