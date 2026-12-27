// Package nzmodules:
//
//	body, err := nzmodules.Page{Home: true, Modules: modules}.Render()
//	body, err := nzmodules.Page{Module: &module, Modules: modules}.Render()
//
// Custom: Page{Static: true, Base: "/nz-modules"}
package nzmodules

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"html/template"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	mdengine "github.com/SORNISITH/md-engine"
)

//go:embed web/site.html
var siteHTML string

//go:embed web/site.css
var siteCSS string

//go:embed web/site.js
var siteJS string

//go:embed web/draw.js
var drawJS string

// Icon [Public]: NZG icon as SVG, for GET /favicon.ico.
//
//go:embed web/icon.svg
var Icon []byte

//go:embed web/make.md
var makeMarkdown string

//go:embed web/faq.md
var faqMarkdown string

//go:embed web/start.md
var startMarkdown string

//go:embed web/sign-up.png
var signUpPicture []byte

//go:embed web/before.png
var beforePicture []byte

//go:embed web/after.png
var afterPicture []byte

// startPictures [Private]: pictures of web/start.md, they go into the page.
var startPictures = map[string][]byte{"sign-up.png": signUpPicture, "before.png": beforePicture, "after.png": afterPicture}

//go:embed web/home.md
var homeMarkdown string

// addURL [Private]: GitHub page that opens a pull request with a new module file.
func addURL(name string) string {
	return "https://github.com/SORNISITH/nz-modules/new/main?" + url.Values{
		"filename": {"modules/" + name + ".json"},
		"value":    {"{\n  \"module\": \"github.com/YOUR-NAME/" + name + "\",\n  \"version\": \"v0.1.0\"\n}\n"},
	}.Encode()
}

var siteTemplate = template.Must(template.New("site").Funcs(template.FuncMap{"official": Official, "groupIcon": groupIcon, "layer": layerOf}).Parse(siteHTML))

// Page [Public]: data of one page; no Home, Draw, Make, FAQ or Module gives the not found page.
type Page struct {
	Home bool
	// Draw: true -> the drawing editor
	Draw bool
	// Make: true -> how to make a module
	Make bool
	// FAQ: true -> why this project is made, and the usual questions
	FAQ     bool
	Module  *mdengine.Module
	Modules []mdengine.Module
	// Base: "/nz-modules" -> path before every link
	Base string
	// URL: "https://sornisith.github.io" -> full addresses for search engines and shared links
	URL string
	// TryURL: "http://127.0.0.1:7274/try/auth-api" -> button to a page where the module runs
	TryURL string
	// Static: true -> no test button, README files link to GitHub
	Static bool
	// Scale: 1.5 (default) -> size of everything, 0.5 to 3; small screens keep 1
	Scale float64
}

// section [Private]: one link under the open page in the left menu.
type section struct{ ID, Title string }

// menuItem [Private]: one module in the left menu; no Link gives only the name.
type menuItem struct {
	Name, Path    string
	Private, Link bool
	Group         string
}

// menu [Private]: returns the public modules, then the private ones.
func (p Page) menu(all map[string]Entry) []menuItem {
	var public, private []menuItem
	for _, m := range p.Modules {
		if !all[m.Name].Private {
			public = append(public, menuItem{Name: m.Name, Path: m.Path, Link: true, Group: groupOf(m.Name)})
		}
	}
	for name, e := range all {
		if e.Private {
			here := slices.ContainsFunc(p.Modules, func(m mdengine.Module) bool { return m.Name == name })
			private = append(private, menuItem{Name: name, Private: true, Link: here && !p.Static, Group: "Private"})
		}
	}
	// Stable: the names stay sorted inside a group.
	slices.SortStableFunc(public, func(a, b menuItem) int { return groupPlace(a.Group) - groupPlace(b.Group) })
	slices.SortFunc(private, func(a, b menuItem) int { return strings.Compare(a.Name, b.Name) })
	return append(public, private...)
}

// view [Private]: Page plus the values the template needs.
type view struct {
	Page
	Title    string
	Sections []section
	Readme   template.HTML
	AddURL   string
	Drawings []drawing
	Menu     []menuItem
	Auto     bool
	DrawURL  string
	Part     string
	Versions []mdengine.Module
	CSS      template.CSS
	JS       template.JS
	DrawJS   template.JS
	Entries  map[string]Entry
	Icon     template.URL
	Sockets  []socket
	Config   configModel
	Example  *Example
	Start    template.HTML
	Board    []boardGroup
}

