package nzmodules

import (
	"strings"
	"testing"

	mdengine "github.com/SORNISITH/md-engine"
)

func TestReadmeLinks(t *testing.T) {
	module := &mdengine.Module{Name: "demo", RepoURL: "https://github.com/you/demo", Version: "v1.2.3"}
	source := `<img src="a b.png"><a href="docs/x.md">x</a><a href="#top">t</a><a href="https://example.com/y">y</a><a href="../../z.md">z</a>`
	for want, page := range map[string]Page{
		`<img src="https://raw.githubusercontent.com/you/demo/v1.2.3/a%20b.png"><a href="https://github.com/you/demo/blob/v1.2.3/docs/x.md">x</a><a href="#top">t</a><a href="https://example.com/y">y</a><a href="../../z.md">z</a>`: {Module: module, Static: true},
		`<img src="/modules/demo/assets/a%20b.png"><a href="/modules/demo/assets/docs/x.md">x</a><a href="#top">t</a><a href="https://example.com/y">y</a><a href="../../z.md">z</a>`:                                                 {Module: module},
	} {
		if got := string(page.readmeHTML(source)); got != want {
			t.Errorf("static=%v:\n got %s\nwant %s", page.Static, got, want)
		}
	}
}

func TestStaticPages(t *testing.T) {
	modules := []mdengine.Module{
		{Name: "auth-api", Path: "github.com/SORNISITH/auth-api"},
		{Name: "demo", Path: "github.com/you/demo", Endpoints: []mdengine.Endpoint{{Method: "GET", Path: "/x", ExpectStatus: 200}}},
	}
	home, err := Page{Home: true, Modules: modules, Base: "/base", Static: true}.Render()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`href="/base/modules/demo"`, "<small>community</small>", "filename=modules%2Fmy-module.json", `id="readme-quick-start"`} {
		if !strings.Contains(string(home), want) {
			t.Errorf("home: missing %s", want)
		}
	}
	page, err := Page{Module: &modules[1], Modules: modules, Base: "/base", Static: true}.Render()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(page), `id="run-tests"`) || strings.Contains(string(page), `href="/x"`) {
		t.Error("static page has live test controls")
	}
}
