package nzmodules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	mdengine "github.com/SORNISITH/md-engine"
)

func TestConfigOf(t *testing.T) {
	dir := t.TempDir()
	source := "package shop\n\ntype Config struct {\n\tPrefix string // \"/shop\" (default)\n\tRouter any // required\n\tAuth any // required with Router\n\tKey string // required: \"32 letters\"\n\tHost string\n\tOnSale func()\n\tOld int // Deprecated: use Key.\n\thidden int\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "shop.go"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	readme := "# shop\n\n### Config\n\n| Field | Type | Default |\n| --- | --- | --- |\n| `Host` | `string` | required, \"a\\|b\" |\n\n| `Prefix` | x | required |\n"
	show := func(c configModel) (out string) {
		for _, s := range c.Settings {
			out += s.Name + ":" + s.Need + ":" + s.Socket.Key + ":" + s.Note + "\n"
		}
		return out
	}
	want := "Router:must:router:" + sockets[0].Job + "\nKey:must:own:\"32 letters\"\nHost:must:own:\"a|b\"\nAuth:case:auth:required with Router\nPrefix::prefix:\"/shop\" (default)\nOnSale::events:\n"
	c := configOf(mdengine.Module{Name: "shop", Dir: dir, Readme: readme})
	if got := show(c); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if c.Has("router") != "must" || c.Has("prefix") != "can" || c.Has("db") != "" || len(c.Needed()) != 4 || len(c.Free()) != 2 || len(c.Own().Must) != 2 {
		t.Errorf("%+v", c)
	}
	if got := show(configOf(mdengine.Module{Name: "docs", Readme: readme})); got != "Host:must:own:\"a|b\"\n" {
		t.Error("only README: ", got)
	}
}

func TestSettingsOnPages(t *testing.T) {
	m := mdengine.Module{Name: "pay-api", Path: "github.com/SORNISITH/pay-api", Readme: "### Config\n\n| `DB` | x | required |\n| `Title` | x | none |\n"}
	home, err := Page{Home: true, Modules: []mdengine.Module{m, {Name: "blog-app"}, {Name: "db-table"}}}.Render()
	if err != nil {
		t.Fatal(err)
	}
	_, board, _ := strings.Cut(string(home), `id="board"`)
	for _, want := range []string{`/modules/pay-api#config"`, `need must`, "no Config"} {
		if !strings.Contains(board, want) {
			t.Error("board without ", want)
		}
	}
	if strings.Contains(board, "blog-app") || strings.Contains(string(home), "ZgotmplZ") {
		t.Error("an app in the board, or a blocked color")
	}
	page, err := Page{Module: &m, Modules: []mdengine.Module{m}}.Render()
	if err != nil || !strings.Contains(string(page), `id="config"`) || !strings.Contains(string(page), "1 optional, with a default") {
		t.Error("module page without settings", err)
	}
}

func TestOverviewStart(t *testing.T) {
	home, err := Page{Home: true}.Render()
	if err != nil {
		t.Fatal(err)
	}
	page, last := string(home), -1
	for _, id := range []string{"monolith", "architecture", "configuration", "more", "readme-your-first-5-minutes", "readme-change-one-thing", "readme-it-doesn-t-work", "inside", "board", "add"} {
		at := strings.Index(page, `id="`+id+`"`)
		if at <= last {
			t.Errorf("%s is missing or in the wrong place", id)
		}
		last = at
	}
	if strings.Count(page, "data:image/png;base64,") != len(startPictures) {
		t.Error("a picture of the first steps is missing")
	}
}

func TestFAQ(t *testing.T) {
	page, err := Page{FAQ: true, Static: true, Base: "/base"}.Render()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`href="/base/faq" class="active"`, `id="readme-why-go"`, `href="#readme-why-go"`, "And what is bad about it?"} {
		if !strings.Contains(string(page), want) {
			t.Error("FAQ without ", want)
		}
	}
}

func TestMakePage(t *testing.T) {
	page, err := Page{Make: true, Static: true, Base: "/base"}.Render()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`href="/base/make" class="active"`, `id="readme-4-rules"`, `href="#readme-the-plugs"`, `href="#ways"`, `id="ways"`, `>YOUR module</text>`, `<p class="chips"><b style="--c:#1f5fa8">Router</b><b style="--c:#e0661f">Login</b></p>`} {
		if !strings.Contains(string(page), want) {
			t.Error("page without ", want)
		}
	}
}

func TestFoundationShowsEveryPlug(t *testing.T) {
	for _, s := range sockets {
		if field, _, _ := strings.Cut(s.Plug, ":"); !strings.Contains(siteHTML, ">"+s.Title+"</text><text class=\"note\"") || !strings.Contains(siteHTML, ">"+field+": ") {
			t.Error("Foundation without ", s.Title)
		}
	}
}
