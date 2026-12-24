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

func TestPrivateModules(t *testing.T) {
	modules := []mdengine.Module{{Name: "auth-api"}, {Name: "pdf-engine"}, {Name: "zeta"}}
	public, err := Page{Home: true, Static: true, Modules: modules}.Render()
	if err != nil {
		t.Fatal(err)
	}
	if text := string(public); strings.Contains(text, "/modules/pdf-engine") || !strings.Contains(text, `<span class="mod private" data-find="pdf-engine">`) || strings.Index(text, ">pdf-engine <") < strings.Index(text, ">zeta<") {
		t.Error("public site: a private module must be a gray name below the others")
	}
	own, err := Page{Home: true, Modules: modules}.Render()
	if err != nil || !strings.Contains(string(own), `<a class="mod private" href="/modules/pdf-engine"`) {
		t.Errorf("own app: the private module has no link: %v", err)
	}
	for source, ok := range map[string]bool{
		`{"module":"github.com/SORNISITH/x","private":true}`:                    true,
		`{"module":"github.com/SORNISITH/x","private":true,"version":"v0.1.0"}`: false,
		`{"module":"github.com/you/x","private":true}`:                          false,
	} {
		if _, err := ParseEntry([]byte(source)); (err == nil) != ok {
			t.Errorf("%s: %v", source, err)
		}
	}
}

func TestOfficialAndCommunityMarks(t *testing.T) {
	ours := mdengine.Module{Name: "auth-api", Path: "github.com/SORNISITH/auth-api", Version: "v0.1.0"}
	theirs := mdengine.Module{Name: "auth-api-mongo", Path: "github.com/someone/auth-api-mongo", Version: "v0.1.0"}
	for name, c := range map[string]struct {
		module     mdengine.Module
		want, deny string
	}{
		"official":  {ours, `class="by official"`, `class="by community"`},
		"community": {theirs, `class="by community"`, `class="by official"`},
	} {
		body, err := Page{Module: &c.module, Modules: []mdengine.Module{ours, theirs}, Static: true}.Render()
		if err != nil {
			t.Fatal(err)
		}
		sidebar, _, _ := strings.Cut(string(body), "</aside>")
		if strings.Contains(sidebar, "mark official") || !strings.Contains(sidebar, "SOR NISITH, Cambodia") {
			t.Errorf("%s: wrong sidebar", name)
		}
		if html := string(body); !strings.Contains(html, c.want) || strings.Contains(html, c.deny) || !strings.Contains(html, `rel="icon" type="image/svg+xml" href="data:image/svg&#43;xml,%3Csvg`) {
			t.Errorf("%s: wrong mark, footer or icon", name)
		}
	}
}
