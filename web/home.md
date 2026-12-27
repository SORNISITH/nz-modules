## Configuration

You configure everything in **your app**, never inside a module folder.

An app is built in layers, like a house. `L` means layer, and L1 is the ground. Every module in the menu has the tag of its layer.

| Layer | What it usually is | Its job |
| --- | --- | --- |
| **L1 Core** | the ground: database, protection, languages | opens the database, makes the tables, stops too many requests, translates texts |
| **L2 Service** | one feature without pages: login, files, payments, bookings | checks who may do what, does the work, saves the data |
| **L2 Interface** | the pages of a service | shows the data and the forms in the browser; the service also works without it, for a mobile app |
| **L3 Platform** | a ready start: L1 and the usual L2 modules, already connected | reads `.env`, then starts database, login, roles, email, jobs, files and backup |
| **L4 App** | your product, or a ready template like `blog-app` | chooses the modules, gives them their settings, adds what only you have |
| **Component** | small parts of a page: button, field, product card; no number, because only pages use it | gives all pages the same parts, and tells the page what was clicked |
| **Design** | the look; no number, because it goes over all pages | sets colors, fonts and the places of blocks |

One example, somebody uploads a photo:

1. **L2 Interface** `file-ui` shows the page with the upload button.
2. **L2 Service** `file-api` checks the login and the file, then saves it.
3. **L1 Core** `db-connector` is the database that remembers it.
4. **L4 App** is your `main.go`, which put these three together.

Which module is in which layer, and where you configure it:

| Layer | Modules | Configure it in |
| --- | --- | --- |
| **L1 Core** | `db-connector`, `db-table`, `guard-api`, `lang-api` | `Config` of the module, or `.env` |
| **L2 Service** | `auth-api`, `file-api`, `pay-api` and every other `*-api` | `Config` of the module |
| **L2 Interface** | `auth-ui`, `file-ui`, `pay-ui` and every other `*-ui` | its own `Config`, given to the service as `UI` |
| **L3 Platform** | `app-kit` | `.env` |
| **L4 App** | your code, `blog-app`, `starter-app` | `main.go` or `app.go` |
| **Component** | `component-ui` | in the HTML of the page: `{{button "Save" "primary"}}` |
| **Design** | `theme-ui`, `layout-ui`, `layout-module-app`, `ui-studio` | `themeui.Config`, `layout.config`, `designs/*.json` |

Small app: L1, L2 and L4 are enough. L3, Component and Design are optional.

Every module works the same way: `New(Config{...})`, then `Init()`.

```go
package main

import (
	"context"
	"log"

	authapi "github.com/SORNISITH/auth-api"
	"github.com/SORNISITH/auth-api/database/sqlstore"
	dbconnector "github.com/SORNISITH/db-connector"
	fileapi "github.com/SORNISITH/file-api"
	fileui "github.com/SORNISITH/file-ui"
	themeui "github.com/SORNISITH/theme-ui"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// L1 Core: the database
	db, err := dbconnector.Open(context.Background(), dbconnector.Config{Dialect: "sqlite", DSN: "app.db"})
	check(err)

	// Design: before the modules with pages
	check(themeui.New(themeui.Config{Router: r, Theme: themeui.Nord}).Init())

	// L2 Service: the login
	auth := authapi.New(authapi.Config{
		Router:     r,
		Database:   sqlstore.New(sqlstore.Config{DB: db.DB, Dialect: sqlstore.Dialect(db.Dialect)}),
		SessionKey: []byte("change-me-to-32-random-characters"),
	})
	check(auth.Init())

	// L2 Service: the api does the work, the ui inside it makes the page
	check(fileapi.New(fileapi.Config{
		Router: r, Auth: auth, DB: db.DB, Dialect: string(db.Dialect),
		UI: fileui.New(fileui.Config{Prefix: "/files", Style: "grid"}),
	}).Init())

	log.Fatal(r.Run("127.0.0.1:8080")) // open /register, then /files
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
```

Where to change what:

