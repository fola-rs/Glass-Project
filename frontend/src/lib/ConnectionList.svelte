<!--
  Every TCP connection on this laptop, grouped into one card per program.
  Explained in docs/explained/ConnectionList.svelte.md

  Feature 3 will replace the Refresh button with live updates:
    - import { EventsOn } from '../../wailsjs/runtime/runtime'
    - listen for an event that your Go goroutine sends
-->
<script lang="ts">
  import { onMount } from 'svelte'
  // Apps is the Go method in app.go: it lists the connections and groups them.
  import { Apps } from '../../wailsjs/go/main/App.js'
  import type { apps } from '../../wailsjs/go/models'
  import AppCard from './AppCard.svelte'
  import { buckets } from './buckets'

  // Reactive values: when one changes, Svelte redraws what uses it.
  let list = $state<apps.App[]>([]) // one entry per program, from Go
  let error = $state('') // Go's error message, if it returned one
  let loading = $state(false) // true while waiting for Go
  let updatedAt = $state('') // time of the last successful refresh

  // Add up every app's rows for the line at the top.
  let total = $derived(list.reduce((sum, a) => sum + a.rows.length, 0))

  // Ask Go for a fresh snapshot.
  async function refresh() {
    loading = true
    error = ''
    try {
      list = await Apps()
      updatedAt = new Date().toLocaleTimeString()
    } catch (e) {
      // A Go error arrives here as a rejected promise.
      error = String(e)
    } finally {
      loading = false
    }
  }

  // Load once when the component first appears.
  onMount(refresh)
</script>

<section>
  <div class="bar">
    <p class="summary">
      {total} connections from {list.length} apps
      {#if updatedAt}<span class="time">· updated {updatedAt}</span>{/if}
    </p>
    <button onclick={refresh} disabled={loading}>
      {loading ? 'Refreshing…' : 'Refresh'}
    </button>
  </div>

  <!-- The legend: what each bucket means and which addresses land in it. -->
  <details class="legend">
    <summary>What do these mean?</summary>
    <dl>
      {#each buckets as b (b.key)}
        <dt>{b.label}</dt>
        <dd>{b.note}<span class="addresses">Looks like: {b.addresses}</span></dd>
      {/each}
      <dt>closing</dt>
      <dd>The connection is being shut down or has just ended. It's already counted in one of the groups above.</dd>
    </dl>
  </details>

  {#if error}
    <p class="error">{error}</p>
  {/if}

  <!--
    One card per app. The key (app.name) tells Svelte which card is which,
    so a card you opened stays open after Refresh.
  -->
  {#each list as app (app.name)}
    <AppCard {app} />
  {:else}
    <p class="empty">{loading ? 'Loading…' : 'No connections to show.'}</p>
  {/each}
</section>

<style>
  section { width: 100%; display: flex; flex-direction: column; gap: 8px; text-align: left; }
  .bar { display: flex; flex-wrap: wrap; align-items: center; gap: 12px 20px; }
  .summary { margin: 0; font-weight: 700; flex: 1; }
  .time { font-weight: 400; opacity: 0.6; font-size: 13px; }
  button {
    padding: 8px 16px; border: none; border-radius: 8px; background: #43c3ca;
    color: #0d1418; font: inherit; font-weight: 700; cursor: pointer;
  }
  button:hover { background: #6fd5da; }
  button:disabled { opacity: 0.6; cursor: wait; }
  .legend { font-size: 14px; margin-bottom: 4px; }
  .legend summary { cursor: pointer; color: #43c3ca; }
  dl { display: grid; grid-template-columns: auto 1fr; gap: 8px 16px; margin: 10px 0 0; }
  dt { font-weight: 700; }
  dd { margin: 0; opacity: 0.85; }
  .addresses { display: block; font-size: 12px; opacity: 0.7; font-family: Consolas, monospace; }
  .error { color: #ff8a80; margin: 0; }
  .empty { text-align: center; opacity: 0.6; padding: 24px; }
</style>
