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
