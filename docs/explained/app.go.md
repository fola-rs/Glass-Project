# `app.go` in plain English

`app.go` is the bridge between your Go code and the page. Any method on `App` whose name starts with a capital letter can be called from Svelte.

Parts marked **(not written yet)** are stubs for later features.

---

## Package and imports

```go
package main
```

This file belongs to the `main` package, the same as `main.go`. Go programs start from the `main` package, and files in the same folder share one package, so `main.go` can use `NewApp` from this file without importing anything.

```go
import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"glass/internal/conns"
	"glass/internal/names"
	"glass/internal/timing"
)
```

The libraries this file uses. The first group comes with Go:

- `context`: carries "this work should stop now" signals.
- `fmt`: builds formatted text and error messages.
- `log`: prints messages to the terminal.
- `os`: talks to the operating system. Used here to read the computer's name.
- `time`: clocks and durations.

The second group is your own code in the `internal` folder. They start with `glass/` because that's the project name in the first line of `go.mod`.

Go refuses to compile if you import something you don't use, which is why the feature 3 comment tells you to add the Wails `runtime` import only when you need it.

---

## The `App` struct

```go
type App struct {
	ctx    context.Context
	places *names.Finder // stays nil until feature 4 works
}
```

`App` holds what Glass needs to remember while it runs. A struct is Go's version of a class that only has fields; methods get attached separately (below).

- `ctx` is Wails' handle on the running app, saved when the window opens.
- `places` is the name-and-country finder from feature 4. The `*` means it's a pointer, so it can be `nil` (Go's `null`) until feature 4 sets it up.

Both start with a lowercase letter, so they're private to this package. The page can't see them.

```go
func NewApp() *App {
	return &App{}
}
```

Makes a new, empty `App` and returns a pointer to it. `&` means "the address of". Go has no constructors, so a function called `NewSomething` is the usual stand-in.

---

## `startup`

```go
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
```

`(a *App)` attaches this function to `App`, making it a method. `a` plays the role of `this` in Java. Wails calls `startup` once the window opens (you told it to in `main.go` with `OnStartup: app.startup`). The first line saves the context for later.

```go
	finder, err := names.New("GeoLite2-Country.mmdb")
	if err != nil {
		log.Println("names are not ready yet:", err)
	} else {
		a.places = finder
	}
```

Try to set up the name finder. `names.New` returns two things: the finder and an error. If the error isn't `nil`, something went wrong, so print it and carry on without names. Otherwise, keep the finder. Until feature 4 is written, `names.New` always returns an error, so you'll see "names are not ready yet" in the terminal. That's expected.

The comment after it is the plan for feature 3 **(not written yet)**.

---

## `Status` (feature 1)

```go
type Status struct {
	Message  string `json:"message"`
	Computer string `json:"computer"`
	GoTime   string `json:"goTime"`
}
```

The answer `Hello` sends to the page: three pieces of text.

The fields start with capital letters so they're public. Wails only sends public fields to the page.

The `` `json:"message"` `` parts are tags: labels Go attaches to a field. This one says "on the JavaScript side, call this field `message`". So Go's `GoTime` becomes `goTime` in Svelte, following JavaScript's naming style.

Wails reads this struct and writes a matching TypeScript class into `frontend/wailsjs/go/models.ts`, which is why Svelte knows exactly what fields to expect.

---

## `Hello` (feature 1)

```go
func (a *App) Hello() (Status, error) {
```

A method on `App`, named with a capital letter so the page can call it. It takes nothing in and gives back two things: a `Status` and an `error`. Returning an error as a normal value is how Go handles things going wrong. There are no exceptions to throw or catch.

```go
	host, err := os.Hostname()
```

Ask the operating system for this computer's name. That also gives back two things: the name, and an error. `:=` creates both variables and fills them in one step.

```go
	if err != nil {
		return Status{}, fmt.Errorf("couldn't read this computer's name: %w", err)
	}
```

If the error isn't `nil`, reading the name failed. Return an empty `Status{}` and a new error explaining what happened. `%w` wraps the original error inside the new one, so the underlying cause isn't lost. This "check `err`, return early" pattern is the most common shape in Go code.

```go
	return Status{
		Message:  "Glass is talking to Go",
		Computer: host,
		GoTime:   time.Now().Format("15:04:05.000"),
	}, nil
}
```

Everything worked: build a `Status` with the three fields filled in, and return it with `nil` for the error (meaning "no error").

`time.Now().Format("15:04:05.000")` turns the current time into text like `01:42:07.318`. Go's time formats are written using one fixed example time instead of letters like `HH:mm`: `15` means the hour, `04` the minute, `05` the second and `.000` the milliseconds.

---

## `Connections` (feature 2)

```go
func (a *App) Connections() ([]conns.Conn, error) {
	return conns.List()
}
```

The page will call this to get every open connection. `[]conns.Conn` means "a list of `Conn` values". It hands the work straight to `conns.List()` in `internal/conns`, which is **(not written yet)**, so for now this returns an error.

---

## `Edge` and `Edges` (feature 4)

```go
type Edge struct {
	App    string      `json:"app"`
	Remote string      `json:"remote"`
	Place  names.Place `json:"place"`
}
```

One line on the map: which app, which server address, and that server's name and country.

```go
func (a *App) Edges() ([]Edge, error) {
	return nil, nil
}
```

**(Not written yet.)** It will turn the connection list into map lines. For now it returns `nil, nil`: no lines and no error.

---

## `Measure` (feature 6)

```go
func (a *App) Measure(host string) (timing.Breakdown, error) {
	ctx, cancel := context.WithTimeout(a.ctx, 10*time.Second)
	defer cancel()
	return timing.Measure(ctx, timing.Target{Host: host, Port: "443", Path: "/"})
}
```

The page will call this when you click a server.

- `context.WithTimeout` makes a version of the app's context that gives up after 10 seconds, so a server that never answers can't freeze Glass.
- `defer cancel()` means "run `cancel()` when this function finishes, however it finishes". `defer` is Go's way of saying "clean this up on the way out", a bit like `finally` in Java.
- The real work happens in `timing.Measure` in `internal/timing`, which is **(not written yet)**. Port `443` is the standard port for HTTPS.
