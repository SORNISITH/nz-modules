# nz-modules: list of Go modules and their website

Holds one small file per module and builds the public NZ GO MODULE website from them. Send a pull request to add your own module; it appears on the site after the merge.

![The configuration part of the site](settings.png)

| On the site | What you see |
| --- | --- |
| Overview, Architecture | how the modules work together |
| Overview, Foundation | what you plug into a module, and the four places to change things |
| Overview, More | a first app in 5 minutes, usual errors, your own module, L1 to L4 |
| Overview, All settings | one row for each module: what it needs, what is optional |
| Page of a module, Settings | its fields, read from its `Config` and the table in its README |

## Configuration

`modules/my-module.json`:

```json
{
  "module": "github.com/you/my-module",
  "version": "v0.1.0"
}
```

| Needed in your repo | Example |
| --- | --- |
| `go.mod` | `module github.com/you/my-module` |
| `README.md` | shown on the module page |
| `LICENSE` | MIT |
| version tag | `v0.1.0` |
| `endpoints.json` | optional |

Private module of the owner: a gray name in the menu, no page, nothing is downloaded:

```json
{"module": "github.com/SORNISITH/my-module", "private": true}
```

Optional drawing for your module page, in the same file. Make it with drag and drop on the `/draw` page, or write it. Without it, the site makes a basic one from `Config`, `endpoints.json` and `go.mod`:

```json
"architecture": {
  "note": "What it does and what you can change.",
  "frame": "my-module", "from": 1, "to": 2,
  "boxes": [
    {"col": 0, "row": 1, "kind": "out", "title": "Request", "text": "GET /x"},
    {"col": 1, "row": 1, "kind": "part", "title": "My part", "text": "what it does"},
    {"col": 2, "row": 1, "kind": "custom", "title": "Storage", "text": "Config.Store"}
  ],
  "lines": [[0, 1], [1, 2]]
}
```

| Key | Value |
| --- | --- |
| `col`, `row` | 0 to 5, 0 to 2 |
| `kind` | `out` = outside, `part` = inside your module, `custom` = people can change it, or a module name like `auth-api` |
| `title`, `text` | at most 16 and 20 letters |
| `lines` | box numbers, the first box is 0 |
| `from`, `to` | columns inside the frame |

Your settings on the site come from the code. Write the comments like this:

```go
type Config struct {
	Router gin.IRouter // required                      -> "you must give it"
	Auth   Auth        // required with Router          -> "in some cases"
	Prefix string      // "/foo" (default)              -> "optional"
}
```

- New part or another version of a ready part: both are welcome.
- Another version of a ready part: implement its interface, for example `authapi.Store`.
- File name = part + your name: `auth-api-mongo.json`, `router-fiber.json`, `cache-redis.json`. The drawings then show it.
- Pattern: `New(Config{...})`, then `Init() error`. No `log.Fatal`, no server start.
- New version: change `version` in a new pull request.
- Remove your module: delete its file in a new pull request.
- Your module keeps its own license and stays yours.
- Modules are only read, never run.

```bash
go run ./cmd/build modules/my-module.json           # check one file
go run ./cmd/build -out public -base /nz-modules    # build the site
go run ./cmd/build -out public -local ..            # build from local folders
```

### `nzmodules.Page`

| Field | Type | Default |
| --- | --- | --- |
| `Home` | `bool` | `false` |
| `Draw` | `bool` | `false`; `true` = drawing editor |
| `Make` | `bool` | `false`; `true` = how modules connect, and how to make one; text in `web/make.md` |
| `FAQ` | `bool` | `false`; `true` = why this project is made, text in `web/faq.md` |
| `Module` | `*mdengine.Module` | `nil`; no `Home`, `Draw`, `Make`, `FAQ` or `Module` = not found page |
| `Modules` | `[]mdengine.Module` | left menu and module list |
| `Base` | `string` | `""`; `"/nz-modules"` on GitHub Pages |
| `TryURL` | `string` | `""`; address of a page where the module runs = "Try it" button |
| `Static` | `bool` | `false`; `true` = no test button |
| `Scale` | `float64` | `1.5`; `1` = normal size, `0.5` to `3`; screens under 1000px always `1` |

## Custom

| Change | File |
| --- | --- |
| Overview text and examples | `web/home.md` |
| Overview drawings | `graphs.go` |
| Groups of the left menu | `groups.go`; a module without a group is under "More" |
| Module drawings | `modules/<name>.json`, editor `web/draw.js` |
| Page | `web/site.html` |
| Style | `web/site.css` |
| Icon | `web/icon.svg` |

## API

```go
func (p Page) Render() ([]byte, error)
func Official(modulePath string) bool
func ParseEntry(source []byte) (Entry, error)
var Icon []byte // SVG for GET /favicon.ico
```
