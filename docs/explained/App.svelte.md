# `App.svelte` in plain English

`frontend/src/App.svelte` is the page you see in the Glass window. A Svelte file has up to three parts, always in this order:

- `<script>`: the logic, written in TypeScript.
- The HTML in the middle: what's on the page.
- `<style>`: how it looks. These styles only affect this file, so they can't break other components.

---

## The script

```ts
import { Hello } from '../wailsjs/go/main/App.js'
```

Bring in `Hello`, the JavaScript copy of your Go method that Wails wrote. The path reads as: the `wailsjs` folder, Go code, the `main` package, the `App` struct. If you rename `Hello` in Go, this line has to change too, after restarting `wails dev`.

```ts
import type { main } from '../wailsjs/go/models'
```

Bring in the TypeScript version of your Go `Status` struct, which Wails also wrote. `import type` means it's only used for checking types and adds nothing to the running page. `main` here is Go's package name, so the struct is called `main.Status`.

```ts
let status = $state<main.Status | null>(null)
let error = $state('')
let asking = $state(false)
```

Three values the page keeps track of.

- `status`: Go's answer. `main.Status | null` means "either a Status or nothing yet", and it starts as nothing.
- `error`: the error message, empty until something goes wrong.
- `asking`: whether a call to Go is in progress.

`$state(...)` is what makes them reactive. Whenever one of them changes, Svelte redraws every part of the page that uses it, so you never update the page by hand.

```ts
async function askGo() {
  asking = true
  error = ''
```

What happens when you click the button. `async` lets the function wait for Go without freezing the page. First, mark that it's asking (which disables the button) and clear any old error.

```ts
  try {
    status = await Hello()
```

Call Go and wait for the answer. `await` pauses this function until Go replies, then puts the `Status` into `status`. Because `status` is reactive, the card appears by itself.

```ts
  } catch (e) {
    error = String(e)
```

If Go returned an error instead of `nil`, Wails turns it into a JavaScript error, and it lands here. Its message goes into `error`, and the red text appears.

```ts
  } finally {
    asking = false
  }
}
```

Whatever happened, stop asking, which turns the button back on. `finally` always runs, the same as in Java.

---

## The HTML

```svelte
<h1>Glass</h1>
<p class="sub">A live window into your laptop's network.</p>
```

The heading and the line under it.

```svelte
<button onclick={askGo} disabled={asking}>
  {asking ? 'Asking Go…' : 'Ask Go'}
</button>
```

The button. Curly braces mean "use a value from the script here".

- `onclick={askGo}`: clicking runs `askGo`.
- `disabled={asking}`: the button is greyed out while waiting, so you can't click it twice.
- The text uses `condition ? a : b`, which means "if asking, show 'Asking Go…', otherwise 'Ask Go'".

```svelte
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
```

Only show the card once there's an answer. `{#if ...}` and `{/if}` wrap the part that's conditional. Inside, `status.message`, `status.computer` and `status.goTime` are the fields from Go, using the names set by the `json` tags in `app.go`. `<dl>`, `<dt>` and `<dd>` are HTML's built-in tags for label-and-value lists.

```svelte
{#if error}
  <p class="error">{error}</p>
{/if}
```

Only show the red message when there's an error.

---

## The style

The `<style>` block centres everything in a column, makes the heading large, gives the button its teal colour, and lays out the card's labels and values as a two-column grid (`grid-template-columns: auto 1fr` means "labels as wide as they need, values take the rest"). The background colour and font come from `frontend/src/style.css`, which applies to the whole window.
