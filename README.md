# Glass

Stage 1 skeleton: features 1–6 (Glass Frosted).
The full journey, with what each feature needs and the hints, is on the Glass Roadmap page.

## Setting it up (once)

- In VS Code, open the terminal with **Terminal → New Terminal**. It should show `PS C:\Work\Glass>`.
- Create the Wails app:
  ```
  wails init -n glass -t svelte-ts
  ```
- Go into the new folder and start it once to check it works:
  ```
  cd glass
  wails dev
  ```
- A window opens. Close it, then press **Ctrl + C** in the terminal.
- Unzip `glass-skeleton.zip`. Open the `glass-skeleton` folder inside it and copy **everything in it** into `C:\Work\Glass\glass`.
- When Windows asks about `app.go`, choose **Replace the file in the destination**.
- In VS Code, go to **File → Open Folder…** and choose `C:\Work\Glass\glass`.
- Open `go.mod`. The first line should say `module glass`. If it says something else, change the three `"glass/internal/..."` lines near the top of `app.go` to start with that name instead.
- Open a new terminal and start the app again:
  ```
  wails dev
  ```
  The window should look the same as before. Leave it running while you work: it reloads when you save.

## Running the tests

- In a second terminal (click **+** in the terminal panel), run:
  ```
  go test ./internal/...
  ```
- They fail at the start on purpose. Each package passing means that feature's Go side works.
- To test one package and see each test by name:
  ```
  go test -v ./internal/names
  ```

## Features in this skeleton

Each feature needs the ones before it.

| # | Glass can now… | Where to work |
| --- | --- | --- |
| 1 | Call Go from its window | `app.go` (Greet), `frontend/src/App.svelte` |
| 2 | List every connection and its program | `internal/conns`, `frontend/src/lib/ConnectionList.svelte` |
| 3 | Update that list by itself every second | `startup` in `app.go`, `ConnectionList.svelte` |
| 4 | Name each server and its country | `internal/names`, `Edges` in `app.go` |
| 5 | Draw the live map | a new `frontend/src/lib/Map.svelte` |
| 6 | Time a request phase by phase | `internal/timing`, `Measure` in `app.go` |

Search the project for `TODO(feature 2)` and so on to find each one's work.

Features 7 onwards (the mini S3) live in their own project, and get their own skeleton when you reach them.

## Using AI on this project

- Give each feature 30 minutes with its Learn link and hints before asking an AI anything.
- Ask for explanations and reviews, not code: "here's my Find, what breaks it? Don't rewrite it."
- If AI-written code ends up here, type it yourself and explain it in `LEARNING_LOG.md`.
- After each stage, delete one function you wrote and rewrite it with the Wi-Fi off.
