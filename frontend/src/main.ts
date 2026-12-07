// main.ts · the page's starting point. index.html loads this file, and it
// draws App.svelte into the empty <div id="app">.
import { mount } from 'svelte'
import './style.css' // styles for the whole window (background, font)
import App from './App.svelte'

// mount is Svelte 5's way to start a component. The ! tells TypeScript
// "trust me, this element exists" (it's in index.html).
const app = mount(App, {
  target: document.getElementById('app')!,
})

export default app