# Changes

Newest first. Each entry lists the files touched, what changed, and why.

---

## 8 Dec 2026 · Apps view, step 3 of 3: a card for each app

### `frontend/src/lib/AppCard.svelte` (new)

- **Added** a card per app: its counts, how many are closing, and the connections folded underneath, grouped by bucket with a one-line note on each.

### `frontend/src/lib/buckets.ts` and `frontend/tests/buckets.test.ts` (new)

- **Added** the bucket labels and notes in one place, with `headline()` and its tests.

### `frontend/src/lib/ConnectionList.svelte`

- **Replaced** the table and checkbox with the cards and a **What do these mean?** legend. It now calls `Apps()`.

Why: the flat table showed every connection but didn't help make sense of them.

### `frontend/package.json`, `.github/workflows/ci.yml`

- **Added** `npm test`, and a CI step that runs it.

### `.gitignore`

- **Added** `*.mmdb`, so MaxMind's database (feature 4) isn't pushed.

---

## 8 Dec 2026 · Automatic checks on every push

### `.github/workflows/ci.yml` (new)

- **Added** a GitHub Actions workflow: checks the page, runs `go vet` and the `apps` and `conns` tests, builds `glass.exe` and saves it as a download.

Why: a broken change shows up as soon as it's pushed.

### `docs/ci.md` (new)

- **Added** a plain-English explanation of the workflow.

---

## 8 Dec 2026 · Apps view, step 2 of 3: one entry per app

### `internal/apps/group.go` (new)

- **Added** `Group()`: one `App` per program name, with its PIDs, a count per bucket, a closing count and its connections, sorted so the order stays the same between refreshes.

Why: this is what each card on the page will show. It groups by name because one program can run several processes.

### `internal/apps/group_test.go` (new)

- **Added** tests for the counts, the PIDs, the ordering and an empty list.

### `app.go`

- **Added** `Apps()`, which the page can call to get the grouped list.

### `frontend/wailsjs/`

- **Regenerated** by `wails generate module`, so the page knows about `Apps()`.

Nothing on screen changes yet.

---

## 8 Dec 2026 · Apps view, step 1 of 3: sort a connection into a bucket

### `internal/apps/bucket.go` (new)

- **Added** `BucketFor()`: puts one connection into `internet`, `laptop`, `network` or `waiting`.

Why: the grouped view counts connections by where the other end is, so that rule comes first, on its own, where it can be tested.

### `internal/apps/bucket_test.go` (new)

- **Added** a table test with made-up addresses, including the edges of the private ranges.

Nothing on screen changes yet.

---

## 8 Dec 2026 · One-key run shortcut in VS Code

### `.vscode/tasks.json` (new)

- **Added** three VS Code tasks: **Glass: run** (`wails dev`), **Glass: build glass.exe** (`wails build`) and **Glass: run tests** (`go test ./internal/...`).
- **Ctrl + Shift + B** runs **Glass: run**. The others are under **Terminal → Run Task…**.

Why: a quicker way to start Glass than typing the command each time. Each task runs from the `glass` folder, so there's no `cd` to get wrong.

No Go or Svelte code changed.

---

## 29 Nov 2026 · Feature 2: list every connection and its program, with a Refresh button

### `go.mod`, `go.sum`

- **Added** `github.com/shirou/gopsutil/v4` (via `go get github.com/shirou/gopsutil/v4`).

Why: gopsutil reads Windows' TCP connection table (the one `netstat -ano` prints) and turns PIDs into program names.

### `internal/conns/conns.go`

- **Wrote** `List()`: reads every TCP connection with `psnet.Connections("tcp")` and copies each into a `Conn`.
- **Added** `appName()`: turns a PID into a program name, caching each answer, and falling back to `"unknown"` instead of failing.
- **Added** comments mapping each `Conn` field to a `netstat -ano` column.

Why: this is feature 2's Go side. `go test ./internal/conns` now passes, and `List()` found the same 157 connections as `netstat -ano`.

### `frontend/src/lib/ConnectionList.svelte`

