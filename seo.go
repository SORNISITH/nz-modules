package nzmodules

import (
	_ "embed"
	"html"
	"html/template"
	"regexp"
	"strings"
)

// siteName [Private]: name of the website.
const siteName = "NZ GO MODULE"

// Cover [Public]: picture of a shared link, 1200x630, at {Base}/cover.png.
//
//go:embed web/cover.png
var Cover []byte

// Angkor [Public]: picture beside the logo, at {Base}/angkor.svg.
//
//go:embed web/angkor.svg
var Angkor []byte

// seo [Private]: what search engines and shared links show.
type seo struct {
	Title, Text, Address, Cover string
	Data                        map[string]any
}

var (
	readmeTitle = regexp.MustCompile(`(?s)<h1[^>]*>(.*?)</h1>`)
	readmeText  = regexp.MustCompile(`(?s)</h1>\s*<p>(.*?)</p>`)
)

// plain [Private]: the first match as text without HTML.
func plain(find *regexp.Regexp, source string) string {
	found := find.FindStringSubmatch(source)
	if found == nil {
		return ""
	}
	return strings.Join(strings.Fields(html.UnescapeString(htmlTag.ReplaceAllString(found[1], ""))), " ")
}

// short [Private]: cuts a text after a word, search engines show about 160 letters.
func short(text string) string {
	if letters := []rune(text); len(letters) > 160 {
		text = string(letters[:157])
		if at := strings.LastIndex(text, " "); at > 0 {
			text = text[:at]
		}
		text = strings.TrimRight(text, " ,.:;") + "..."
	}
	return text
}

// Path [Public]: address of the page after Base, "" for the not found page.
func (p Page) Path() string {
	switch {
	case p.Home:
		return "/"
	case p.Draw:
		return "/draw/"
	case p.Make:
		return "/make/"
	case p.FAQ:
		return "/faq/"
	case p.Module != nil:
		return "/modules/" + p.Module.Name + "/"
	}
	return ""
}

// seo [Private]: title and text of the page.
func (p Page) seo() seo {
	s := seo{Title: "Page not found"}
	kind := "WebPage"
	switch {
	case p.Home:
		kind = "WebSite"
		s.Title, s.Text = "Ready Go modules for login, payments, files and email", "Free Go (Golang) modules for web apps with Gin: login, roles, payments, file uploads, email and admin pages. Take the parts you need, run them as one app."
	case p.Draw:
		s.Title, s.Text = "Draw the architecture of a Go app", "Draw the architecture of your Go module or web app in the browser with drag and drop, and download it as a file. Free, no account."
	case p.Make:
		s.Title, s.Text = "How Go modules connect in a modular monolith", "How to build a Go web app from modules: New(Config) and Init, interfaces between modules, and 4 rules to make your own module for Gin."
	case p.FAQ:
		s.Title, s.Text = "FAQ about the Go modules", "Questions about the free Go modules of "+siteName+": why they are made, what a modular monolith is, databases, licenses and how to start."
	case p.Module != nil:
		kind = "SoftwareSourceCode"
		s.Title, s.Text = plain(readmeTitle, p.Module.ReadmeHTML), short(plain(readmeText, p.Module.ReadmeHTML))
		if s.Title == "" {
			s.Title = p.Module.Name + ": Go module"
		}
	}
	s.Title += " | " + siteName
	if p.URL == "" || p.Path() == "" {
		return s
	}
	s.Address, s.Cover = p.URL+p.Base+p.Path(), p.URL+p.Base+"/cover.png"
	s.Data = map[string]any{"@context": "https://schema.org", "@type": kind, "name": siteName, "url": s.Address, "description": s.Text}
	if p.Module != nil {
		s.Data["name"], s.Data["codeRepository"], s.Data["programmingLanguage"], s.Data["version"] = p.Module.Name, p.Module.RepoURL, "Go", p.Module.Version
	}
	return s
}

// SEO [Private]: used by the page.
func (v view) SEO() seo { return v.seo() }

// Sitemap [Public]: sitemap.xml with the address of every page.
func Sitemap(addresses []string) []byte {
	out := `<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n"
	for _, address := range addresses {
		out += "<url><loc>" + template.HTMLEscapeString(address) + "</loc></url>\n"
	}
	return []byte(out + "</urlset>\n")
}