// boardGroup [Private]: one title of the menu with the settings of its modules.
type boardGroup struct {
	Title   string
	Modules []configModel
}

// board [Private]: returns the settings of every module, in the order of the menu; apps have none.
func (p Page) board(menu []menuItem) []boardGroup {
	var groups []boardGroup
	for _, item := range menu {
		at := slices.IndexFunc(p.Modules, func(m mdengine.Module) bool { return m.Name == item.Name })
		if !item.Link || at < 0 || strings.HasSuffix(item.Name, "-app") && layerOf(item.Name) == "L4 App" {
			continue
		}
		if len(groups) == 0 || groups[len(groups)-1].Title != item.Group {
			groups = append(groups, boardGroup{Title: item.Group})
		}
		last := &groups[len(groups)-1]
		last.Modules = append(last.Modules, configOf(p.Modules[at]))
	}
	return groups
}

// Render [Public]: returns the page as HTML.
func (p Page) Render() ([]byte, error) {
	if p.Scale == 0 {
		p.Scale = 1.5
	}
	if !(p.Scale >= 0.5 && p.Scale <= 3) {
		return nil, errors.New("nz-modules: Scale must be 0.5 to 3")
	}
	all := entries()
	v := view{Page: p, Sockets: sockets, Menu: p.menu(all), AddURL: addURL("my-module"), CSS: template.CSS(siteCSS), JS: template.JS(siteJS), Icon: template.URL("data:image/svg+xml," + url.PathEscape(string(Icon)))}
	switch {
	case p.Home:
		start, err := mdengine.RenderMarkdown(startMarkdown)
		if err != nil {
			return nil, err
		}
		home, err := mdengine.RenderMarkdown(homeMarkdown)
		if err != nil {
			return nil, err
		}
		start, v.Sections = readmeSections(start)
		for name, picture := range startPictures {
			start = strings.Replace(start, `src="`+name+`"`, `src="data:image/png;base64,`+base64.StdEncoding.EncodeToString(picture)+`"`, 1)
		}
		home, more := readmeSections(home)
		v.Start, v.Readme = template.HTML(folds(start)), template.HTML(folds(home))
		v.Drawings = drawings(graphs, p.Modules, p.Base)
		v.Board = p.board(v.Menu)
		v.Sections = slices.Concat([]section{{"monolith", "Modular by design"}, {"architecture", "Architecture"}, {"configuration", "Foundation"}}, v.Sections, more, []section{{"inside", "How it works inside"}, {"board", "All settings"}, {"add", "Add your module"}})
	case p.Draw:
		v.Title, v.DrawJS, v.Entries = "Draw architecture", template.JS(drawJS), all
	case p.FAQ, p.Make:
		title, source := "FAQ", faqMarkdown
		if p.Make {
			title, source = "How modules connect", makeMarkdown
		}
		text, err := mdengine.RenderMarkdown(source)
		if err != nil {
			return nil, err
		}
		v.Title = title
		text, v.Sections = readmeSections(plugChips(text))
		if p.Make {
			v.Sections = append([]section{{"ways", "3 ways to connect"}}, v.Sections...)
		}
		v.Readme = template.HTML(text)
	case p.Module != nil:
		v.Title = p.Module.Name
		var readme string
		readme, v.Sections = readmeSections(p.Module.ReadmeHTML)
		g := all[p.Module.Name].Architecture
		v.DrawURL = p.Base + "/draw#" + p.Module.Name
		if g == nil {
			if g = autoArchitecture(*p.Module, p.Modules); g != nil {
				source, err := json.Marshal(Entry{Module: p.Module.Path, Version: p.Module.Version, Architecture: g})
				if err != nil {
					return nil, err
				}
				v.Auto, v.DrawURL = true, p.Base+"/draw#"+url.PathEscape(string(source))
			}
		}
		if g != nil {
			g.Name = p.Module.Name
			v.Drawings = drawings([]Graph{*g}, p.Modules, p.Base)
			v.Sections = append([]section{{"architecture", "Architecture"}}, v.Sections...)
		}
		if v.Config = configOf(*p.Module); len(v.Config.Settings) > 0 {
			at := len(v.Drawings)
			v.Sections = slices.Insert(v.Sections, at, section{"config", "Settings"})
			if example, ok := ExampleOf(*p.Module, p.Modules); ok {
				v.Example = &example
			}
		}
		v.Readme = p.readmeHTML(readme)
		if v.Part = family(p.Module.Name); v.Part != "" {
			v.AddURL = addURL(v.Part + "-yourname")
			v.Versions = versionsOf(v.Part, p.Modules)
			v.Sections = append(v.Sections, section{"versions", "Versions"})
		}
		if len(p.Module.Endpoints) > 0 {
			v.Sections = append(v.Sections, section{"test-endpoints", "Endpoints"})
		}
		v.Sections = append(v.Sections, section{"source-structure", "Source structure"})
	default:
		v.Title = "Not found"
	}
	var output bytes.Buffer
	err := siteTemplate.Execute(&output, v)
	return output.Bytes(), err
}

