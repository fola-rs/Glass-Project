# Project map

What every file in Glass is for, who made it, and whether you should touch it.

---

## The short version

Glass has three parts. Almost everything else in the folder is Wails' machinery, which you can leave alone.

```
glass/
├── main.go                  Wails · opens the window. Leave alone.
├── app.go                   YOU · the bridge: Go methods the page can call
├── internal/                YOU · your Go code that does the real work
│   ├── conns/                  feature 2: reads the connection table
│   ├── names/                  feature 4: server names and countries
│   └── timing/                 feature 6: times a request
├── frontend/
│   └── src/                 YOU · the page you see
│       ├── App.svelte          the whole page
│       └── lib/ConnectionList.svelte   the list of app cards
└── docs/                    these notes

Everything else (build/, wailsjs/, node_modules/, dist/, go.sum,
package.json, *.config.*, tsconfig*) is Wails or a tool's set-up. Ignore it.
```

How the three parts talk:

```
  You click a button in the page (frontend/src)
        │
        │  Wails carries the call across
        ▼
  app.go method  ──calls──▶  internal/ package  ──asks──▶  Windows
        │
        │  Wails carries the answer back
        ▼
  The page redraws with the answer
```

The rest of this page goes through every file in detail.

---

## First, what is Wails?

Wails is a **framework** for building desktop apps where the logic is written in Go and the window shows a web page. It does four jobs for you:

- **Opens the window** and shows your page inside it, using WebView2, the browser engine built into Windows.
- **Builds the bridge** so the page can call your Go methods as if they were JavaScript functions.
- **Sends events** from Go to the page, which is how live updates will work in feature 3.
- **Packages** everything into a single `glass.exe` when you run `wails build`.

It counts as a framework, not a library, because it's in charge: `wails.Run(...)` in `main.go` starts everything, and Wails calls your code (`startup`, `Hello`) when it needs it.

Wails itself isn't stored in this folder. It's a Go library that Go downloaded into its own cache (`go.mod` lists it as `github.com/wailsapp/wails/v2`), plus the `wails` command you installed.

---

## How to read the tables

| Label | Meaning |
| --- | --- |
| **You** | Your code. You write and change it. |
| **Skeleton** | Starter code from the skeleton, with gaps for you to fill in. |
| **Wails** | Set up once by `wails init`. Leave it alone unless a step tells you otherwise. |
| **Generated** | Rewritten automatically. Never edit it: your changes would be overwritten. |

---

## The outer folders

```
C:\Work\Glass            ← just a container folder
├── glass                ← the actual project (open this one in VS Code)
└── glass-skeleton       ← leftover copy of the zip; safe to delete
```

---

## The project root: `glass/`

| File or folder | Made by | What it does |
| --- | --- | --- |
| `main.go` | Wails | The program's starting point. Creates the `App`, opens the window and tells Wails which methods the page may call. Explained in [how-glass-starts.md](explained/how-glass-starts.md). |
| `app.go` | Skeleton, You | The bridge between Go and the page. Every capitalised method on `App` can be called from Svelte. Explained in [app.go.md](explained/app.go.md). |
| `internal/` | Skeleton | Your Go packages, one folder per job. `internal` is a special Go folder name: code in it can only be imported by this project. |
| `go.mod` | Wails | The project's name (`glass`), the Go version, and the libraries it depends on. Go updates it when you `go get` a library. |
| `go.sum` | Generated | Fingerprints of every library version, so Go can check nothing was tampered with. |
| `wails.json` | Wails | Wails' settings: the app name, the output file name, and which `npm` commands build the page. |
| `README.md` | Skeleton | Setup steps and the feature 1–6 table. |
| `LEARNING_LOG.md` | You | Your notes, one entry per feature. |
| `docs/` | You | These explanations and the change log. |
| `.gitignore` | Wails | Tells Git which folders not to track (`build/bin`, `node_modules`, `frontend/dist`), because they can be rebuilt. |

---

## `internal/`: your Go packages

Each folder is one package. A package is Go's unit of code: one folder, one name, and its capitalised names are usable from other packages.

