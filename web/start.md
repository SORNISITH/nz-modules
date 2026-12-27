## Your first 5 minutes

You make an app with accounts and file upload. You need [Go](https://go.dev/dl/), nothing else.

**1. Make a folder**

```bash
mkdir my-app
cd my-app
go mod init my-app
```

**2. Copy this into a new file `main.go`**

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
	settingsapi "github.com/SORNISITH/settings-api"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// the settings: app.config
	settings := settingsapi.New(settingsapi.Config{Router: r, Dev: true})

	// the database: a file, app.db
	db, err := dbconnector.Open(context.Background(), dbconnector.Config{
		Dialect: "sqlite",
		DSN:     "app.db",
	})
	check(err)

	// the login
	users := sqlstore.New(sqlstore.Config{
		DB:      db.DB,
		Dialect: sqlstore.Dialect(db.Dialect),
	})
	auth := authapi.New(authapi.Config{
		Router:     r,
		Database:   users,
		SessionKey: []byte("change-me-to-32-random-characters"),
	})
	check(auth.Init())

	// the upload page
	page := fileui.Config{Prefix: "/files", Title: "My files"}
	check(settings.Read("file-ui", &page))
	files := fileapi.New(fileapi.Config{
		Router:  r,
		Auth:    auth,
		DB:      db.DB,
		Dialect: string(db.Dialect),
		UI:      fileui.New(page),
	})
	check(files.Init())

	check(settings.Init())
	log.Fatal(r.Run("127.0.0.1:8080")) // open /register
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
```

**3. Start it**

```bash
go mod tidy
go run .
```

`go mod tidy` downloads the modules, only the first time. Now open <http://127.0.0.1:8080/register> and make an account:

![The sign-up page](sign-up.png)

Then open <http://127.0.0.1:8080/files> and upload a picture:

![The upload page with the title My files](before.png)

You see both pages? It works. Something else? Look at [It doesn't work](#readme-it-doesn-t-work).

## Change one thing

You want another title. No Go code needed:

1. Open <http://127.0.0.1:8080/settings-dev>.
2. Write `Photos of Dara` beside `Title`, then press **Save**.
3. Stop the app with Ctrl+C and start it again: `go run .`

![The same page with the title Photos of Dara](after.png)

The page made a file `app.config` for you. You can also change it by hand:

```json
{
  "file-ui": {
    "Title": "Photos of Dara"
  }
}
```

That is how you configure every module. Next: the four places where things are.
