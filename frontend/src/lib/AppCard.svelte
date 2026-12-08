<!--
  One card per program: its counts, with the connections folded underneath.
  Explained in docs/explained/AppCard.svelte.md
-->
<script lang="ts">
  // apps.App is the Go App struct from internal/apps, as a TypeScript type.
  import type { apps } from '../../wailsjs/go/models'
  import { buckets, headline } from './buckets'

  // $props is what the parent passes in: <AppCard app={...} />
  let { app }: { app: apps.App } = $props()

  // The rows split by bucket, skipping buckets this app has nothing in.
  let groups = $derived(
    buckets
      .map((b) => ({ ...b, rows: app.rows.filter((r) => r.bucket === b.key) }))
      .filter((g) => g.rows.length > 0)
  )

  // Well-known ports, so a row says what kind of traffic it probably is.
  const portNames: Record<number, string> = {
    53: 'DNS',
    80: 'HTTP',
    443: 'HTTPS',
    5228: 'Google push',
  }

  // Writes one end of a connection as address:port.
  // IPv6 addresses contain colons, so they get [ ] around them.
  function end(address: string, port: number): string {
    return address.includes(':') ? `[${address}]:${port}` : `${address}:${port}`
  }
</script>

<!-- <details> is HTML's built-in fold: clicking <summary> opens and closes it. -->
<details>
  <summary>
    <span class="name">{app.name}</span>
    <span class="counts">· {headline(app)}</span>
    {#if app.closing > 0}
      <span class="closing">{app.closing} of these closing</span>
    {/if}
  </summary>

  <div class="body">
    <p class="pids">{app.pids.length === 1 ? 'PID' : 'PIDs'} {app.pids.join(', ')}</p>

    {#each groups as g (g.key)}
      <h3>{g.rows.length} {g.label}</h3>
      <p class="note">{g.note}</p>
      <div class="table-wrap">
        <table>
          <thead>
            <tr><th>PID</th><th>Your end</th><th>Other end</th><th>State</th></tr>
          </thead>
          <tbody>
            {#each g.rows as r}
              <tr>
                <td>{r.conn.pid}</td>
                <td>{end(r.conn.localAddr, r.conn.localPort)}</td>
                <!-- Remote port 0 means there's no other end to show. -->
                <td>
                  {r.conn.remotePort ? end(r.conn.remoteAddr, r.conn.remotePort) : '—'}
                  {#if portNames[r.conn.remotePort]}· {portNames[r.conn.remotePort]}{/if}
                </td>
                <td>{r.conn.state}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/each}
  </div>
</details>

<style>
  details { border-radius: 10px; background: rgba(255, 255, 255, 0.05); }
  summary { padding: 12px 16px; cursor: pointer; }
  summary:hover { background: rgba(255, 255, 255, 0.04); }
  .name { font-weight: 700; }
  .counts { opacity: 0.85; }
  .closing {
    margin-left: 8px; font-size: 12px; padding: 2px 8px; border-radius: 999px;
    background: rgba(255, 190, 90, 0.18);
  }
  .body { padding: 0 16px 14px; }
  .pids { margin: 0; font-size: 13px; opacity: 0.7; }
  h3 { margin: 14px 0 0; font-size: 14px; color: #43c3ca; }
  .note { margin: 2px 0 6px; font-size: 13px; opacity: 0.75; }
  .table-wrap { overflow-x: auto; }
  table { width: 100%; border-collapse: collapse; font-size: 13px; font-family: Consolas, monospace; }
  th { text-align: left; font-weight: 400; opacity: 0.55; padding: 4px 8px 4px 0; }
  td { padding: 4px 8px 4px 0; border-top: 1px solid rgba(255, 255, 255, 0.06); }
</style>
