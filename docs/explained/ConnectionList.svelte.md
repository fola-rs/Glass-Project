# `frontend/src/lib/ConnectionList.svelte` in plain English

Feature 2's table on the page. It asks Go for the connection list and shows one row per connection.

---

## The script

```ts
import { onMount } from 'svelte'
import { Connections } from '../../wailsjs/go/main/App.js'
import type { conns } from '../../wailsjs/go/models'
```

- `onMount` runs a function once, when the component first appears.
- `Connections` is the JavaScript copy of the Go method in `app.go`, which calls `conns.List()`.
- `conns.Conn` is the TypeScript version of the Go `Conn` struct. It's under `conns` because that's the Go package it lives in.

The paths start with `../../` because this file is one folder deeper than `App.svelte` (inside `lib`).

```ts
let list = $state<conns.Conn[]>([])
let error = $state('')
let loading = $state(false)
let showAll = $state(false)
let updatedAt = $state('')
```

Five reactive values: the full list from Go (`conns.Conn[]` means "a list of Conn"), any error message, whether a refresh is in progress, whether the checkbox is ticked, and the time of the last refresh.

```ts
let shown = $derived(
  list
    .filter((c) => showAll || c.state === 'ESTABLISHED')
    .sort((a, b) => a.app.localeCompare(b.app))
)
```

The rows actually shown. `$derived` is like `$state`, except Svelte works it out from other values and recalculates it automatically whenever `list` or `showAll` changes.

- `.filter(...)` keeps only the connections that pass the test. Unless "show all" is ticked, that means only `ESTABLISHED` ones, the connections talking to a server right now.
- `.sort(...)` puts them in alphabetical order by app name.
- `(c) => ...` is a short way to write a small function. `(c) => c.state === 'ESTABLISHED'` means "given a connection `c`, is its state ESTABLISHED?"

```ts
let appCount = $derived(new Set(shown.map((c) => c.app)).size)
```

How many different apps are in the table. `.map(c => c.app)` turns the rows into a list of app names, and a `Set` keeps only one of each, so its `size` is the number of distinct apps.

```ts
const portNames: Record<number, string> = {
  53: 'DNS',
  80: 'HTTP',
  443: 'HTTPS',
  5228: 'Google push',
}
```

A lookup from port number to a readable label. Servers listen on well-known ports, so the port says what kind of traffic it is: 443 is HTTPS, which is most of what you'll see.

```ts
async function refresh() { ... }
onMount(refresh)
```

`refresh` works the same way as `askGo` in `App.svelte`: call Go, put the result in `list`, show an error if Go returns one. On success it also saves the time (`new Date().toLocaleTimeString()`), so you can see the click did something even if nothing changed. `onMount(refresh)` runs it once when the page opens, so the table isn't empty at the start.

### What happens when you click Refresh

1. `onclick={refresh}` runs `refresh()`. `loading` becomes `true`, so the button greys out and says "Refreshing…".
2. `await Connections()` crosses to Go: Wails calls `App.Connections()` in `app.go`, which calls `conns.List()`, which reads Windows' connection table (the same one `netstat -ano` prints).
3. Go's list comes back and is stored in `list`.
4. Because `shown` and `appCount` are `$derived` from `list`, they recalculate, and Svelte redraws the table and the count.
5. `finally` sets `loading` back to `false`, and the button returns.

Feature 3 will remove the need to click: Go will push a new list every second.

---

## The HTML

```svelte
<p class="summary">{shown.length} connections from {appCount} apps</p>
```

The count at the top, updated automatically because both values are reactive.

```svelte
<input type="checkbox" bind:checked={showAll} />
```

`bind:checked` ties the checkbox to `showAll` in both directions: ticking it changes `showAll`, which makes `shown` recalculate, which redraws the table.

```svelte
{#each shown as c (c.localAddr + ':' + c.localPort + '>' + c.remoteAddr + ':' + c.remotePort)}
  <tr> ... </tr>
{:else}
  <tr><td colspan="5">...</td></tr>
{/each}
```

One table row per connection. The part in brackets is the **key**: something unique to each connection (its two addresses and ports), so Svelte can tell rows apart when the list changes. It must really be unique: Svelte stops with an error if two rows share a key. TCP guarantees it, because no two connections can have the same two ends. The `':'` and `'>'` are just separators, so `1.2.3.4` + `5` can't be confused with `1.2.3.45`.

`{:else}` is what to show when `shown` is empty: "Loading…" before the first answer, otherwise "No connections to show."

```svelte
<td class="mono">{c.remotePort ? c.remoteAddr : '—'}</td>
```

`a ? b : c` means "if `a`, then `b`, otherwise `c`". A listening connection has remote port `0` (and a placeholder address `0.0.0.0`), and `0` counts as false, so it shows a dash instead of a meaningless address.

The `PID` column shows `c.pid`, the same number as the last column of `netstat -ano`, so you can match rows between the two.

```svelte
{portNames[c.remotePort] ? ` · ${portNames[c.remotePort]}` : ''}
```

If the port is in the lookup, add its label after it ("443 · HTTPS"); otherwise add nothing. The backticks make a template string, where `${...}` puts a value inside the text.

---

## The style

A bar along the top (count, checkbox, Refresh button), then a table that scrolls by itself if it's taller than 60% of the window, with the header row staying in place while you scroll (`position: sticky`).
