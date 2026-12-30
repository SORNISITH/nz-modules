package nzmodules

import (
	"go/ast"
	"go/format"
	"go/token"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	mdengine "github.com/SORNISITH/md-engine"
)

// Example [Public]: code that starts one module, to copy.
type Example struct {
	Get, Imports, Code string
	In                 string // the module that a UI goes into: "file-api"
}

// specials [Private]: modules that start in another way.
var specials = map[string]string{
	"db-connector": "db, err := dbconnector.Open(context.Background(), dbconnector.Config{Dialect: \"sqlite\", DSN: \"app.db\"})\nif err != nil {\nlog.Fatal(err)\n}\n",
	"app-kit":      "kit, err := appkit.New(appkit.Config{Name: \"My app\"}) // reads .env\nif err != nil {\nlog.Fatal(err)\n}\nkit.Router.GET(\"/hello\", kit.Auth.RequireAuth(), func(c *gin.Context) { c.String(200, \"Hello\") })\n",
	"settings-api": "settings := settingsapi.New(settingsapi.Config{Router: r, Dev: true}) // Dev: only on your computer\nui := bookingui.Config{Title: \"My salon\"} // your own defaults\nif err := errors.Join(\nsettings.Read(\"booking-ui\", &ui), // one line for each module, before its New\nsettings.Init(), // last\n); err != nil {\nlog.Fatal(err)\n}\n",
	"phone-api": "bot := telegramapi.New(telegramapi.Config{Token: os.Getenv(\"TELEGRAM_BOT_TOKEN\"), DB: db.DB, Dialect: string(db.Dialect)}) // from @BotFather\nif err := bot.Init(); err != nil {\nlog.Fatal(err)\n}\n" +
		"phone := phoneapi.New(phoneapi.Config{\nRouter: r, // gin.Default()\nDB: db.DB, // from db-connector\nDialect: string(db.Dialect),\nName: \"My app\",\nBot: bot, // sends the code for free\n})\nif err := phone.Init(); err != nil {\nlog.Fatal(err)\n}\n// then: authapi.Config{Providers: []authapi.Provider{phone}}\n",
	"error-ui": "if err := errorui.New(errorui.Config{\nRouter: r, // *gin.Engine\n}).Init(); err != nil {\nlog.Fatal(err)\n}\n",
	"layout-module-app": "layout := layoutui.New(layoutui.Config{Router: r, File: \"layout.config\"}) // before the modules with pages\nif err := layout.Init(); err != nil {\nlog.Fatal(err)\n}\n" +
		"if err := layoutmoduleapp.New(layoutmoduleapp.Config{\nRouter: r, // *gin.Engine\nLayout: layout, // from layout-ui\nDev: true, // only on your computer\n}).Init(); err != nil {\nlog.Fatal(err)\n}\n",
}

// fieldCode [Private]: values that the type does not tell.
var fieldCode = map[string]string{
	"apikey-api.Scopes":  `map[string]string{"/api/notes": "notes"}`,
	"auth-api.Database":  "sqlstore.New(sqlstore.Config{DB: db.DB, Dialect: sqlstore.Dialect(db.Dialect)})",
	"export-api.Exports": `[]exportapi.Export{{Name: "orders", Columns: []string{"customer", "total"}, Rows: func(_ context.Context, _ authapi.User, add func(...any) error) error { return add("Dara", 12.5) }}}`,
	"import-api.Columns": `[]importapi.Column{{Key: "name"}, {Key: "phone"}}`,
	"layout-ui.File":     `"layout.config"`,
	"mail-api.From":      `"My shop <shop@example.com>"`,
	"mail-api.Host":      `os.Getenv("SMTP_HOST")`,
	"mail-api.Password":  `os.Getenv("SMTP_PASSWORD")`,
	"mail-api.Username":  `os.Getenv("SMTP_USERNAME")`,
	"pos-ui.Products":    `func(context.Context) ([]posui.Product, error) { return []posui.Product{{ID: "tea", Name: "Tea", Price: 150}}, nil }`,
	"support-me.PayPal":  `"name"`,
	"lang-api.Files":     `os.DirFS("locales")`,
	"pay-api.Products":   `map[string]payapi.Product{"pro": {Price: "price_123", Subscription: true}}`,
	"pay-api.Provider":   "payapi.StripeFromEnv()",
	"webhook-api.Jobs":   `jobapi.New(jobapi.Config{DB: db.DB, Dialect: string(db.Dialect)})`,
}

// fieldNote [Private]: comments of fieldCode.
var fieldNote = map[string]string{
	"lang-api.Files":   "a folder with en.json, km.json",
	"pay-api.Provider": "STRIPE_KEY and STRIPE_WEBHOOK_SECRET in .env",
}

