# Glass docs

Notes on how Glass is put together and how to read its code.

| File | What it's for |
| --- | --- |
| [project-map.md](project-map.md) | What Wails is, and every file in the project: what it does, who made it, and whether to touch it. |
| [go-basics.md](go-basics.md) | Every kind of Go code block (variables, functions, loops, slices, maps, structs, errors, goroutines…) with Java comparisons. |
| [svelte-basics.md](svelte-basics.md) | The same for the Svelte and TypeScript in `frontend/src`. |
| [ci.md](ci.md) | What GitHub checks and builds on every push, and how to read the result. |
| [CHANGES.md](CHANGES.md) | Every edit made to the project, newest first: which file, what changed, and why. |
| [explained/how-glass-starts.md](explained/how-glass-starts.md) | The journey from typing `wails dev` to clicking a button, file by file. Start here. |
| [explained/app.go.md](explained/app.go.md) | `app.go` in plain English, top to bottom. |
| [explained/App.svelte.md](explained/App.svelte.md) | `frontend/src/App.svelte` in plain English, top to bottom. |
| [explained/conns.go.md](explained/conns.go.md) | `internal/conns/conns.go` in plain English, and how it lines up with `netstat -ano`. |
| [explained/ConnectionList.svelte.md](explained/ConnectionList.svelte.md) | `frontend/src/lib/ConnectionList.svelte` in plain English, including what the Refresh button does step by step. |
| [explained/AppCard.svelte.md](explained/AppCard.svelte.md) | One app's card, and the bucket wording in `buckets.ts`. |

The explanations quote the code first, then say what it does in plain English, so you can read them side by side with the real file open in VS Code.

When a new feature changes a file, its explanation gets updated and a new entry goes at the top of `CHANGES.md`.
