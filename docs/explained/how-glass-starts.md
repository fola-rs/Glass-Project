# How Glass starts

This follows Glass from the moment you type `wails dev` to the moment the **Ask Go** button shows an answer. Each step names the file involved, so you can open it alongside.

---

## 1. You type `wails dev`

Wails does three jobs before anything appears:

- It reads `wails.json` to learn the project's name and where the frontend lives.
- It looks at the exported methods on your `App` struct and writes JavaScript versions of them into `frontend/wailsjs/`. This is how the page knows `Hello` exists.
- It starts Vite, which builds the Svelte page, and compiles your Go code.

Then it runs your Go program, which starts in `main.go`.

---

## 2. `main.go` opens the window

```go
//go:embed all:frontend/dist
var assets embed.FS
```

The page's built files get packed inside the Go program itself, so the finished `glass.exe` is one file with the page inside it. (During `wails dev`, Vite serves the page live instead, so changes show up straight away.)

```go
app := NewApp()
```

Make one `App`. `NewApp` lives in `app.go` and just returns an empty `App`.

```go
err := wails.Run(&options.App{
    Title:  "glass",
    Width:  1024,
    Height: 768,
    ...
    OnStartup: app.startup,
    Bind: []interface{}{
        app,
    },
})
```

Hand control to Wails. This is the inversion of control from your SE course: from here on, Wails is in charge and calls your code when it needs to. The settings say:

- **Title, Width, Height:** the window's name and size.
- **OnStartup: app.startup:** "when the window opens, call my `startup` method".
- **Bind: app:** "let the page call this `App`'s exported methods". Without this line, `Hello` would be invisible to the page.

`wails.Run` doesn't return until the window closes. If it fails to start, the error is printed.

---

## 3. `app.go` gets its start-up call

Wails calls `startup` once the window exists. It saves the context (Wails' handle on this running app, which you'll need in feature 3 to send live updates) and tries to set up the name finder for feature 4. Until feature 4 is written, that prints "names are not ready yet" in the terminal, which is expected.

---

## 4. The page loads: `index.html` → `main.ts` → `App.svelte`

`frontend/index.html` is almost empty. It has one empty box:

```html
<div id="app"></div>
<script src="./src/main.ts" type="module"></script>
```

and one script to run: `main.ts`.

`frontend/src/main.ts` puts your Svelte page into that box:

```ts
const app = mount(App, {
  target: document.getElementById('app')!,
})
```

In plain English: "find the box called `app` and draw the `App` component inside it". The `!` tells TypeScript "trust me, this box exists".

`App.svelte` is the page you see. Its walkthrough is in [App.svelte.md](App.svelte.md).

---

## 5. You click **Ask Go**

1. The button runs `askGo()` in `App.svelte`.
2. `askGo` calls `Hello()`, the JavaScript copy Wails wrote in step 1.
3. Wails carries the call across to Go and runs `Hello()` in `app.go`.
4. Go reads the computer's name and the time, and returns a `Status`.
5. Wails turns that `Status` into a JavaScript object and hands it back to the page.
6. The page stores it in `status`, and Svelte redraws the card with the answer.

If Go returned an error at step 4, Wails turns it into a JavaScript error instead, and the page shows it in red.
