package main

// app.go is the bridge between your Go code and the Svelte page.
// Every exported method on App (a method starting with a capital letter)
// can be called from the page. Wails writes the TypeScript versions into
// frontend/wailsjs each time you run `wails dev`.

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"glass/internal/apps"
	"glass/internal/conns"
	"glass/internal/names"
	"glass/internal/timing"
)

// App holds everything the Go side needs to remember while the window is open.
// main.go makes one App and hands it to Wails, which lets the page call its
// exported methods.
type App struct {
	ctx    context.Context // Wails' context: cancelled when the window closes
	places *names.Finder   // turns addresses into names; stays nil until feature 4 works
}

// NewApp makes an empty App. The fields are filled in later, by startup.
// The & means "give back a pointer", so every method shares the same App.
func NewApp() *App {
	return &App{}
}

// startup runs once, when the window opens.
func (a *App) startup(ctx context.Context) {
	// Keep Wails' context: Measure and feature 3's goroutine need it.
	a.ctx = ctx

	// Feature 4: put GeoLite2-Country.mmdb in the project folder first.
	finder, err := names.New("GeoLite2-Country.mmdb")
	if err != nil {
		log.Println("names are not ready yet:", err)
	} else {
		a.places = finder
	}

	// TODO(feature 3): start a goroutine that sends the connection list to
	// the page every second, using runtime.EventsEmit(a.ctx, "connections", list).
	// It must stop when the window closes, which is when a.ctx is cancelled.
	// You'll need this import: "github.com/wailsapp/wails/v2/pkg/runtime"
}

// Status is what the page shows when you click "Ask Go".
// Wails turns this struct into a TypeScript class you can use in Svelte
// (look in frontend/wailsjs/go/models.ts after running `wails dev`).
// The `json:"..."` tags set each field's name on the JavaScript side.
type Status struct {
	Message  string `json:"message"`
	Computer string `json:"computer"`
	GoTime   string `json:"goTime"`
}

// Hello is feature 1. It proves the page can call Go: the computer's name
// and the exact time both come from the Go side, not from the page.
//
// It returns two things, a Status and an error. That's how Go reports
// problems: no exceptions, just a second return value you have to check.
func (a *App) Hello() (Status, error) {
	host, err := os.Hostname()
	if err != nil {
		return Status{}, fmt.Errorf("couldn't read this computer's name: %w", err)
	}

	return Status{
		Message:  "Glass is talking to Go",
		Computer: host,
		GoTime:   time.Now().Format("15:04:05.000"),
	}, nil
}

// Connections is feature 2. The page calls it to get the list once, and
// again every time you click Refresh in ConnectionList.svelte.
// It's a thin wrapper: the real work is in internal/conns.
func (a *App) Connections() ([]conns.Conn, error) {
	return conns.List()
}

// Apps is the same snapshot as Connections, grouped into one entry per
// program. The grouping itself is in internal/apps.
func (a *App) Apps() ([]apps.App, error) {
	list, err := conns.List()
	if err != nil {
		return nil, err
	}
	return apps.Group(list), nil
}

// Edge is one line on the map: an app talking to a server.
type Edge struct {
	App    string      `json:"app"`
	Remote string      `json:"remote"`
	Place  names.Place `json:"place"`
}

// Edges is feature 4: connections turned into app -> server lines with names.
// TODO(feature 4):
//   - skip sockets that are only listening (they have no remote address)
//   - look up each remote address with a.places (if it isn't nil)
//   - drop duplicates, so one app talking to one server is one line
func (a *App) Edges() ([]Edge, error) {
	return nil, nil
}

// Measure is feature 6. The page calls it when you click a server on the map.
// Pass the server's name from feature 4, not its bare address.
func (a *App) Measure(host string) (timing.Breakdown, error) {
	// Give up after 10 seconds, so a server that never answers can't hang Glass.
	// defer cancel() frees the timer when Measure returns, whatever happens.
	ctx, cancel := context.WithTimeout(a.ctx, 10*time.Second)
	defer cancel()
	return timing.Measure(ctx, timing.Target{Host: host, Port: "443", Path: "/"})
}