// packages [Private]: imports of the examples that are not a module.
var packages = map[string]string{
	"context": `"context"`, "errors": `"errors"`, "bookingui": `bookingui "github.com/SORNISITH/booking-ui"`, "fs": `"io/fs"`, "log": `"log"`, "os": `"os"`, "time": `"time"`,
	"gin": `"github.com/gin-gonic/gin"`, "sqlstore": `"github.com/SORNISITH/auth-api/database/sqlstore"`,
	"telegramapi": `telegramapi "github.com/SORNISITH/telegram-api"`,
	"jobapi":      `jobapi "github.com/SORNISITH/job-api"`,
	"authapi":     `authapi "github.com/SORNISITH/auth-api"`, "layoutui": `layoutui "github.com/SORNISITH/layout-ui"`,
}

var (
	usedPackage = regexp.MustCompile(`\b([a-z]\w*)\.[A-Z]`)
	goComment   = regexp.MustCompile(`(?m)(^|\s)// .*`)
	quotedValue = regexp.MustCompile(`"[^"]*"`)
	initMethod  = regexp.MustCompile(`(?m)^func \(\w* ?\*?\w+\) Init\(\) error`)
	secretField = regexp.MustCompile(`(Password|Secret|Token|Keys?)$`)
)

// ExampleOf [Public]: writes the code from the Config of a module; ok is false for a module without a Config.
func ExampleOf(m mdengine.Module, all []mdengine.Module) (example Example, ok bool) {
	if m.Dir == "" || strings.HasSuffix(m.Name, "-app") && specials[m.Name] == "" {
		return example, false
	}
	pkg, config, _ := parseConfig(m.Dir)
	names := map[string]string{pkg: pkg + ` "` + m.Path + `"`}
	code := specials[m.Name]
	paths := []string{m.Path}
	if code == "" {
		if config == nil {
			return example, false
		}
		main, ui := m, ""
		// a UI goes into its api, so the example starts the api
		if base, isUI := strings.CutSuffix(m.Name, "-ui"); isUI {
			for _, other := range all {
				if other.Dir == "" || other.Name != base && other.Name != base+"-api" {
					continue
				}
				if apiPkg, apiConfig, _ := parseConfig(other.Dir); hasFrontend(apiConfig) {
					ui = pkg + ".New(" + pkg + ".Config{})"
					main, pkg, config, example.In = other, apiPkg, apiConfig, other.Name
					names[pkg] = pkg + ` "` + main.Path + `"`
					paths = append(paths, main.Path)
				}
			}
		}
		code = startCode(main, pkg, config, ui)
	}
	formatted, err := format.Source([]byte("package main\n\nfunc main() {\n" + code + "}\n"))
	if err != nil {
		return example, false
	}
	_, body, _ := strings.Cut(string(formatted), "func main() {\n")
	for line := range strings.Lines(strings.TrimSuffix(body, "}\n")) {
		example.Code += strings.TrimPrefix(line, "\t")
	}
	var std, other []string
	for _, use := range usedPackage.FindAllStringSubmatch(goComment.ReplaceAllString(example.Code, ""), -1) {
		line := names[use[1]]
		if line == "" {
			line = packages[use[1]]
		}
		if line == "" || slices.Contains(std, line) || slices.Contains(other, line) {
			continue
		}
		if strings.Contains(line, ".") {
			other = append(other, line)
		} else {
			std = append(std, line)
		}
	}
	slices.Sort(std)
	slices.Sort(other)
	example.Imports = strings.Join(append(std, other...), "\n")
	example.Get = "go get " + strings.Join(paths, "@latest ") + "@latest"
	return example, true
}

// hasFrontend [Private]: reports whether a Config takes pages.
func hasFrontend(config *ast.StructType) bool {
	if config == nil {
		return false
	}
	return slices.ContainsFunc(config.Fields.List, func(f *ast.Field) bool {
		name, ok := f.Type.(*ast.Ident)
		return ok && name.Name == "Frontend" && len(f.Names) == 1 && f.Names[0].Name == "UI"
	})
}

// startCode [Private]: writes New and Init with the fields you must give and the usual sockets.
func startCode(m mdengine.Module, pkg string, config *ast.StructType, ui string) string {
	var fields strings.Builder
	model := configOf(m)
	for _, field := range config.Fields.List {
		for _, id := range field.Names {
			at := slices.IndexFunc(model.Settings, func(s setting) bool { return s.Name == id.Name })
			if at < 0 {
				continue
			}
			if value, note := fieldValue(m.Name, pkg, field.Type, model.Settings[at], ui); value != "" {
				fields.WriteString(id.Name + ": " + value + ",")
				if note != "" {
					fields.WriteString(" // " + note)
				}
				fields.WriteString("\n")
			}
		}
	}
	name := strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(pkg, "api"), "ui"), "engine")
	if m.Name == "auth-perm" {
		name = "perms"
	} else if token.IsKeyword(name) {
		name += "s"
	}
	start := pkg + ".New(" + pkg + ".Config{\n" + fields.String() + "})\n"
	if !hasInit(m.Dir) {
		return name + " := " + start + "_ = " + name + " // give it to its api: Config{UI: " + name + "}\n"
	}
	return name + " := " + start + "if err := " + name + ".Init(); err != nil {\nlog.Fatal(err)\n}\n"
}

