<!--
  App.svelte · the whole page you see in the Glass window.
  main.ts draws this component into index.html's empty <div id="app">.
  Explained in docs/explained/App.svelte.md
-->
<script lang="ts">
  // Hello is your Go method from app.go. Wails writes this JavaScript
  // version of it every time `wails dev` starts.
  import { Hello } from '../wailsjs/go/main/App.js'
  // The Status struct from app.go, turned into a TypeScript type.
  import type { main } from '../wailsjs/go/models'
  // Feature 2: the connection table (with its own Refresh button).
  import ConnectionList from './lib/ConnectionList.svelte'

  // $state makes a variable reactive: when it changes, Svelte redraws
  // every part of the page that uses it.
  let status = $state<main.Status | null>(null) // Go's answer, or null before the first click
  let error = $state('') // Go's error message, if any
  let asking = $state(false) // true while waiting, so the button can't be double-clicked

  // Feature 1: call Go's Hello() and show what comes back.
  async function askGo() {
    asking = true
    error = ''
    try {
      // Calls Go and waits for the answer. Go's Status arrives as an object.
      status = await Hello()
    } catch (e) {
      // If Go returns an error instead, it lands here.
      error = String(e)
    } finally {
      // Runs either way, so the button is always re-enabled.
      asking = false
    }
  }
</script>

<main>
  <!-- Top bar: the title on the left, feature 1's "Ask Go" check on the right. -->
  <header>
    <div>
      <h1>Glass</h1>
      <p class="sub">A live window into your laptop's network.</p>
    </div>

    <div class="hello">
      <button onclick={askGo} disabled={asking}>
        {asking ? 'Asking Go…' : 'Ask Go'}
      </button>
      {#if status}
        <p class="hello-answer">
          {status.message} · {status.computer} · {status.goTime}
        </p>
      {/if}
      {#if error}
        <p class="error">{error}</p>
      {/if}
    </div>
  </header>

  <!-- Feature 2: every connection and the program that owns it. -->
  <ConnectionList />
</main>

<style>
  /* Styles here only apply to this component, not to ConnectionList. */
  main {
    max-width: 960px;
    margin: 0 auto;
    padding: 32px 24px;
    display: flex;
    flex-direction: column;
    gap: 24px;
    text-align: left;
  }

  header {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: flex-end;
    gap: 16px;
  }

  h1 {
    margin: 0;
    font-size: 44px;
    letter-spacing: -0.02em;
  }

  .sub {
    margin: 0;
    opacity: 0.7;
  }

  .hello {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 6px;
  }

  /* An outlined button, so the main teal Refresh button stands out more. */
  button {
    padding: 8px 16px;
    border: 1px solid #43c3ca;
    border-radius: 8px;
    background: transparent;
    color: #43c3ca;
    font: inherit;
    font-weight: 700;
    cursor: pointer;
  }

  button:disabled { opacity: 0.6; cursor: wait; }

  .hello-answer {
    margin: 0;
    font-size: 13px;
    font-family: Consolas, monospace;
    opacity: 0.8;
  }

  .error { margin: 0; color: #ff8a80; }
</style>
