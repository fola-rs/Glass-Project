# Go basics

Every kind of code block you'll meet in Glass, with a small example, the Java version where it helps, and where it shows up in the project.

Contents: [file layout](#how-a-go-file-is-laid-out) · [packages](#packages-and-imports) · [variables](#variables) · [types](#basic-types) · [functions](#functions) · [errors](#errors) · [if and switch](#if-and-switch) · [loops](#loops) · [arrays and slices](#arrays-and-slices) · [maps](#maps) · [structs](#structs) · [methods](#methods) · [pointers](#pointers) · [interfaces](#interfaces) · [defer](#defer) · [goroutines](#goroutines-and-channels) · [locks](#locks) · [context](#context) · [tests](#tests) · [Java to Go](#java-to-go-at-a-glance)

---

## How a Go file is laid out

Every Go file has the same three parts, in this order:

```go
package main            // 1. which package this file belongs to

import "fmt"            // 2. which other packages it uses

func main() {           // 3. everything else: functions, types, variables
	fmt.Println("hi")
}
```

There are no semicolons at the ends of lines, and the opening `{` must go on the same line as `func`, `if` or `for`. Go is strict about this.

**In Glass:** every `.go` file follows this shape. Look at the top of `app.go`.

---

## Packages and imports

A **package** is one folder of Go files that share a name. `internal/conns/` is the package `conns`.

```go
import (
	"fmt"                  // from Go's standard library
	"glass/internal/conns" // from this project
)
```

You then use things from a package by writing its name first: `fmt.Println`, `conns.List`.

**Capital letters decide what's public.** Go has no `public` or `private` keywords. A name starting with a capital letter can be used from other packages; a lowercase name can't.

```go
func List() {}      // public: other packages can call conns.List()
func helper() {}    // private: only usable inside the conns package
```

**In Glass:** `Hello` is capitalised so Wails can show it to the page. `startup` is lowercase so the page can't call it.

---

## Variables

Two ways to make a variable:

```go
var count int = 3   // long form: name, type, value
count := 3          // short form: Go works out the type (int). Most common.
```

`:=` only works inside functions, and only for new variables. To change an existing one, use plain `=`.

```go
count := 3   // create
count = 4    // change
```

Every type has a **zero value**, so variables are never uninitialised: `0` for numbers, `""` for strings, `false` for booleans, `nil` for pointers, slices and maps.

```go
var name string   // name is "" until you set it
```

A **constant** never changes:

```go
const port = "443"
```

**In Glass:** `host, err := os.Hostname()` in `Hello` creates two variables at once.

---

## Basic types

| Go | Java | Notes |
| --- | --- | --- |
| `string` | `String` | Text. Can't be `nil`; empty is `""`. |
| `int` | `int` / `long` | 64 bits on your laptop. |
| `int32`, `uint32` | `int` | Fixed sizes. `u` means unsigned (no negatives). `conns.Conn` uses these for process IDs and ports. |
| `float64` | `double` | Decimal numbers. |
| `bool` | `boolean` | `true` or `false`. |
| `byte` | `byte` | One byte of raw data. |
| `time.Duration` | `Duration` | A length of time. `timing.Breakdown` is made of these. |

Go never converts between number types by itself. You write it out: `float64(count)`.

---

## Functions

```go
func add(a int, b int) int {
	return a + b
}
```

The type comes **after** the name, both for parameters and for the result. When parameters share a type you can write it once: `func add(a, b int) int`.

**Functions can return more than one value.** This is used everywhere:

```go
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("can't divide by zero")
	}
	return a / b, nil
}

result, err := divide(10, 2)
```

If you don't need one of the values, use `_` to throw it away: `result, _ := divide(10, 2)`.

**Functions are values too.** You can store one in a variable or pass it to another function:

```go
greet := func(name string) string { return "hi " + name }
```

**In Glass:** `Hello` returns `(Status, error)`. In `names.go`, the `Finder` struct stores two lookup functions as fields so the tests can swap in fake ones.

---

## Errors

Go has no exceptions. A function that can fail returns an `error` as its last value, and you check it straight away:

```go
host, err := os.Hostname()
if err != nil {
	return Status{}, err   // something went wrong: pass it up
}
// carry on using host
```

`nil` means "no error". Making your own errors:

```go
errors.New("something broke")                         // a plain message
fmt.Errorf("couldn't read %s: %w", path, err)          // a message that wraps another error
```

`%w` keeps the original error inside the new one, so the cause isn't lost.

**Java version:** where Java would `throw` and `catch`, Go returns and checks. It's more typing, but every place that can fail is visible in the code.

**In Glass:** `Hello` in `app.go`, and every stub function returning `errors.New("... not written yet")`.

---

## If and switch

```go
if count > 3 {
	fmt.Println("lots")
} else if count == 0 {
	fmt.Println("none")
} else {
	fmt.Println("a few")
}
```

No brackets around the condition, but the `{ }` are always required.

`if` can run a short statement first. The variable only exists inside the `if`:

```go
if err := save(); err != nil {
	return err
}
```

**switch** picks one case. Unlike Java, there's no `break`: each case stops by itself.

```go
switch state {
case "LISTEN":
	fmt.Println("waiting for connections")
case "ESTABLISHED":
	fmt.Println("connected")
default:
	fmt.Println("something else")
}
```

---

## Loops

`for` is Go's **only** loop. It covers every kind of loop Java has.

```go
// Classic counting loop (Java's for)
for i := 0; i < 5; i++ {
	fmt.Println(i)
}

// Loop while something is true (Java's while)
for count > 0 {
	count--
}

// Loop forever, until a return or break (Java's while (true))
for {
	// ...
	break
}
```

**`range`** loops over a slice or map, giving you the position and the value each time:

```go
names := []string{"Spotify", "Chrome", "Claude"}

for i, name := range names {
	fmt.Println(i, name)   // 0 Spotify, 1 Chrome, 2 Claude
}

for _, name := range names {   // _ when you don't need the position
	fmt.Println(name)
}
```

`continue` skips to the next round; `break` stops the loop.

**In Glass:** `conns_test.go` uses `for _, c := range list` with `continue` to find one connection. You'll write the same shape in `conns.List`.

---

## Arrays and slices

An **array** has a fixed length that's part of its type. You'll almost never use one directly.

```go
var three [3]int        // always exactly 3 ints
```

A **slice** is a list that can grow. This is what you'll use everywhere, and what Go code means by "a list".

```go
apps := []string{"Spotify", "Chrome"}   // make one with values
apps = append(apps, "Claude")            // add to the end
fmt.Println(len(apps))                   // 3
fmt.Println(apps[0])                     // "Spotify"
fmt.Println(apps[1:3])                   // a slice of the slice: [Chrome Claude]

var empty []string                       // nil slice, length 0; append still works
```

`append` returns the new slice, so always assign it back: `apps = append(apps, x)`.

**Java version:** a slice is roughly `ArrayList<String>`, but built into the language.

**In Glass:** `Connections()` returns `[]conns.Conn`, a slice of connections. `Edges()` returns `[]Edge`.

---

## Maps

A map stores values by key, like Java's `HashMap`.

```go
countries := map[string]string{}       // empty map from string to string
countries["8.8.8.8"] = "US"            // add or change
fmt.Println(countries["8.8.8.8"])      // "US"

country, ok := countries["1.1.1.1"]    // ok is false if the key isn't there
if !ok {
	fmt.Println("not looked up yet")
}

delete(countries, "8.8.8.8")           // remove
```

Looping over a map with `range` gives key and value, **in random order**.

A map you only declared with `var m map[string]string` is `nil`, and writing to it crashes. Create it with `{}` or `make(map[string]string)` first.

**In Glass:** feature 4's cache in `names.go` is a map from address to `Place`.

---

## Structs

A struct groups named fields together. It's like a Java class with only fields.

```go
type Place struct {
	Name    string
	Country string
}

p := Place{Name: "dns.google", Country: "US"}   // make one
fmt.Println(p.Name)                             // read a field
p.Country = "GB"                                // change a field

empty := Place{}                                // every field at its zero value
```

**Struct tags** are labels in backticks after a field. Other code reads them; Go itself ignores them.

```go
type Status struct {
	GoTime string `json:"goTime"`   // "call me goTime in JSON and JavaScript"
}
```

**In Glass:** `Status`, `App` and `Edge` in `app.go`; `Conn` in `conns.go`; `Breakdown` and `Target` in `timing.go`.

---

## Methods

A method is a function attached to a type. The part in brackets before the name is the **receiver**, Go's version of `this`:

```go
func (p Place) Label() string {
	return p.Name + " (" + p.Country + ")"
}

p.Label()   // "dns.google (US)"
```

If the method changes the struct, the receiver needs a `*` (a pointer), otherwise it changes a copy:

```go
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx   // changes the real App, because of *App
}
```

A simple rule while learning: give every method on a struct a `*` receiver.

**In Glass:** every method in `app.go` has the receiver `(a *App)`. `Breakdown.Total()` in `timing.go` has a non-pointer receiver, because it only reads.

---

## Pointers

A pointer holds the **address** of a value instead of a copy of it.

```go
place := Place{Name: "a"}
ptr := &place          // & means "the address of"
ptr.Name = "b"         // changes place itself
fmt.Println(place.Name) // "b"
```

- `&x` gets a pointer to `x`.
- `*Place` in a type means "a pointer to a Place".
- A pointer can be `nil`, meaning it points at nothing. Using a `nil` pointer crashes, so check first.

You use pointers when you want something to be shared and changed rather than copied, or when "nothing yet" (`nil`) is a valid state.

**Java version:** every object variable in Java is secretly a pointer. Go makes you choose.

**In Glass:** `NewApp()` returns `*App`. `App.places` is `*names.Finder`, which stays `nil` until feature 4 works.

---

## Interfaces

An interface is a list of methods. Any type that has those methods counts as that interface automatically, with no `implements` keyword.

```go
type Labeller interface {
	Label() string
}
// Place has a Label() method, so a Place is a Labeller. Nothing else to write.
```

The one you meet constantly is `error`, which is an interface with a single method, `Error() string`.

**In Glass:** every `error` value. Later, `http.Handler` in feature 7.

---

## Defer

`defer` schedules a call to run when the surrounding function finishes, however it finishes. It's used for clean-up.

```go
f, err := os.Open("notes.txt")
if err != nil {
	return err
}
defer f.Close()   // runs when this function returns
// ... use f ...
```

**Java version:** like a `finally` block, written next to the thing it cleans up.

**In Glass:** `defer cancel()` in `Measure`, and `defer ln.Close()` in `conns_test.go`.

---

## Goroutines and channels

You'll need these from feature 3.

A **goroutine** is a function running at the same time as the rest of your program. Put `go` in front of a call:

```go
go refreshForever()   // starts it and carries on straight away
```

Goroutines are very cheap. Running thousands at once is normal.

A **channel** passes values between goroutines safely:

```go
results := make(chan string)

go func() {
	results <- "done"   // send
}()

msg := <-results        // receive: waits until something arrives
```

**select** waits on several channels and runs whichever is ready first:

```go
ticker := time.NewTicker(time.Second)
defer ticker.Stop()

for {
	select {
	case <-ticker.C:       // a tick arrived: do the work
		refresh()
	case <-ctx.Done():     // the app is closing: stop
		return
	}
}
```

**In Glass:** that `for` + `select` shape is exactly feature 3's live-update loop.

---

## Locks

When several goroutines use the same map at once, Go can crash. A **mutex** lets only one in at a time:

```go
var mu sync.Mutex

mu.Lock()
cache[ip] = place
mu.Unlock()
```

**In Glass:** feature 4's `TestFindIsSafeFromManyGoroutines` checks you did this.

---

## Context

A `context.Context` carries a "stop now" signal, and sometimes a deadline, through your code.

```go
ctx, cancel := context.WithTimeout(parent, 10*time.Second)
defer cancel()
// pass ctx to anything slow; it gives up after 10 seconds
```

**In Glass:** Wails gives you one in `startup`. It's cancelled when the window closes, which is how feature 3's goroutine will know to stop. `Measure` uses a 10-second timeout.

---

## Tests

Tests live next to the code in files ending `_test.go`. Each test is a function starting with `Test` that takes `*testing.T`:

```go
func TestAdd(t *testing.T) {
	if got := add(2, 3); got != 5 {
		t.Errorf("add(2, 3) = %d, want 5", got)
	}
}
```

- `t.Errorf` marks the test as failed and carries on.
- `t.Fatalf` marks it as failed and stops it there.
- Run them with `go test ./internal/...` (every package) or `go test -v ./internal/names` (one package, showing each test).

**In Glass:** every `_test.go` file in `internal/`.

---

## Java to Go at a glance

| Java | Go |
| --- | --- |
| `class Place { String name; }` | `type Place struct { Name string }` |
| `public` / `private` | Capital letter / lowercase letter |
| `new Place()` | `Place{}` or `&Place{}` |
| constructor | a `NewPlace()` function |
| `this.name` | `p.Name`, with `p` named in the receiver |
| `null` | `nil` |
| `throw` / `try` / `catch` | return an `error`, check `if err != nil` |
| `finally` | `defer` |
| `for`, `while`, for-each | `for` (all of them) |
| `ArrayList<String>` | `[]string` |
| `HashMap<String, Integer>` | `map[string]int` |
| `implements Runnable` | nothing: having the methods is enough |
| `new Thread(...).start()` | `go doWork()` |
| `System.out.println` | `fmt.Println` |
| `String.format` | `fmt.Sprintf` |
