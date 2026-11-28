# Svelte and TypeScript basics

The kinds of code block you'll meet in the `frontend/src` files, with where each shows up in Glass. Go's equivalents are in [go-basics.md](go-basics.md).

---

## How a `.svelte` file is laid out

```svelte
<script lang="ts">
  // 1. logic, in TypeScript
</script>

<!-- 2. what's on the page: HTML plus Svelte's extras -->

<style>
  /* 3. how it looks; only affects this file */
</style>
```

Each `.svelte` file is a **component**: a reusable piece of page. `App.svelte` is the whole page; `ConnectionList.svelte` will be one piece of it.

---

## TypeScript in the script

TypeScript is JavaScript with types written after names, like Go:

```ts
let name: string = 'Glass'
let count: number = 3
let status: main.Status | null = null   // either a Status or null
```

`|` means "or". `number` covers all numbers, whole or decimal.

**Imports** bring in code from other files:

```ts
import { Hello } from '../wailsjs/go/main/App.js'   // a function
import type { main } from '../wailsjs/go/models'    // types only
import ConnectionList from './lib/ConnectionList.svelte'  // a component
```

**Functions:**

```ts
function add(a: number, b: number): number {
  return a + b
}
```

---

## Reactive state: `$state`

```ts
let asking = $state(false)
```

A variable wrapped in `$state` is watched by Svelte. When you change it (`asking = true`), Svelte redraws every part of the page that uses it. You never update the page by hand.

**In Glass:** `status`, `error` and `asking` in `App.svelte`.

---

## Calling Go: `async` and `await`

Calls to Go take a moment, so they return a **promise**: a value that arrives later.

```ts
async function askGo() {
  try {
    status = await Hello()   // wait for Go's answer
  } catch (e) {
    error = String(e)        // Go returned an error
  } finally {
    asking = false           // always runs
  }
}
```

- `async` marks a function that waits for things.
- `await` pauses that function until the answer arrives, without freezing the page.
- A Go `error` turns into a JavaScript exception, so `try`/`catch` handles it, the same as in Java.

---

## Showing values: `{ }`

In the HTML part, curly braces mean "put a value from the script here":

```svelte
<p>{status.message}</p>
<button disabled={asking}>…</button>
```

---

## Events: `onclick`

```svelte
<button onclick={askGo}>Ask Go</button>
```

Clicking runs `askGo`. Other events work the same way: `oninput`, `onkeydown` and so on.

You may see `on:click` in older Svelte examples online. That's the Svelte 4 spelling; Glass uses Svelte 5, which writes `onclick`.

---

## Showing something only sometimes: `{#if}`

```svelte
{#if error}
  <p class="error">{error}</p>
{:else}
  <p>All good</p>
{/if}
```

**In Glass:** the answer card and the red error message in `App.svelte`.

---

## Repeating something for every item: `{#each}`

Svelte's loop, for drawing one row per item in a list. You'll need this in feature 2:

```svelte
{#each connections as c (c.localPort)}
  <li>{c.app}: {c.remoteAddr}</li>
{/each}
```

The part in brackets, `(c.localPort)`, is a **key**: something unique per item, so Svelte can tell rows apart when the list changes.

---

## Using one component inside another

```svelte
<script lang="ts">
  import ConnectionList from './lib/ConnectionList.svelte'
</script>

<ConnectionList />
```

Import it, then use it like an HTML tag.

**In Glass:** this is how `ConnectionList` will appear on the page in feature 2.

---

## Listening for events from Go

From feature 3, Go will push updates instead of waiting to be asked:

```ts
import { EventsOn } from '../../wailsjs/runtime/runtime'

EventsOn('connections', (list) => {
  connections = list
})
```

In plain English: "whenever Go sends a `connections` event, put what it sent into `connections`". Because `connections` is `$state`, the page redraws itself.
