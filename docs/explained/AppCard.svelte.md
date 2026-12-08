# `frontend/src/lib/AppCard.svelte` in plain English

One card on the page, for one program. `ConnectionList.svelte` makes one of these for each entry Go sends back.

## Where the data comes from

1. `conns.List()` reads every connection.
2. `apps.Group()` (in `internal/apps`) puts them into one entry per program and counts the four buckets.
3. `App.Apps()` in `app.go` hands that to the page.
4. The card only displays it. It doesn't decide any buckets itself.

## The script

```ts
let { app }: { app: apps.App } = $props()
```

`$props` is how a component receives values from whoever uses it. Here it gets one `app`.

```ts
let groups = $derived(
  buckets
    .map((b) => ({ ...b, rows: app.rows.filter((r) => r.bucket === b.key) }))
    .filter((g) => g.rows.length > 0)
)
```

For each of the four buckets, collect this app's rows in it, then drop the empty ones. `...b` copies the bucket's label and note into the new object.

## The HTML

`<details>` and `<summary>` are plain HTML for something that folds. The summary line is always visible: the name, the counts from `headline()` and how many are closing. Everything else shows when you click.

Inside, each bucket gets a heading, its one-line note and a table of its connections.

## `buckets.ts`

The labels and notes for the four buckets, used by both the card and the "What do these mean?" legend. `frontend/tests/buckets.test.ts` checks `headline()`. Run it with `npm test` in the `frontend` folder.