// Official [Public]: reports whether SORNISITH owns the module.
func Official(modulePath string) bool {
	return strings.HasPrefix(modulePath, "github.com/SORNISITH/")
}

var (
	readmeHeading = regexp.MustCompile(`(?s)<h2>(.*?)</h2>`)
	htmlTag       = regexp.MustCompile(`<[^>]*>`)
	notSlug       = regexp.MustCompile(`[^a-z0-9]+`)
)

// readmeSections [Private]: adds an ID to every h2 and returns them as menu links.
func readmeSections(source string) (string, []section) {
	var sections []section
	source = readmeHeading.ReplaceAllStringFunc(source, func(tag string) string {
		inner := readmeHeading.FindStringSubmatch(tag)[1]
		title := html.UnescapeString(htmlTag.ReplaceAllString(inner, ""))
		id := "readme-" + strings.Trim(notSlug.ReplaceAllString(strings.ToLower(title), "-"), "-")
		for _, s := range sections {
			if s.ID == id {
				id = fmt.Sprintf("%s-%d", id, len(sections)+1)
				break
			}
		}
		sections = append(sections, section{id, title})
		return `<h2 id="` + id + `">` + inner + `</h2>`
	})
	return source, sections
}

var plugLine = regexp.MustCompile(`<p>Plugs: ([^<]*)</p>`)

// plugChips [Private]: draws a line like "Plugs: Router, Login" in the colors of the sockets.
func plugChips(source string) string {
	return plugLine.ReplaceAllStringFunc(source, func(line string) string {
		out := `<p class="chips">`
		for _, title := range strings.Split(plugLine.FindStringSubmatch(line)[1], ", ") {
			color := ownSocket.Color
			for _, s := range sockets {
				if s.Title == title {
					color = s.Color
				}
			}
			out += `<b style="--c:` + color + `">` + title + `</b>`
		}
		return out + "</p>"
	})
}

var foldHeading = regexp.MustCompile(`(?s)<h2( id="[^"]*")>(.*?)</h2>`)

// folds [Private]: puts every h2 with its text in a closed part.
func folds(source string) string {
	source = foldHeading.ReplaceAllString(source, "</details><details$1><summary>$2</summary>")
	if source = strings.TrimSpace(source); !strings.HasPrefix(source, "</details>") {
		return source
	}
	return strings.TrimPrefix(source, "</details>") + "</details>"
}

var readmeLink = regexp.MustCompile(`(<(img|a)\b[^>]*\b(?:src|href)=")([^"]+)(")`)

// readmeHTML [Private]: rewrites relative README links to module assets or GitHub.
func (p Page) readmeHTML(source string) template.HTML {
	return template.HTML(readmeLink.ReplaceAllStringFunc(source, func(tag string) string {
		parts := readmeLink.FindStringSubmatch(tag)
		link, err := url.Parse(html.UnescapeString(parts[3]))
		if err != nil || link.Scheme != "" || link.Host != "" || !filepath.IsLocal(link.Path) {
			return tag
		}
		path := (&url.URL{Path: filepath.ToSlash(filepath.Clean(link.Path))}).EscapedPath()
		switch ext := strings.ToLower(filepath.Ext(link.Path)); {
		case p.Static && parts[2] == "img":
			path = strings.Replace(p.Module.RepoURL, "https://github.com/", "https://raw.githubusercontent.com/", 1) + "/" + p.Module.Version + "/" + path
		case p.Static:
			path = p.Module.RepoURL + "/blob/" + p.Module.Version + "/" + path
		case ext == ".png" || ext == ".jpg" || ext == ".jpeg" || ext == ".webp" || ext == ".svg" || ext == ".md":
			path = p.Base + "/modules/" + url.PathEscape(p.Module.Name) + "/assets/" + path
		default:
			return tag
		}
		return parts[1] + template.HTMLEscapeString(path) + parts[4]
	}))
}
