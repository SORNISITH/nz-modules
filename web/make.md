## The whole idea

The app owns the router, the login and the database. It gives them to every module. Your module takes them the same way, so it fits.

```text
main.go
  router, login, database
     │
     ├── file-api     ready module
     ├── pay-api      ready module
     └── notes        YOUR module, plugged in the same way
```

**4 rules, then it fits:**

1. It has `Config`, `New(Config)` and `Init() error`.
2. `Config` uses [the same names](#readme-what-goes-into-config) as our modules.
3. It takes the router, login and database from the app. It never makes its own.
4. Something is missing? `Init` returns an error. It never stops the app.

## What goes into Config

Take only what you need, but keep the name and the type:

| Your module needs | Write this in `Config` | The app gives |
| --- | --- | --- |
| pages or an API | `Router gin.IRouter` | `r` |
| its own address | `Prefix string` | nothing, you set a default |
| who is logged in | `Auth authapi.Authenticator` | `auth` |
| to save data | `DB *sql.DB` | `db.DB` |
| the kind of database | `Dialect string` | `string(db.Dialect)` |
| only for managers | `Admin gin.HandlerFunc` | `perms.Require("notes", "manage")` |
| your own settings | `string`, `int`, `bool`, like `Max int` | nothing, or a value in `app.config` |

`Router` alone is enough for the smallest module.

Your module puts everything in `Config`. The **app** decides where the value comes from:

| What is it? | Where in the app |
| --- | --- |
| a password, a key, the address of a server | `.env` |
| a text, a number, on or off | `app.config` |
| a connection: router, login, database, your own function | `main.go` |

A comment like `// "auto" (default) | "light" | "dark"` behind a field becomes a menu on `/settings-dev`.

## Start here

The smallest module. It needs only [Go](https://go.dev/dl/) and Gin, none of our modules.

```bash
mkdir -p my-app/greet && cd my-app
go mod init my-app
go get github.com/gin-gonic/gin
```

**The module:** `greet/greet.go`

```go
package greet

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Config: what the app can set.
type Config struct {
	Router gin.IRouter // required
	Prefix string      // "/greet" (default)
	Text   string      // "Hello" (default)
}

type Module struct{ config Config }

// New: makes the module and fills in the defaults.
func New(config Config) *Module {
	if config.Prefix == "" {
		config.Prefix = "/greet"
	}
	if config.Text == "" {
		config.Text = "Hello"
	}
	return &Module{config}
}

// Init: checks the settings and adds the page.
func (m *Module) Init() error {
	if m.config.Router == nil {
		return errors.New("greet: Router is required")
	}
	m.config.Router.GET(m.config.Prefix+"/:name", m.show)
	return nil
}

// show: GET /greet/:name
func (m *Module) show(c *gin.Context) {
	c.String(http.StatusOK, "%s %s", m.config.Text, c.Param("name"))
}
```

**Plug it in:** `main.go`

```go
package main

import (
	"log"

	"my-app/greet"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	if err := greet.New(greet.Config{Router: r, Text: "Good morning"}).Init(); err != nil {
		log.Fatal(err)
	}
	log.Fatal(r.Run("127.0.0.1:8080"))
}
```

Run `go run .` and open <http://127.0.0.1:8080/greet/Dara>. You see `Good morning Dara`.

## Add login and database

The same shape, only `Config` asks for more. Here every person has their own notes.

Start with the app from [Your first 5 minutes](../#readme-your-first-5-minutes), it has the login and the database.

**The module:** `notes/notes.go`

```go
package notes

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"net/http"

	authapi "github.com/SORNISITH/auth-api"
	dbtable "github.com/SORNISITH/db-table"
	"github.com/gin-gonic/gin"
)

// Note: one row of the table.
type Note struct {
	ID     string `db:"id,key,size=40" json:"id"`
	UserID string `db:"user_id,index,size=100" json:"-"`
	Text   string `db:"text,size=500" json:"text" binding:"required,max=500"`
}

// Config: what the app can set.
type Config struct {
	Router  gin.IRouter           // required
	Auth    authapi.Authenticator // required: who is logged in
	DB      *sql.DB               // required
	Dialect string                // required: "sqlite", "postgres" or "mysql"
	Prefix  string                // "/api/notes" (default)
	Max     int                   // 100 (default): notes in the list
}

type Module struct {
	config Config
	notes  dbtable.Table[Note]
}

// New: makes the module and fills in the defaults.
func New(config Config) *Module {
	if config.Prefix == "" {
		config.Prefix = "/api/notes"
	}
	if config.Max <= 0 {
		config.Max = 100
	}
	return &Module{config, dbtable.Table[Note]{DB: config.DB, Dialect: config.Dialect, Name: "my_notes"}}
}

// Init: checks the settings, makes the table and adds the routes.
func (m *Module) Init() error {
	if m.config.Router == nil || m.config.Auth == nil || m.config.DB == nil {
		return errors.New("notes: Router, Auth and DB are required")
	}
	if err := m.notes.Sync(context.Background()); err != nil {
		return err
	}
	r := m.config.Router.Group(m.config.Prefix, m.config.Auth.RequireAuth())
	r.GET("", m.list)
	r.POST("", m.add)
	return nil
}

// list: GET /api/notes, only your own notes.
func (m *Module) list(c *gin.Context) {
	user, _ := authapi.CurrentUser(c)
	notes, err := m.notes.Find(c.Request.Context(), "WHERE user_id = ? LIMIT ?", user.ID, m.config.Max)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "try again"})
		return
	}
	c.JSON(http.StatusOK, notes)
}

// add: POST /api/notes
func (m *Module) add(c *gin.Context) {
	var note Note
	if err := c.ShouldBindJSON(&note); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "write a text, 500 letters at most"})
		return
	}
	user, _ := authapi.CurrentUser(c)
	note.ID, note.UserID = rand.Text(), user.ID
	if err := m.notes.Insert(c.Request.Context(), note); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "try again"})
		return
	}
	c.JSON(http.StatusCreated, note)
}
```

**Plug it in:** add `"my-app/notes"` to the imports of `main.go`, and this before `check(settings.Init())`:

```go
	mine := notes.Config{
		Router:  r,
		Auth:    auth,
		DB:      db.DB,
		Dialect: string(db.Dialect),
	}
	check(settings.Read("notes", &mine))
	check(notes.New(mine).Init())
```

Run `go mod tidy && go run .`, make an account at <http://127.0.0.1:8080/register>, then open <http://127.0.0.1:8080/api/notes>. You see `[]`: it works, there are no notes yet.

Your module is now also in `app.config`, like ours:

```json
{
  "notes": {
    "Max": 20
  }
}
```

## Replace a part of our module

Some of our modules have an open place for your code. Example: `auth-api` makes the link for a new password, your module sends it.

`sender/sender.go`

```go
package sender

import (
	"context"
	"log"

	authapi "github.com/SORNISITH/auth-api"
)

// Sender: sends the link for a new password.
type Sender struct{}

// Go checks here that it fits.
var _ authapi.PasswordResetNotifier = Sender{}

func (Sender) SendPasswordReset(ctx context.Context, msg authapi.PasswordResetMessage) error {
	log.Println("for testing only:", msg.Email, msg.Link) // send your SMS or chat message here
	return nil
}
```

Plug it in: `authapi.Config{ResetNotifier: sender.Sender{}}`. All open places are in [Extend it](../#readme-extend-it).

## Does it fit?

- It has `Config`, `New` and `Init() error`
- The names in `Config` are the same as ours
- A small `Config` works, the rest has defaults
- No `log.Fatal`, no own server, no own database connection
- Its address and its table have their own name, not one of ours
- Every route checks who is logged in and who owns the data
- It has a small test

## Give it to others

When a second app needs it, or you want to share it, give the folder its own public GitHub repo:

```text
notes-api/
├── go.mod             module github.com/YOUR-NAME/notes-api
├── README.md          what it does, one example, the settings
├── LICENSE            without it, nobody may use your code
├── notes.go
└── notes_test.go
```

Make an empty repo `notes-api` on GitHub, then run this in the folder:

```bash
go mod init github.com/YOUR-NAME/notes-api
go mod tidy
git init -b main && git add . && git commit -m "first version"
git tag v0.1.0
git remote add origin https://github.com/YOUR-NAME/notes-api.git
git push origin main v0.1.0
```

Now everybody can use it with `go get github.com/YOUR-NAME/notes-api@v0.1.0`.

You want it in our menu too? See [Add your module](../#add).