| File | Made by | What it does |
| --- | --- | --- |
| `conns/conns.go` | Skeleton | Feature 2. `List()` will return every connection and the program that owns it. |
| `conns/conns_test.go` | Skeleton | Tests for `List`. Run with `go test ./internal/conns`. |
| `names/names.go` | Skeleton | Feature 4. `Find()` will turn a server's address into a name and country. |
| `names/names_test.go` | Skeleton | Tests for `Find`, using fake lookups so they work offline. |
| `timing/timing.go` | Skeleton | Feature 6. `Measure()` will time one request phase by phase. |
| `timing/timing_test.go` | Skeleton | Tests for `Measure`, using a tiny HTTPS server on your laptop. |

Any file ending in `_test.go` is only used by `go test`. It's left out of the real app.

---

## `frontend/`: the page

### Files you work in

| File | Made by | What it does |
| --- | --- | --- |
| `src/App.svelte` | You | The page you see in the window. Explained in [App.svelte.md](explained/App.svelte.md). |
| `src/lib/ConnectionList.svelte` | Skeleton | The list of app cards, with Refresh and the legend. `AppCard.svelte` and `buckets.ts` sit beside it. `lib` is the usual place for smaller components. |
| `src/style.css` | Wails | Styles for the whole window: background colour, font and so on. |

### Files Wails set up once

| File | What it does |
| --- | --- |
| `index.html` | The near-empty page the window loads. It has one empty `<div id="app">` and loads `main.ts`. |
| `src/main.ts` | Draws `App.svelte` into that empty `<div>`. We changed it once to Svelte 5's `mount` (see [CHANGES.md](CHANGES.md)). |
| `src/vite-env.d.ts` | Tells TypeScript about Vite's extra features, such as importing images. |
| `src/assets/fonts/` | The Nunito font the page uses, and its licence (`OFL.txt`). |
| `src/assets/images/logo-universal.png` | The Wails logo from the template. No longer used; safe to delete. |
| `package.json` | The page's settings for npm: the libraries it needs (Svelte, Vite, TypeScript) and the commands `dev` and `build`. |
| `vite.config.ts` | Settings for Vite, the tool that turns your Svelte files into a page the browser can run. |
| `svelte.config.js` | Settings for Svelte itself, mainly so it understands TypeScript. |
| `tsconfig.json`, `tsconfig.node.json` | Settings for TypeScript's type checking. |
| `README.md` | The template's notes on the frontend. |
| `.vscode/extensions.json` | Suggests the Svelte extension when you open the folder in VS Code. |

### Generated files: never edit

| File or folder | What it does |
| --- | --- |
| `wailsjs/go/main/App.js` | JavaScript versions of your Go methods (`Hello`, `Connections`, …). Rewritten every time `wails dev` starts. |
| `wailsjs/go/main/App.d.ts` | The TypeScript types for those methods, so VS Code knows what each one takes and returns. |
| `wailsjs/go/models.ts` | TypeScript versions of your Go structs (`Status`, `Conn`, `Edge`, …). |
| `wailsjs/runtime/` | JavaScript access to Wails' own features, such as `EventsOn` for feature 3. |
| `node_modules/` | Every JavaScript library npm downloaded (39 of them). Rebuilt by `npm install`. |
| `dist/` | The built version of your page, which `wails build` packs into `glass.exe`. Rebuilt by `npm run build`. |
| `package-lock.json` | The exact version of every library npm installed, so the install is the same every time. |
| `package.json.md5` | Wails' fingerprint of `package.json`. If `package.json` changes, Wails knows to rerun `npm install`. |

---

## `build/`: packaging the app

All made by Wails. You only need these when you want a finished `glass.exe` or a custom icon.

| File or folder | What it does |
| --- | --- |
| `appicon.png` | The app's icon. Replace it to change Glass's icon. |
| `bin/` | Where `wails build` puts the finished `glass.exe`. Generated. |
| `windows/icon.ico` | The Windows version of the icon, made from `appicon.png`. |
| `windows/info.json` | Details Windows shows in the file's Properties (name, version, company). |
| `windows/wails.exe.manifest` | Tells Windows how to run the app, for example how to handle screen scaling. |
| `windows/installer/` | Scripts for making a Windows installer with NSIS. Optional. |
| `darwin/` | The same settings for macOS ("Darwin" is the core of macOS). Unused on Windows. |
| `README.md` | Wails' notes on the build folder. |
