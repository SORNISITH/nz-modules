## What is a module?

A folder with Go code that does one job. Every module has the same three parts:

| Part | Its job |
| --- | --- |
| `Config` | what the app gives to the module: router, database, texts |
| `New(Config)` | makes the module and fills in the defaults |
| `Init() error` | checks the settings and adds the pages. Something is missing? It returns an error |

You don't need our modules to make one. Start without them, then add only what you need.

## The folders

Start with a folder inside your app. That is already a module:

```text
my-app/
├── go.mod
├── main.go            connects everything
├── greet/             your first module, without our modules
│   ├── greet.go
│   └── greet_test.go
└── notes/             your second module, with login and database
    └── notes.go
```

One folder, one job. Give it its own repo later, when a second app needs it.

## Without our modules

You need [Go](https://go.dev/dl/) and the router Gin, nothing else.

**1. Make the folders**

```bash
mkdir -p my-app/greet && cd my-app
go mod init my-app
go get github.com/gin-gonic/gin
```

**2. The module:** `greet/greet.go`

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

**3. Use it:** `main.go`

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

**4. Start it:** `go run .`, then open <http://127.0.0.1:8080/greet/Dara>. You see `Good morning Dara`.

## Test it

A small test is enough: `greet/greet_test.go`

```go
package greet

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestGreet(t *testing.T) {
	r := gin.New()
	if err := New(Config{Router: r}).Init(); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/greet/Dara", nil))
	if w.Body.String() != "Hello Dara" {
		t.Error(w.Body.String())
	}
	if New(Config{}).Init() == nil {
		t.Error("no error without a Router")
	}
}
```

Run it with `go test ./...`.

## With our modules

Now a module that needs a login and a database: every person has their own notes. The shape is the same, only `Config` asks for more.

**1. Start with the app** from [Your first 5 minutes](../#readme-your-first-5-minutes). It has the login and the database already.

**2. The module:** `notes/notes.go`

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
	notes, err := m.notes.Find(c.Request.Context(), "WHERE user_id = ? LIMIT 100", user.ID)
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

**3. Use it:** add `"my-app/notes"` to the imports of `main.go`, and this before `check(settings.Init())`:

```go
	check(notes.New(notes.Config{
		Router:  r,
		Auth:    auth,
		DB:      db.DB,
		Dialect: string(db.Dialect),
	}).Init())
```

**4. Start it:** `go mod tidy && go run .`, make an account at <http://127.0.0.1:8080/register>, then open <http://127.0.0.1:8080/api/notes>. You see `[]`: no notes yet. Add one in the console of the browser (F12):

```js
await fetch('/api/notes', {method: 'POST', body: JSON.stringify({text: 'Buy rice'})})
```

Reload the page, your note is there. Another account does not see it.

## What can my module use?

Take only what you need. Each one is a field in your `Config`:

| You need | Field in your `Config` | The app gives |
| --- | --- | --- |
| who is logged in | `Auth authapi.Authenticator` | `auth` |
| only for managers | `Admin gin.HandlerFunc` | `perms.Require("notes", "manage")` |
| to save data | `DB *sql.DB` and `Dialect string` | `db.DB` and `string(db.Dialect)` |
| to tell the app about news | `OnAdd func(ctx context.Context, note Note)` | its own function, for example one that sends an email |

**You want a login, but not our login?** Ask for a function: `UserID func(c *gin.Context) string`. Then your module fits every app, also one without our modules.

For a module with its own page, buttons and colors, see [Your first component](../#readme-your-first-component).

## Good habits

| Do | Don't |
| --- | --- |
| return an error from `Init` | stop the program inside a module |
| use the database of the app | open a second one |
| put every setting in `Config` | read `.env` inside the module |
| give defaults, so a small `Config` works | ask for ten settings |
| ask for an interface or a function | use the inside of another module |
| check who owns the data, in every route | trust an ID that comes from the browser |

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
