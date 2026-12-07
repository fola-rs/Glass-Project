import {defineConfig} from 'vite'
import {svelte} from '@sveltejs/vite-plugin-svelte'

// Vite turns the Svelte and TypeScript in src/ into a plain web page.
// `wails dev` runs it with live reload; `wails build` puts its output in dist/.
// The svelte() plugin is what teaches Vite to read .svelte files.
// https://vitejs.dev/config/
export default defineConfig({
  plugins: [svelte()]
})
