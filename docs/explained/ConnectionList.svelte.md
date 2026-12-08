# `frontend/src/lib/ConnectionList.svelte` in plain English

The main part of the page. It asks Go for the connections grouped by program and shows one card for each.

---

## The script

```ts
let list = $state<apps.App[]>([])
let error = $state('')
let loading = $state(false)
let updatedAt = $state('')
```

Four reactive values: one entry per app from Go, any error message, whether a refresh is in progress and the time of the last one.

```ts
let total = $derived(list.reduce((sum, a) => sum + a.rows.length, 0))
```

The total number of connections. `reduce` walks the list keeping a running sum, starting at 0. `$derived` means Svelte recalculates it whenever `list` changes.

### What happens when you click Refresh

1. `refresh()` sets `loading` to `true`, so the button greys out.
2. `await Apps()` crosses to Go, which reads Windows' connection table and groups it.
3. The answer is stored in `list`, and Svelte redraws the cards and the total.
4. `finally` sets `loading` back to `false`.

`onMount(refresh)` does the same once when the page opens. Feature 3 will remove the need to click.

---

## The HTML

- A bar with the totals and the Refresh button.
- A folded legend, **What do these mean?**, built from the list in `buckets.ts`.
- One `AppCard` per app:

```svelte
{#each list as app (app.name)}
  <AppCard {app} />
{/each}
```

`(app.name)` is the **key**. It tells Svelte which card is which, so a card you've opened stays open after a refresh. `{app}` is short for `app={app}`.

See [AppCard.svelte.md](AppCard.svelte.md) for what's inside a card.
