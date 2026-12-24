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
	"fmt"
	"html"
	"html/template"
	"net/url"
	"path/filepath"
	"regexp"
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

//go:embed web/home.md
var homeMarkdown string

// addURL [Private]: GitHub page that opens a pull request with a new module file.
func addURL(name string) string {
	return "https://github.com/SORNISITH/nz-modules/new/main?" + url.Values{
		"filename": {"modules/" + name + ".json"},
		"value":    {"{\n  \"module\": \"github.com/YOUR-NAME/" + name + "\",\n  \"version\": \"v0.1.0\"\n}\n"},
	}.Encode()
}

var siteTemplate = template.Must(template.New("site").Funcs(template.FuncMap{"official": Official}).Parse(siteHTML))

// Page [Public]: data of one page; no Home, Draw or Module gives the not found page.
type Page struct {
	Home bool
	// Draw: true -> the drawing editor
	Draw    bool
	Module  *mdengine.Module
	Modules []mdengine.Module
	// Base: "/nz-modules" -> path before every link
	Base string
	// Static: true -> no test button, README files link to GitHub
	Static bool
}

// section [Private]: one link under the open page in the left menu.
type section struct{ ID, Title string }

// view [Private]: Page plus the values the template needs.
type view struct {
	Page
	Title    string
	Sections []section
	Readme   template.HTML
	AddURL   string
	Drawings []drawing
	Part     string
	Versions []mdengine.Module
	CSS      template.CSS
	JS       template.JS
	DrawJS   template.JS
	Entries  map[string]Entry
}

// Render [Public]: returns the page as HTML.
func (p Page) Render() ([]byte, error) {
	v := view{Page: p, AddURL: addURL("my-module"), CSS: template.CSS(siteCSS), JS: template.JS(siteJS)}
	switch {
	case p.Home:
		home, err := mdengine.RenderMarkdown(homeMarkdown)
		if err != nil {
			return nil, err
		}
		home, v.Sections = readmeSections(home)
		v.Readme = template.HTML(home)
		v.Drawings = drawings(graphs, p.Modules, p.Base)
		v.Sections = append(append([]section{{"architecture", "Architecture"}}, v.Sections...), section{"add", "Add your module"})
	case p.Draw:
		v.Title, v.DrawJS, v.Entries = "Draw architecture", template.JS(drawJS), entries()
	case p.Module != nil:
		v.Title = p.Module.Name
		var readme string
		readme, v.Sections = readmeSections(p.Module.ReadmeHTML)
		if g := entries()[p.Module.Name].Architecture; g != nil {
			g.Name = p.Module.Name
			v.Drawings = drawings([]Graph{*g}, p.Modules, p.Base)
			v.Sections = append([]section{{"architecture", "Architecture"}}, v.Sections...)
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
