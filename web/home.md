## It doesn't work

Read the last line in the terminal. It starts with the name of the module that has the problem.

| You see | It means | Do this |
| --- | --- | --- |
| `file-api: Router, Auth and DB are required` | a socket is empty | give all of them in `fileapi.Config{...}` |
| `undefined: auth` | you use it before you made it | order: database, login, then the others |
| `no required module provides package ...` | a module is not downloaded | `go mod tidy` |
| `imported and not used` | an import is too much | delete that line |
| `declared and not used: x` | you made `x` and never use it | use it or delete it |
| `SessionKey must be at least 32 bytes` | the key is too short | `openssl rand -hex 32` makes one |
| `file-ui has no setting "Titel"` | a spelling mistake in `app.config` | the message lists the right names |
| `this app does not read "file"` | wrong module name in `app.config` | the message lists the right names |
| `app.config: invalid character '}'` | a comma after the last line | delete the comma |
| `address already in use` | the app runs already | stop the other one with Ctrl+C |
| `handlers are already registered for path` | the same module two times | another `Prefix`, or delete one |
| I changed `app.config`, nothing happens | the app still has the old settings | start it again |

## My computer or online

| | My computer | Online |
| --- | --- | --- |
| Address | `http://localhost:8080` | `https://shop.example.com`, `DOMAIN` in `.env` |
| `/settings-dev`, `/layout-dev` | open | off |
| `app.config` | the file, start the app again | inside the program, deploy again |
| Database | a file, or PostgreSQL in Docker | PostgreSQL, or a file for a small app |
| Emails | written in the terminal | need `SMTP_*` in `.env` |

This is how the ready apps work, for example `starter-app`. Before you go online, let the app check itself:

```bash
go run . check
```

You don't know what you can change? This shows every setting of your app, its value now and what it does:

```bash
go run . settings
```

You want another value online? Write it in the part `online` of `app.config`:

```json
{
  "file-api": {"MaxFiles": 10},
  "online": {
    "file-api": {"MaxFiles": 500}
  }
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