// hasInit [Private]: reports whether the package has an Init method.
func hasInit(dir string) bool {
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	return slices.ContainsFunc(files, func(file string) bool {
		source, err := os.ReadFile(file)
		return err == nil && initMethod.Match(source)
	})
}

// fieldValue [Private]: returns the code and the comment of one field, "" = leave it out.
func fieldValue(module, pkg string, t ast.Expr, s setting, ui string) (value, note string) {
	typeName := goType(pkg, t)
	switch {
	case s.Name == "Router":
		return "r", "gin.Default()"
	case s.Name == "DB" && typeName == "*sql.DB":
		return "db.DB", "from db-connector"
	case s.Name == "Dialect":
		return "string(db.Dialect)", ""
	case s.Name == "Auth" && typeName == "authapi.Authenticator":
		return "auth", "from auth-api"
	case s.Name == "Admin" && typeName == "gin.HandlerFunc":
		return `perms.Require("` + strings.TrimSuffix(module, "-api") + `", "manage")`, "from auth-perm: who may manage it"
	case s.Name == "Dev" && typeName == "bool":
		return "true", "only on your computer"
	case s.Name == "UI" && ui != "":
		return ui, "the pages"
	case fieldCode[module+"."+s.Name] != "":
		return fieldCode[module+"."+s.Name], fieldNote[module+"."+s.Name]
	case s.Need != "must" && !strings.Contains(s.Note, "required with Router"):
		return "", ""
	}
	env := `os.Getenv("` + strings.ToUpper(strings.TrimSuffix(strings.TrimSuffix(module, "-api"), "-ui")) + "_" + strings.ToUpper(s.Name) + `")`
	switch t := t.(type) {
	case *ast.FuncType:
		return typeName + " {\npanic(\"write me\")\n}", ""
	case *ast.ArrayType:
		if typeName == "[]byte" {
			if s.Name == "SessionKey" {
				env = `os.Getenv("SESSION_KEY")`
			}
			return "[]byte(" + env + ")", "32 random characters, in .env"
		}
	case *ast.Ident:
		if t.Name == "string" && secretField.MatchString(s.Name) {
			return env, "in .env"
		} else if t.Name == "string" {
			if value = quotedValue.FindString(s.Note); value == "" {
				value = `"..."`
			}
			return value, ""
		}
	}
	return "", ""
}

// goType [Private]: writes a type as another package sees it.
func goType(pkg string, t ast.Expr) string {
	list := func(fields *ast.FieldList, names bool) string {
		var out []string
		if fields == nil {
			return ""
		}
		for _, f := range fields.List {
			one := goType(pkg, f.Type)
			if names {
				var all []string
				for _, id := range f.Names {
					all = append(all, id.Name)
				}
				one = strings.TrimSpace(strings.Join(all, ", ") + " " + one)
			}
			out = append(out, one)
			for i := 1; !names && i < len(f.Names); i++ {
				out = append(out, one)
			}
		}
		return strings.Join(out, ", ")
	}
	switch t := t.(type) {
	case *ast.Ident:
		if t.IsExported() {
			return pkg + "." + t.Name
		}
		return t.Name
	case *ast.SelectorExpr:
		return t.X.(*ast.Ident).Name + "." + t.Sel.Name
	case *ast.StarExpr:
		return "*" + goType(pkg, t.X)
	case *ast.ArrayType:
		return "[]" + goType(pkg, t.Elt)
	case *ast.Ellipsis:
		return "..." + goType(pkg, t.Elt)
	case *ast.MapType:
		return "map[" + goType(pkg, t.Key) + "]" + goType(pkg, t.Value)
	case *ast.FuncType:
		results := list(t.Results, false)
		if strings.Contains(results, ", ") {
			results = "(" + results + ")"
		}
		return strings.TrimSpace("func(" + list(t.Params, true) + ") " + results)
	}
	return "any"
}

// GoHTML [Public]: the code with colors.
func (e Example) GoHTML(code string) (template.HTML, error) {
	out, err := mdengine.RenderMarkdown("```go\n" + strings.TrimSpace(code) + "\n```\n")
	return template.HTML(out), err
}
