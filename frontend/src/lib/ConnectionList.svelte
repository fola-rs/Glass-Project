<!--
  Feature 2 · every TCP connection on this laptop and the program that owns it.
  It's the same table as `netstat -ano` in a terminal, with program names added.
  Explained in docs/explained/ConnectionList.svelte.md

  Feature 3 will replace the Refresh button with live updates:
    - import { EventsOn } from '../../wailsjs/runtime/runtime'
    - listen for the "connections" event that your Go goroutine sends
-->
<script lang="ts">
  import { onMount } from 'svelte'
  // Connections is the Go method in app.go, which calls conns.List().
  // Wails writes this JavaScript copy of it every time `wails dev` starts.
  import { Connections } from '../../wailsjs/go/main/App.js'
  // conns.Conn is the Go Conn struct, turned into a TypeScript type.
  import type { conns } from '../../wailsjs/go/models'

  // Reactive values: when one changes, Svelte redraws what uses it.
  let list = $state<conns.Conn[]>([]) // everything Go sent back
  let error = $state('') // Go's error message, if it returned one
  let loading = $state(false) // true while waiting for Go
  let showAll = $state(false) // the checkbox: also show LISTEN, TIME_WAIT...
  let updatedAt = $state('') // time of the last successful refresh

  // $derived recalculates itself whenever list or showAll changes.
  // By default, only show connections talking to a server right now,
  // sorted by app name so each program's connections sit together.
  let shown = $derived(
    list
      .filter((c) => showAll || c.state === 'ESTABLISHED')
      .sort((a, b) => a.app.localeCompare(b.app))
  )
  // How many different programs are in the table (a Set keeps one of each).
  let appCount = $derived(new Set(shown.map((c) => c.app)).size)

  // Well-known server ports, so the table says what kind of traffic it is.
  const portNames: Record<number, string> = {
    53: 'DNS',
    80: 'HTTP',
    443: 'HTTPS',
    5228: 'Google push',
  }

  // Ask Go for a fresh snapshot of the connection table.
  // Same shape as askGo in App.svelte: call Go, store the answer, catch errors.
  async function refresh() {
    loading = true
    error = ''
    try {
      list = await Connections()
      updatedAt = new Date().toLocaleTimeString()
    } catch (e) {
      // A Go error arrives here as a rejected promise.
      error = String(e)
    } finally {
      // Runs whether it worked or not, so the button always comes back.
      loading = false
    }
  }

  // Load the list once when the component first appears,
  // so the table isn't empty before the first click.
  onMount(refresh)
</script>

<section>
  <div class="bar">
    <p class="summary">
      {shown.length} connections from {appCount} apps
      {#if updatedAt}<span class="time">· updated {updatedAt}</span>{/if}
    </p>
    <!-- bind:checked keeps showAll and the checkbox in sync both ways. -->
    <label>
      <input type="checkbox" bind:checked={showAll} />
      Show listening and closing too
    </label>
    <button onclick={refresh} disabled={loading}>
      {loading ? 'Refreshing…' : 'Refresh'}
    </button>
  </div>

  {#if error}
    <p class="error">{error}</p>
  {/if}

  <div class="table-wrap">
    <table>
      <thead>
        <tr><th>App</th><th>PID</th><th>Server</th><th>Port</th><th>State</th></tr>
      </thead>
      <tbody>
        <!--
          One row per connection. The part in brackets is a key: it tells
          Svelte which row is which, so a refresh only redraws rows that changed.
          Both ends' address and port together are unique for each connection.
        -->
        {#each shown as c (c.localAddr + ':' + c.localPort + '>' + c.remoteAddr + ':' + c.remotePort)}
          <tr>
            <td class="app">{c.app}</td>
            <td class="mono">{c.pid}</td>
            <!-- Remote port 0 means a listening socket: no server yet, so show a dash. -->
            <td class="mono">{c.remotePort ? c.remoteAddr : '—'}</td>
            <td class="mono">
              {c.remotePort || '—'}{portNames[c.remotePort] ? ` · ${portNames[c.remotePort]}` : ''}
            </td>
            <td><span class="state">{c.state}</span></td>
          </tr>
        {:else}
          <tr><td colspan="5" class="empty">{loading ? 'Loading…' : 'No connections to show.'}</td></tr>
        {/each}
      </tbody>
    </table>
  </div>
</section>

<style>
  section { width: 100%; display: flex; flex-direction: column; gap: 12px; text-align: left; }
  .bar { display: flex; flex-wrap: wrap; align-items: center; gap: 12px 20px; }
  .summary { margin: 0; font-weight: 700; flex: 1; }
  .time { font-weight: 400; opacity: 0.6; font-size: 13px; }
  label { display: flex; align-items: center; gap: 6px; font-size: 14px; opacity: 0.8; cursor: pointer; }
  button {
    padding: 8px 16px; border: none; border-radius: 8px; background: #43c3ca;
    color: #0d1418; font: inherit; font-weight: 700; cursor: pointer;
  }
  button:hover { background: #6fd5da; }
  button:disabled { opacity: 0.6; cursor: wait; }
  .error { color: #ff8a80; margin: 0; }
  /* The table scrolls inside its box, and the header row stays put (sticky). */
  .table-wrap { max-height: 60vh; overflow: auto; border-radius: 12px; background: rgba(255, 255, 255, 0.04); }
  table { width: 100%; border-collapse: collapse; font-size: 14px; }
  th {
    position: sticky; top: 0; background: #1b2636; text-align: left; padding: 10px 14px;
    font-weight: 600; opacity: 0.7; font-size: 12px; text-transform: uppercase; letter-spacing: 0.05em;
  }
  td { padding: 8px 14px; border-top: 1px solid rgba(255, 255, 255, 0.06); }
  .app { font-weight: 600; }
  .mono { font-family: Consolas, monospace; }
  .state { font-size: 12px; padding: 2px 8px; border-radius: 999px; background: rgba(67, 195, 202, 0.15); }
  .empty { text-align: center; opacity: 0.6; padding: 24px; }
</style>
