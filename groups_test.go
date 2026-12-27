package nzmodules

import (
	"strings"
	"testing"

	mdengine "github.com/SORNISITH/md-engine"
)

func TestGroups(t *testing.T) {
	seen := map[string]bool{}
	for _, g := range groups {
		for _, name := range g.Modules {
			if seen[name] {
				t.Error("two groups for ", name)
			}
			seen[name] = true
		}
	}
	for name, e := range entries() {
		if Official(e.Module) && !e.Private && !seen[name] {
			t.Errorf("%s: add it to groups.go", name)
		}
		delete(seen, name)
	}
	for name := range seen {
		t.Errorf("%s in groups.go is not in modules/", name)
	}
	for name, want := range map[string]string{"db-table": "L1 Core", "settings-api": "L1 Core", "monitor-api": "L1 Core", "kit": "Helper", "auth-api": "L2 Service", "auth-ui": "L2 Interface", "component-ui": "Component", "app-kit": "L3 Platform", "blog-app": "L4 App", "layout-module-app": "Design"} {
		if got := layerOf(name); got != want {
			t.Errorf("%s: %s, want %s", name, got, want)
		}
	}
	for name, want := range map[string]string{"auth-api-mongo": "Login and users", "auth-perm-ui": "Login and users", "zeta": otherGroup} {
		if got := groupOf(name); got != want {
			t.Errorf("%s: %s", name, got)
		}
	}
	body, err := Page{Home: true, Modules: []mdengine.Module{{Name: "auth-api"}, {Name: "pay-api"}, {Name: "user-api"}, {Name: "zeta"}}}.Render()
	if err != nil {
		t.Fatal(err)
	}
	menu, _, _ := strings.Cut(string(body), "</aside>")
	last := 0
	for _, want := range []string{">Login and users<", "/modules/auth-api", "/modules/user-api", ">Payment and shop<", "/modules/pay-api", ">More<", "/modules/zeta"} {
		at := strings.Index(menu, want)
		if at < last || strings.Count(menu, want) != 1 {
			t.Errorf("menu: %s is missing or in the wrong place", want)
		}
		last = at
	}
}
