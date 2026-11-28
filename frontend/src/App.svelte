<script lang="ts">
  // Hello is your Go method from app.go. Wails writes this JavaScript
  // version of it every time `wails dev` starts.
  import { Hello } from '../wailsjs/go/main/App.js'
  // The Status struct from app.go, turned into a TypeScript type.
  import type { main } from '../wailsjs/go/models'

  // $state makes a variable reactive: when it changes, Svelte redraws
  // every part of the page that uses it.
  let status = $state<main.Status | null>(null)
  let error = $state('')
  let asking = $state(false)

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
      asking = false
    }
  }
</script>

<main>
  <h1>Glass</h1>
  <p class="sub">A live window into your laptop's network.</p>

  <button onclick={askGo} disabled={asking}>
    {asking ? 'Asking Go…' : 'Ask Go'}
  </button>

  {#if status}
    <div class="card">
      <p class="msg">{status.message}</p>
      <dl>
        <dt>Computer</dt>
        <dd>{status.computer}</dd>
        <dt>Time in Go</dt>
        <dd>{status.goTime}</dd>
      </dl>
    </div>
  {/if}

  {#if error}
    <p class="error">{error}</p>
  {/if}
</main>

<style>
  main {
    max-width: 420px;
    margin: 0 auto;
    padding: 18vh 24px 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 16px;
  }

  h1 {
    margin: 0;
    font-size: 56px;
    letter-spacing: -0.02em;
  }

  .sub {
    margin: 0;
    opacity: 0.7;
  }

  button {
    margin-top: 8px;
    padding: 10px 22px;
    border: none;
    border-radius: 8px;
    background: #43c3ca;
    color: #0d1418;
    font: inherit;
    font-weight: 700;
    cursor: pointer;
  }

  button:hover { background: #6fd5da; }
  button:disabled { opacity: 0.6; cursor: wait; }

  .card {
    width: 100%;
    padding: 16px 20px;
    border-radius: 12px;
    background: rgba(255, 255, 255, 0.06);
    text-align: left;
  }

  .msg {
    margin: 0 0 12px;
    font-weight: 700;
  }

  dl {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: 6px 16px;
    margin: 0;
  }

  dt { opacity: 0.6; }
  dd { margin: 0; font-family: Consolas, monospace; }

  .error { color: #ff8a80; }
</style>