| You want to change | Place |
| --- | --- |
| Password, key, database, email, domain | `.env`, read by `app-kit` or a `ConfigFromEnv()` |
| What a module does, who is admin | `Config` of the `*-api` |
| Address, title, texts of a page | `Config` of the `*-ui` |
| Colors, font, corners of all pages | `themeui.Config{Theme: ...}` |
| Colors of one page | `CSS` in the `Config` of its `*-ui` |
| Places of the blocks | `layout.config`, made with `layout-module-app` on `/layout-dev` |

The same names in most modules:

| Field | Meaning |
| --- | --- |
| `Router` | where the pages and addresses go |
| `Auth` | your login, from `auth-api` |
| `DB`, `Dialect` | your database, from `db-connector` |
| `Admin` | who can manage it, like `perms.Require("users", "manage")` from `auth-perm` |
| `Prefix` | the address, like `/files` |
| `UI` | the pages, a `*-ui` module or your own |

- An empty field takes its default. `Init()` tells you which required field is missing.
- All fields of a module: open it in the menu, table **Config**.

## Quick start

Login, sign-up and a protected page:

```bash
go get github.com/SORNISITH/auth-api@latest
```

```go
package main

import (
	"log"

	authapi "github.com/SORNISITH/auth-api"
	"github.com/SORNISITH/auth-api/database/sqlstore"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	auth := authapi.New(authapi.Config{
		Router:     r,
		Database:   sqlstore.New(sqlstore.Config{DSN: "auth.db"}),
		SessionKey: []byte("change-me-to-32-random-characters"),
	})
	if err := auth.Init(); err != nil {
		log.Fatal(err)
	}
	r.GET("/me", auth.RequireAuth(), func(c *gin.Context) {
		user, _ := authapi.CurrentUser(c)
		c.JSON(200, gin.H{"email": user.Email})
	})
	log.Fatal(r.Run("127.0.0.1:8080")) // open /register
}
```

## Your first component

A component is a folder with one Go file: a `Config`, `New` and `Init`. Start with this and make it bigger later.

**1. Make the folders**

```bash
mkdir -p my-app/hello && cd my-app
go mod init my-app
go get github.com/gin-gonic/gin
```

**2. The component:** `hello/hello.go`

```go
package hello

import (
	"bytes"
	"errors"
	"html/template"
	"net/http"

	"github.com/gin-gonic/gin"
)

var page = template.Must(template.New("page").Parse(`<!doctype html>
<title>{{.Title}}</title>
<main>
  <section part="welcome">
    <h1>{{.Title}}</h1>
    <p>{{.Text}}</p>
  </section>
</main>`))

// Config: everything that people can change
type Config struct {
	Router gin.IRouter // required
	Prefix string      // "/hello" (default)
	Title  string      // "Hello" (default)
	Text   string
}

type Module struct{ config Config }

// New: puts in the defaults
func New(config Config) *Module {
	if config.Prefix == "" {
		config.Prefix = "/hello"
	}
	if config.Title == "" {
		config.Title = "Hello"
	}
	return &Module{config}
}

// Init: checks the config and adds the page
func (m *Module) Init() error {
	if m.config.Router == nil {
		return errors.New("hello: Router is required")
	}
	var html bytes.Buffer
	if err := page.Execute(&html, m.config); err != nil {
		return err
	}
	m.config.Router.GET(m.config.Prefix, func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", html.Bytes())
	})
	return nil
}
```

**3. Your app uses it, two times with other settings:** `main.go`

```go
package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"my-app/hello"
)

func main() {
	r := gin.Default()
	for _, config := range []hello.Config{
		{Router: r},
		{Router: r, Prefix: "/about", Title: "About us", Text: "We sell tea."},
	} {
		if err := hello.New(config).Init(); err != nil {
			log.Fatal(err)
		}
	}
	log.Fatal(r.Run("127.0.0.1:8080")) // open /hello and /about
}
```

**4. Start it:** `go run .`

What to add next, one at a time:

| You need | Add |
| --- | --- |
| Another setting | a field in `Config`, its default in `New`, `{{.Name}}` in the HTML |
| Only for people with a login | `Auth authapi.Authenticator` in `Config`, then `Router.GET(prefix, m.config.Auth.RequireAuth(), ...)` |
| Your own data | `DB *sql.DB` in `Config`, tables with `db-table` |
| Buttons, fields, product cards | `{{button "Save" "primary"}}` in the HTML, see `component-ui` |
| The colors of the app | `var(--nz-panel, #fff)` in your CSS, see `theme-ui` |
| A block that can be moved | `part="name"` in the HTML, see `layout-ui` |
| Pages and data in two modules | `hello-api` for the data, `hello-ui` for the pages |

