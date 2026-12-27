package nzmodules

import (
	"strings"
	"testing"

	mdengine "github.com/SORNISITH/md-engine"
)

func TestSEO(t *testing.T) {
	m := mdengine.Module{Name: "my-api", Path: "github.com/SORNISITH/my-api", RepoURL: "https://github.com/SORNISITH/my-api", Version: "v0.1.0",
		ReadmeHTML: "<h1>my-api: Orders &amp; more for Go</h1>\n<p>Saves <code>orders</code>. " + strings.Repeat("More words. ", 30) + "</p>"}
	page := func(p Page) string {
		p.Base, p.Static, p.Modules = "/nz-modules", true, []mdengine.Module{m}
		body, err := p.Render()
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	const site = "https://example.com"
	for want, p := range map[string]Page{
		`<title>my-api: Orders &amp; more for Go | NZ GO MODULE</title>`:                {Module: &m, URL: site},
		`<meta name="description" content="Saves orders. More words.`:                   {Module: &m, URL: site},
		`<link rel="canonical" href="https://example.com/nz-modules/modules/my-api/">`:  {Module: &m, URL: site},
		`"programmingLanguage":"Go"`:                                                    {Module: &m, URL: site},
		`<meta property="og:image" content="https://example.com/nz-modules/cover.png">`: {Home: true, URL: site},
		`<link rel="canonical" href="https://example.com/nz-modules/">`:                 {Home: true, URL: site},
		`<meta name="robots" content="noindex">`:                                        {URL: site},
	} {
		if !strings.Contains(page(p), want) {
			t.Error("missing", want)
		}
	}
	if strings.Contains(page(Page{Home: true}), "canonical") || strings.Contains(page(Page{Home: true, URL: site}), "noindex") {
		t.Error("canonical without URL, or the first page is hidden")
	}
	if text := short(strings.Repeat("word ", 60)); len(text) > 160 || !strings.HasSuffix(text, "word...") {
		t.Error(text)
	}
}
