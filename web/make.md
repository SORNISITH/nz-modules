## 4 rules

1. It has `Config`, `New(Config)` and `Init() error`.
2. Its plugs have the same name and type as ours.
3. It takes the router, login and database from the app. It never makes its own.
4. Something is missing? `Init` returns an error. It never stops the app.

## The plugs

Take only the ones you need:

| Plug | Write this in `Config` | The app gives |
| --- | --- | --- |
| Router | `Router gin.IRouter` | `r` |
| Database | `DB *sql.DB` and `Dialect string` | `db.DB` and `string(db.Dialect)` |
| Login | `Auth authapi.Authenticator` | `auth` |
| Rights | `Admin gin.HandlerFunc` | `perms.Require("notes", "manage")` |
| Address | `Prefix string` | nothing, you set a default |
| Events | `OnAdd func(...)` | its own function |
| your own | `string`, `int`, `bool`, like `Max int` | nothing, or a value in `app.config` |

## Which case is yours?

Each example shows only what is new. The full code is [below](#readme-full-code-to-copy).

### It only shows a page

Plugs: Router

```go
type Config struct {
	Router gin.IRouter
}

func (m *Module) Init() error {
	if m.config.Router == nil {
		return errors.New("hello: Router is required")
	}
	m.config.Router.GET("/hello", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello")
	})
	return nil
}
```

In `main.go`: `hello.New(hello.Config{Router: r}).Init()`

### It must know the person

Plugs: Router, Login

```go
type Config struct {
	Router gin.IRouter
	Auth   authapi.Authenticator
}

func (m *Module) Init() error {
	m.config.Router.GET("/hello", m.config.Auth.RequireAuth(), func(c *gin.Context) {
		user, _ := authapi.CurrentUser(c)
		c.String(http.StatusOK, "Hello %s", user.Username)
	})
	return nil
}
```

In `main.go`: `hello.Config{Router: r, Auth: auth}`

### It saves data

Plugs: Database

```go
type Book struct {
	ID    string `db:"id,key,size=40"`
	Title string `db:"title,size=200"`
}

type Config struct {
	DB      *sql.DB
	Dialect string
}

func (m *Module) Init() error {
	books := dbtable.Table[Book]{DB: m.config.DB, Dialect: m.config.Dialect, Name: "my_books"}
	return books.Sync(context.Background()) // makes the table
}
```

In `main.go`: `books.Config{DB: db.DB, Dialect: string(db.Dialect)}`

### Only managers may use it

Plugs: Router, Rights

```go
type Config struct {
	Router gin.IRouter
	Admin  gin.HandlerFunc
}

func (m *Module) Init() error {
	if m.config.Admin == nil {
		return nil // no managers, no page
	}
	m.config.Router.GET("/report", m.config.Admin, func(c *gin.Context) {
		c.String(http.StatusOK, "Only for managers")
	})
	return nil
}
```

In `main.go`: `report.Config{Router: r, Admin: perms.Require("report", "manage")}`

### It tells the app that something happened

Plugs: Router, Events

```go
type Config struct {
	Router  gin.IRouter
	OnOrder func(ctx context.Context, id string) // optional
}

func (m *Module) Init() error {
	m.config.Router.POST("/orders/:id", func(c *gin.Context) {
		if m.config.OnOrder != nil {
			m.config.OnOrder(c.Request.Context(), c.Param("id"))
		}
		c.Status(http.StatusNoContent)
	})
	return nil
}
```

In `main.go`: `orders.Config{Router: r, OnOrder: sendMail}`

### It gives one of our modules a new page

Plugs: Pages

```go
type Page struct{}

var _ commentapi.Frontend = Page{} // Go checks that it fits

func (Page) Mount(r gin.IRouter, api, login string, admin bool) error {
	r.GET("/comments", func(c *gin.Context) {
		c.String(http.StatusOK, "My page, the comments are at "+api)
	})
	return nil
}
```

In `main.go`: `commentapi.Config{UI: mypage.Page{}}`

### It replaces a part of our module

Here `auth-api` makes the link for a new password, and your code sends it.

```go
type Sender struct{}

var _ authapi.PasswordResetNotifier = Sender{} // Go checks that it fits

func (Sender) SendPasswordReset(ctx context.Context, msg authapi.PasswordResetMessage) error {
	log.Println("for testing only:", msg.Email, msg.Link) // send your SMS or chat message here
	return nil
}
```

In `main.go`: `authapi.Config{ResetNotifier: sender.Sender{}}`. All open places: [Extend it](../#readme-extend-it).

## Full code to copy

A module with login and database: every person has their own notes.

Plugs: Router, Database, Login, Address

**1. Start with the app** from [Your first 5 minutes](../#readme-your-first-5-minutes).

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

**3. Plug it in:** add `"my-app/notes"` to the imports of `main.go`, and this before `check(settings.Init())`:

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

**4. Start it:** `go mod tidy && go run .`, make an account at <http://127.0.0.1:8080/register>, then open <http://127.0.0.1:8080/api/notes>. You see `[]`: it works, there are no notes yet.

`"notes": {"Max": 20}` in `app.config` works now too, like in our modules.

## Does it fit?

- It has `Config`, `New` and `Init() error`
- The plugs have our names and types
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