No HTML by hand: draw the page in `ui-studio` and press "Export module". You get the same structure, ready to use.

## Extend it

Change the design:

```go
cfg.UI = authui.New(authui.Config{Style: authui.Style{Theme: "dark"}})
```

Use your own part, for example your own reset message sender:

```go
type MySender struct{}

func (MySender) SendPasswordReset(ctx context.Context, msg authapi.PasswordResetMessage) error {
	return sendMyMessage(msg.Email, msg.Link)
}

cfg.ResetNotifier = MySender{}
```

Build your own version of a ready part. It fits when it has the methods of the interface:

| Part | Your module must implement | Set it in |
| --- | --- | --- |
| Login pages | `authapi.Frontend` | `authapi.Config.UI` |
| User database, SQL or NoSQL | `authapi.Store` | `authapi.Config.Database` |
| JWT sessions, refresh, reset | also `SessionStore`, `RefreshSessionStore`, `PasswordResetStore` | same store |
| Google-style login | `authapi.OAuthProvider` | `authapi.Config.Providers` |
| Reset message sender | `authapi.PasswordResetNotifier` | `authapi.Config.ResetNotifier` |
| Whole login system | `authapi.Authenticator` | `authperm.Config.Auth` |
| Permissions | `authperm.Authorizer` | your own module config |
| User lookup for permissions | `authperm.UserDirectory` | `authperm.Config.Users` |
| Error pages | `errorui.UI` | `errorui.Config.UI` |
| Docs, not only Markdown | `func(source string) (string, error)` | `mdengine.Config.Render` |
| SQL database | any `*sql.DB` | `dbconnector.Config.DB` |

Let Go check it when you build:

```go
var _ authapi.Store = (*MyStore)(nil)
```

Write a new module that uses login:

```go
type Config struct {
	Router gin.IRouter
	Auth   authapi.Authenticator
}

type Module struct{ config Config }

func New(config Config) *Module { return &Module{config: config} }

func (m *Module) Init() error {
	if m.config.Router == nil || m.config.Auth == nil {
		return errors.New("feature: Router and Auth are required")
	}
	m.config.Router.GET("/feature", m.config.Auth.RequireAuth(), handleFeature)
	return nil
}
```

## Use another router

**Gin is recommended.** The modules are made for it: one router, no adapter, the smoothest way.

Already have an app on another router? Gin can run inside it. Know the disadvantages first:

| With another router | What it means |
| --- | --- |
| Gin is still installed | bigger program, more libraries to update |
| Two routers for each request | a little extra work; Fiber also converts every request |
| No `c.Param("id")` in `RequireOwner` | read the ID from `c.Request`, the way your router does it |
| Live streams (SSE) through Fiber | not tested |

```go
g := gin.New()
auth := authapi.New(authapi.Config{Router: g, Prefix: "/auth", Database: store, SessionKey: key})
if err := auth.Init(); err != nil {
	log.Fatal(err)
}

mux := http.NewServeMux()
mux.Handle("/auth/", g)
mux.Handle("/app/", authapi.Wrap(myHandler, auth.RequireAuth())) // login needed
```

| Router | Add the pages | Protect your handler |
| --- | --- | --- |
| `net/http` | `mux.Handle("/auth/", g)` | `mux.Handle("/app/", authapi.Wrap(h, auth.RequireAuth()))` |
| chi | `r.Handle("/auth/*", g)` | `r.Handle("/app/*", authapi.Wrap(h, auth.RequireAuth()))` |
| Echo | `e.Any("/auth/*", echo.WrapHandler(g))` | `e.Any("/app/*", echo.WrapHandler(authapi.Wrap(h, auth.RequireAuth())))` |
| Fiber | `f.All("/auth/*", adaptor.HTTPHandler(g))` | `f.All("/app/*", adaptor.HTTPHandler(authapi.Wrap(h, auth.RequireAuth())))` |

Read the user in your handler, on every router:

```go
user, ok := authapi.UserFromContext(r.Context())
```
