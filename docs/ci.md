# CI/CD in Glass

**CI** (continuous integration) means every push is checked automatically.
**CD** (continuous delivery) means every push also produces something you can run.

You set it up once. The file is `.github/workflows/ci.yml`, and GitHub runs it by itself on every push.

## What happens on a push

1. GitHub starts a fresh Windows computer.
2. It copies your code onto it and installs Go and Node.
3. It checks and tests the page (`npm run check`, `npm test`) and builds it.
4. It checks the Go code (`go vet`) and runs the tests.
5. It builds `glass.exe` and saves it for you to download.

If a step fails, the later ones don't run and the push gets a red cross.

A fresh computer matters: it catches "works on my laptop" problems, such as a file you forgot to commit.

## Words in the file

| Word | Meaning |
| --- | --- |
| `on:` | What sets it off |
| `jobs:` | A group of work done on one computer |
| `runs-on:` | Which kind of computer |
| `steps:` | The things to do, in order |
| `uses:` | Run a ready-made step someone else wrote |
| `run:` | Type a command, as you would in a terminal |

## Seeing the result

Open the repository on GitHub and choose the **Actions** tab. Click a run to see each step.
`glass.exe` is at the bottom of a successful run, under **Artifacts**.

## What it doesn't do

- It doesn't test `internal/names` or `internal/timing` yet. Their tests fail on purpose until you write those features. Add each package to the "Run the tests" step when it passes.
- It doesn't release `glass.exe` to anyone or install it.
- It doesn't stop you merging a failing change. GitHub's branch rules can do that if you want it later.

## Before you push

The same checks, on your own laptop:

```
go test ./internal/apps ./internal/conns
cd frontend
npm run check
npm test
```
