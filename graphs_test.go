package nzmodules

import (
	"os"
	"strings"
	"testing"

	mdengine "github.com/SORNISITH/md-engine"
)

func TestGraphs(t *testing.T) {
	for _, g := range graphs {
		places := map[[2]float64]bool{}
		used := map[int]bool{}
		for _, w := range g.Wires {
			used[w[0]], used[w[1]] = true, true
		}
		for i, n := range g.Nodes {
			if len(n.Title) > 15 || len(n.Sub) > 20 {
				t.Errorf("%s: text of %q is too long for the box", g.Name, n.Title)
			}
			if places[[2]float64{n.Col, n.Row}] {
				t.Errorf("%s: %q covers another box", g.Name, n.Title)
			}
			places[[2]float64{n.Col, n.Row}] = true
			if !used[i] {
				t.Errorf("%s: %q has no line", g.Name, n.Title)
			}
			if n.Kind != "out" && n.Kind != "yours" && n.Kind != "router" && !strings.HasPrefix(n.Kind, "open:") {
				if _, err := os.Stat("modules/" + n.Kind + ".json"); err != nil {
					t.Errorf("%s: %q is not a listed module", g.Name, n.Kind)
				}
			}
		}
	}
	home, err := Page{Home: true, Static: true, Base: "/base", Modules: []mdengine.Module{{Name: "auth-api"}}}.Render()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(home), "ZgotmplZ") || !strings.Contains(string(home), `<a href="/base/modules/auth-api"><g class="ready">`) || strings.Contains(string(home), `href="/base/modules/auth-ui"`) {
		t.Error("wrong links in the drawings")
	}
}

func TestCommunityVersions(t *testing.T) {
	modules := []mdengine.Module{{Name: "auth-api"}, {Name: "auth-api-mongo", Path: "github.com/you/x"}, {Name: "cache-redis"}, {Name: "authority"}}
	want := map[string]string{"auth-api +1": "/modules/auth-api", "cache-redis": "/modules/cache-redis"}
	for _, d := range drawings(graphs, modules, "") {
		for _, b := range d.Boxes {
			if link, ok := want[b.Sub]; ok && b.Class == "ready" && b.Link == link {
				delete(want, b.Sub)
			}
			if b.Title == "NoSQL" && (b.Class != "open" || !strings.Contains(b.Link, "nosql-yourname")) {
				t.Error("an empty box is not open")
			}
		}
	}
	if len(want) > 0 {
		t.Errorf("not in the drawings: %v", want)
	}
	page, err := Page{Module: &modules[1], Modules: modules, Static: true}.Render()
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"Versions of auth-api", `href="/modules/auth-api"`, "auth-api-yourname.json"} {
		if !strings.Contains(string(page), text) {
			t.Errorf("module page: missing %s", text)
		}
	}
	if family("auth-perm-ui") != "auth-perm-ui" || family("auth-perm-ui-vue") != "auth-perm-ui" || family("auth-perm-simple") != "auth-perm" {
		t.Error("the page is not a version of auth-perm")
	}
	if family("authority") != "" {
		t.Error("authority is not a version of a part")
	}
}

func TestModuleArchitecture(t *testing.T) {
	for _, name := range []string{"auth-api", "auth-perm", "auth-perm-ui", "auth-ui", "db-connector", "error-ui", "file-api", "job-api", "mail-api", "md-engine", "pay-api", "pdf-engine"} {
		if entries()[name].Architecture == nil {
			t.Errorf("%s has no drawing", name)
			continue
		}
		page, err := Page{Module: &mdengine.Module{Name: name}, Static: true}.Render()
		if err != nil || !strings.Contains(string(page), `id="graph-0"`) || !strings.Contains(string(page), `class="custom"`) {
			t.Errorf("%s: drawing is not on the page: %v", name, err)
		}
	}
	const start = `{"module":"github.com/you/x","version":"v0.1.0","architecture":{"to":2,"boxes":[{"col":0,"row":1,"kind":"out","title":"A"},`
	for source, want := range map[string]string{
		start + `{"col":1,"row":1,"kind":"part","title":"B"}],"lines":[[0,1]]}}`:                      "",
		start + `{"col":1,"row":1,"kind":"part","title":"B"}],"lines":[[0,2]]}}`:                      "two boxes",
		start + `{"col":1,"row":1,"kind":"part","title":"B"}],"lines":[[1,0]]}}`:                      "",
		start + `{"col":0.5,"row":1,"kind":"part","title":"B"}],"lines":[[0,1]]}}`:                    "covers",
		start + `{"col":9,"row":1,"kind":"part","title":"B"}],"lines":[[0,1]]}}`:                      "col is 0 to 5",
		start + `{"col":1,"row":1,"kind":"open:x","title":"B"}],"lines":[[0,1]]}}`:                    "kind is",
		start + `{"col":1,"row":1,"kind":"part","title":"A very long title here"}],"lines":[[0,1]]}}`: "at most 16",
		start + `{"col":1,"row":1,"kind":"part","title":"B"}],"lines":[]}}`:                           "no line",
	} {
		_, err := ParseEntry([]byte(source))
		if (want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: %v, want %q", source, err, want)
		}
	}
}

func TestDrawPage(t *testing.T) {
	page, err := Page{Draw: true, Static: true, Base: "/base"}.Render()
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{`href="/base/draw" class="active"`, `<option value="auth-api">`, `"title":"Login pages"`, `id="canvas"`, "const entries"} {
		if !strings.Contains(string(page), text) {
			t.Errorf("missing %s", text)
		}
	}
	from, to := box{Node: Node{Col: 3}, X: 565, Y: 50}, box{Node: Node{Col: 1, Row: 1}, X: 195, Y: 156}
	if got := wire(from, to); got != "M565 87H452.5V193H342" {
		t.Errorf("line to the left = %s", got)
	}
}