- **Replaced** the empty starter with the connection table: a count, a "show listening and closing too" checkbox, a **Refresh** button that calls Go's `Connections()`, and columns App, PID, Server, Port and State.
- Loads once on open (`onMount`), and shows the time of the last refresh.

### `frontend/src/App.svelte`

- **Added** `<ConnectionList />` under the header, and moved the "Ask Go" check into a smaller header so the table has room.

### Comments in every source file

- **Added** comments to `main.go`, `app.go`, `internal/names/names.go`, `internal/timing/timing.go`, all three `_test.go` files, `frontend/src/main.ts`, `vite.config.ts` and `svelte.config.js`. No behaviour changed in those files; features 4 and 6 are still unwritten, so their tests still fail on purpose.

### `docs/`

- **Added** `explained/conns.go.md` and `explained/ConnectionList.svelte.md` (based on the drafts in `_later/feature-2/docs/`).

---

## 18 Nov 2026 · Reference docs added

- **Added** `docs/project-map.md`: what Wails is, and a table of every file in the project with who made it and whether to edit it.
- **Added** `docs/go-basics.md`: every kind of Go code block with small examples, Java comparisons and where each appears in Glass.
- **Added** `docs/svelte-basics.md`: the same for Svelte and TypeScript.

No code changed.

---

## 18 Nov 2026 · Feature 1: Glass can call Go from its window

### `app.go`

- **Removed** the template's `Greet` method.
- **Added** a `Status` struct with three fields: `Message`, `Computer` and `GoTime`.
- **Added** a `Hello()` method that returns a `Status` and an error. It reads the computer's name with `os.Hostname()` and the current time with `time.Now()`.
- **Added** `"os"` to the imports, because `Hello` uses `os.Hostname()`.

Why: feature 1 needs proof that the page can call Go. The computer's name and the time down to the millisecond can only come from the Go side, so seeing them on screen proves the bridge works.

> **Fix in the same session:** the first attempt at this edit landed in the wrong place. It cut into the feature 3 comment and left a stray `e)` that stopped the app from building. The whole file was replaced with a clean, compiled version. If you ever see `wails dev` fail with a syntax error near line 44 or 72, this was the cause.

### `frontend/src/App.svelte`

- **Replaced** the whole template page (Wails logo, name box, Greet button).
- **New page:** a "Glass" heading, an **Ask Go** button, a card showing Go's answer, and a red message if Go returns an error.
- Uses Svelte 5's `$state` for the values that change, and `onclick` (Svelte 5 style) instead of `on:click`.

Why: the page now calls `Hello` instead of `Greet`, and starts to look like Glass instead of the Wails demo.

---

## 15 Nov 2026 · Fixing the template so it runs

### `frontend/package.json`

- **Changed** `"vite": "^8.0.13"` to `"vite": "^7.0.0"`.

Why: `npm install` failed with `ERESOLVE`. The Svelte plugin (`@sveltejs/vite-plugin-svelte` 6) only works with Vite 6 or 7, but the template asked for Vite 8. Vite is the tool that builds the Svelte page.

### `frontend/src/main.ts`

- **Changed** `new App({ target: ... })` to `mount(App, { target: ... })`, with `import { mount } from 'svelte'` at the top.

Why: the window was blank. The template's start-up file used Svelte 4's way of starting the page, but the project has Svelte 5 installed, which needs `mount` instead.

---

## 13 Nov 2026 · Skeleton added

Copied from `glass-skeleton.zip` into the Wails project:

- `internal/conns/`: `conns.go` (empty `List` function) and `conns_test.go`. Feature 2.
- `internal/names/`: `names.go` (empty `Find` and `New`) and `names_test.go`. Feature 4.
- `internal/timing/`: `timing.go` (empty `Measure`) and `timing_test.go`. Feature 6.
- `app.go`: replaced the template's version with one that has a numbered TODO for each feature.
- `frontend/src/lib/ConnectionList.svelte`: an empty starter component for feature 2.
- `README.md` and `LEARNING_LOG.md`.

Everything else (`main.go`, `wails.json`, `build/`, the rest of `frontend/`) came from `wails init -n glass -t svelte-ts`.
